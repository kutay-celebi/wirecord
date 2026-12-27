package probe

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"time"
)

const (
	traceURL = "https://www.cloudflare.com/cdn-cgi/trace"
	// An address instead of a name, so the network's DNS cannot affect it.
	dohURL      = "https://1.1.1.1/dns-query"
	discordHost = "discord.com"

	// stepTimeout limits each request, lookup or connection.
	stepTimeout = 5 * time.Second
	maxResponse = 64 << 10
)

// Warp tells whether the program that made the check was inside WARP.
type Warp string

const (
	WarpOn     Warp = "on"
	WarpOff    Warp = "off"
	WarpFailed Warp = "failed" // Cloudflare gave no usable answer.
)

// Discord tells whether the program could reach Discord.
type Discord string

const (
	DiscordOK Discord = "ok"
	// DiscordDNS means Discord answers at its real address, but this computer
	// resolves its name to something else.
	DiscordDNS     Discord = "dns"
	DiscordFailed  Discord = "failed"
	DiscordSkipped Discord = "skipped" // WARP was not on.
)

// Result is what one check found. It travels between processes as JSON.
type Result struct {
	Warp    Warp    `json:"warp"`
	Discord Discord `json:"discord"`
}

// DNS describes the answer of the network's own DNS for Discord.
type DNS string

const (
	DNSCorrect DNS = "correct"
	DNSWrong   DNS = "wrong"
	DNSUnknown DNS = "unknown" // There was nothing to compare.
	DNSSkipped DNS = "skipped" // The tunnel carries every DNS query.
)

// lookupFunc returns no addresses and no error when the name does not exist.
type lookupFunc func(ctx context.Context, host string) ([]netip.Addr, error)

type checker struct {
	traceURL string
	dohURL   string
	host     string
	port     string
	roots    *x509.CertPool // nil means the system's own.
	timeout  time.Duration
	lookup   lookupFunc
}

func newChecker(lookup lookupFunc) checker {
	return checker{traceURL: traceURL, dohURL: dohURL, host: discordHost, port: "443", timeout: stepTimeout, lookup: lookup}
}

// Tunnel checks the connection of the calling program, so only a program in
// the tunnel's list learns something about the tunnel.
func Tunnel(ctx context.Context) Result {
	return newChecker(lookupLikePrograms).tunnel(ctx)
}

// NetworkDNS finds out whether the network answers with a wrong address for
// Discord. That is only visible while the tunnel is off.
func NetworkDNS(ctx context.Context, tunnelOn bool) DNS {
	return newChecker(lookupOnNetwork).networkDNS(ctx, tunnelOn)
}

// Online reports whether the calling program reaches the internet without DNS.
func Online(ctx context.Context) bool {
	_, err := newChecker(lookupLikePrograms).trusted(ctx)
	return err == nil
}

// HasNetwork reports whether Windows knows a way to the internet. It sends
// nothing: connecting a UDP socket only looks up the route.
func HasNetwork() bool {
	for _, address := range []string{"1.1.1.1:443", "[2606:4700:4700::1111]:443"} {
		if conn, err := net.Dial("udp", address); err == nil {
			_ = conn.Close()
			return true
		}
	}
	return false
}

func (c checker) tunnel(ctx context.Context) Result {
	warp := c.warp(ctx)
	if warp != WarpOn {
		return Result{Warp: warp, Discord: DiscordSkipped}
	}
	return Result{Warp: warp, Discord: c.discord(ctx)}
}

func (c checker) warp(ctx context.Context) Warp {
	body, err := c.get(ctx, c.traceURL, "text/plain")
	if err != nil {
		return WarpFailed
	}
	lines := bufio.NewScanner(strings.NewReader(string(body)))
	for lines.Scan() {
		switch lines.Text() {
		case "warp=on", "warp=plus":
			return WarpOn
		case "warp=off":
			return WarpOff
		}
	}
	return WarpFailed
}

func (c checker) discord(ctx context.Context) Discord {
	if addresses, err := c.resolve(ctx); err == nil && c.reach(ctx, addresses) {
		return DiscordOK
	}
	if addresses, err := c.trusted(ctx); err == nil && c.reach(ctx, addresses) {
		return DiscordDNS
	}
	return DiscordFailed
}

func (c checker) networkDNS(ctx context.Context, tunnelOn bool) DNS {
	if tunnelOn {
		return DNSSkipped
	}
	trusted, err := c.trusted(ctx)
	if err != nil {
		return DNSUnknown
	}
	answer, err := c.resolve(ctx)
	if err != nil {
		return DNSUnknown
	}
	known := func(address netip.Addr) bool { return slices.Contains(trusted, address) }
	// The second check accepts another real Discord server. It cannot stand
	// alone, because some networks also cut the connection to the right address.
	if slices.ContainsFunc(answer, known) || c.reach(ctx, answer) {
		return DNSCorrect
	}
	return DNSWrong
}

func (c checker) resolve(ctx context.Context) ([]netip.Addr, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.lookup(ctx, c.host)
}

// trusted asks Cloudflare over HTTPS, which the network cannot change.
func (c checker) trusted(ctx context.Context) ([]netip.Addr, error) {
	// Cloudflare rejects this request when it accepts any other type too.
	body, err := c.get(ctx, c.dohURL+"?type=A&name="+c.host, "application/dns-json")
	if err != nil {
		return nil, err
	}
	const typeA = 1
	var response struct {
		Answer []struct {
			Type int    `json:"type"`
			Data string `json:"data"`
		}
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}
	var addresses []netip.Addr
	for _, record := range response.Answer {
		if address, err := netip.ParseAddr(record.Data); err == nil && record.Type == typeA {
			addresses = append(addresses, address)
		}
	}
	if len(addresses) == 0 {
		return nil, errors.New("Cloudflare sent no address")
	}
	return addresses, nil
}

// reach reports whether any address proves with its certificate that it is
// Discord.
func (c checker) reach(ctx context.Context, addresses []netip.Addr) bool {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	results := make(chan bool, len(addresses))
	for _, address := range addresses {
		go func() {
			dialer := tls.Dialer{Config: &tls.Config{ServerName: c.host, RootCAs: c.roots}}
			connection, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(address.String(), c.port))
			if err == nil {
				_ = connection.Close()
			}
			results <- err == nil
		}()
	}
	for range addresses {
		if <-results {
			return true
		}
	}
	return false
}

// get ignores proxy settings, because Discord's voice does not use them and a
// proxy would hide what the tunnel does.
func (c checker) get(ctx context.Context, url, accept string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", accept)
	client := http.Client{Transport: &http.Transport{
		TLSClientConfig:   &tls.Config{RootCAs: c.roots},
		DisableKeepAlives: true,
	}}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s answered with status %d", url, response.StatusCode)
	}
	return io.ReadAll(io.LimitReader(response.Body, maxResponse))
}

// lookupLikePrograms uses the same resolver and cache as Discord does.
func lookupLikePrograms(ctx context.Context, host string) ([]netip.Addr, error) {
	addresses, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	var failure *net.DNSError
	if errors.As(err, &failure) && failure.IsNotFound {
		return nil, nil
	}
	for i := range addresses {
		addresses[i] = addresses[i].Unmap()
	}
	return addresses, err
}
