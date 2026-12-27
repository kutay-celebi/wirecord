package profile

import (
	"errors"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"

	"wirecord/internal/warp"

	"github.com/ViRb3/wgcf/v2/wireguard"
)

// Masking is how strongly the tunnel hides that it is WireGuard. The names
// are stored, so they must not change.
type Masking string

const (
	Plain Masking = "plain"
	Junk  Masking = "junk"
	QUIC  Masking = "quic"
)

// Steps is the order in which maskings are tried.
var Steps = []Masking{Plain, Junk, QUIC}

const (
	junkLines = "Jc = 4\nJmin = 8\nJmax = 80\n"
	quicLines = "Id = www.cloudflare.com\nIp = QUIC\nIb = Chrome\n"
)

var maskingLines = map[Masking]string{
	Plain: "",
	Junk:  junkLines,
	QUIC:  junkLines + quicLines,
}

const (
	maskingStart = "MTU = 1280\r\n"
	maskingEnd   = "\r\n[Peer]\r\n"
)

// ErrDamaged means a file was not written by Render.
var ErrDamaged = errors.New("the tunnel configuration is damaged")

// WithMasking changes only the masking of a configuration from Render, so a
// start does not depend on Cloudflare's account server.
func WithMasking(config []byte, masking Masking) ([]byte, error) {
	extra, ok := maskingLines[masking]
	if !ok {
		return nil, fmt.Errorf("unknown masking %q", masking)
	}
	head, rest, found := strings.Cut(string(config), maskingStart)
	_, tail, foundEnd := strings.Cut(rest, maskingEnd)
	if !found || !foundEnd {
		return nil, ErrDamaged
	}
	return []byte(head + maskingStart + strings.ReplaceAll(extra, "\n", "\r\n") + maskingEnd + tail), nil
}

var hostName = regexp.MustCompile(`^[A-Za-z0-9.:-]+$`)

// Render writes the configuration WireSock runs. apps are the folders and
// programs to tunnel. WireSock can run commands from this file as SYSTEM, so
// no value may add a line of its own.
func Render(c warp.Connection, apps []string, masking Masking) ([]byte, error) {
	extra, ok := maskingLines[masking]
	if !ok {
		return nil, fmt.Errorf("unknown masking %q", masking)
	}
	if !wireguard.IsKey(string(c.PrivateKey)) || !wireguard.IsKey(c.PeerPublicKey) {
		return nil, errors.New("the WARP account has an invalid key")
	}
	if !c.AddressV4.Is4() || !c.AddressV6.Is6() || c.AddressV6.Zone() != "" {
		return nil, errors.New("the WARP account has an invalid address")
	}
	host, port, err := net.SplitHostPort(c.Endpoint)
	if _, portErr := strconv.ParseUint(port, 10, 16); err != nil || portErr != nil || !hostName.MatchString(host) {
		return nil, errors.New("the WARP account has an invalid server address")
	}
	// Without this list WireSock would tunnel every program.
	if len(apps) == 0 {
		return nil, errors.New("there are no programs to tunnel")
	}
	for _, app := range apps {
		if app == "" || strings.ContainsAny(app, ",\r\n") {
			return nil, fmt.Errorf("%q cannot be tunneled", app)
		}
	}
	text := fmt.Sprintf(`[Interface]
PrivateKey = %s
Address = %s/32, %s/128
DNS = 1.1.1.1, 1.0.0.1, 2606:4700:4700::1111, 2606:4700:4700::1001
MTU = 1280
%s
[Peer]
PublicKey = %s
AllowedIPs = 0.0.0.0/0, ::/0
Endpoint = %s
#@ws:AllowedApps = %s
`, string(c.PrivateKey), c.AddressV4, c.AddressV6, extra, c.PeerPublicKey, c.Endpoint, strings.Join(apps, ", "))
	return []byte(strings.ReplaceAll(text, "\n", "\r\n")), nil
}
