package probe

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"testing"
	"testing/synctest"
	"time"
)

var (
	realAddress  = netip.MustParseAddr("127.0.0.1")
	wrongAddress = netip.MustParseAddr("127.0.0.2") // Nothing listens here.
)

// network is a stand-in for Cloudflare and Discord on one local server. The
// certificate of httptest is valid for example.com.
type network struct {
	trace   string
	doh     string
	answer  []netip.Addr
	err     error
	delay   time.Duration
	untrust bool
}

func (n network) checker(t *testing.T) checker {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/trace", func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(n.delay):
		case <-r.Context().Done():
		}
		_, _ = fmt.Fprint(w, n.trace)
	})
	mux.HandleFunc("/doh", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("name") != "example.com" || r.Header.Get("Accept") != "application/dns-json" {
			http.Error(w, "wrong request", http.StatusBadRequest)
			return
		}
		_, _ = fmt.Fprint(w, n.doh)
	})
	server := httptest.NewUnstartedServer(mux)
	server.Config.ErrorLog = log.New(io.Discard, "", 0)
	server.StartTLS()
	t.Cleanup(server.Close)
	address, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	_, port, err := net.SplitHostPort(address.Host)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	if !n.untrust {
		roots.AddCert(server.Certificate())
	}
	return checker{
		traceURL: server.URL + "/trace",
		dohURL:   server.URL + "/doh",
		host:     "example.com",
		port:     port,
		roots:    roots,
		timeout:  500 * time.Millisecond,
		lookup:   func(context.Context, string) ([]netip.Addr, error) { return n.answer, n.err },
	}
}

const rightDoH = `{"Status":0,"Answer":[{"name":"example.com","type":5,"data":"alias."},{"name":"example.com","type":1,"data":"127.0.0.1"}]}`

func TestTunnel(t *testing.T) {
	on := "fl=1\nip=192.0.2.1\nwarp=on\ngateway=off\n"
	right := []netip.Addr{realAddress}
	tests := map[string]struct {
		network network
		want    Result
	}{
		"on":                    {network{trace: on, answer: right}, Result{WarpOn, DiscordOK}},
		"plus":                  {network{trace: "warp=plus\n", answer: right}, Result{WarpOn, DiscordOK}},
		"off":                   {network{trace: "warp=off\n", answer: right}, Result{WarpOff, DiscordSkipped}},
		"other page":            {network{trace: "<p>warp=on</p>", answer: right}, Result{WarpFailed, DiscordSkipped}},
		"timeout":               {network{trace: on, answer: right, delay: time.Minute}, Result{WarpFailed, DiscordSkipped}},
		"invalid certificate":   {network{trace: on, answer: right, untrust: true}, Result{WarpFailed, DiscordSkipped}},
		"wrong Discord address": {network{trace: on, doh: rightDoH, answer: []netip.Addr{wrongAddress}}, Result{WarpOn, DiscordDNS}},
		"Discord has no name":   {network{trace: on, doh: rightDoH}, Result{WarpOn, DiscordDNS}},
		"DNS does not answer":   {network{trace: on, doh: rightDoH, err: errors.New("timeout")}, Result{WarpOn, DiscordDNS}},
		"Discord is down":       {network{trace: on, doh: `{"Answer":[{"type":1,"data":"127.0.0.2"}]}`, answer: []netip.Addr{wrongAddress}}, Result{WarpOn, DiscordFailed}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := test.network.checker(t).tunnel(t.Context()); got != test.want {
				t.Errorf("got %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestDiscordNeedsAValidCertificate(t *testing.T) {
	c := network{doh: rightDoH, answer: []netip.Addr{realAddress}}.checker(t)
	c.host = "discord.com"
	if got := c.discord(t.Context()); got != DiscordFailed {
		t.Errorf("a server with another name counts as Discord: %s", got)
	}
}

func TestNetworkDNS(t *testing.T) {
	tests := map[string]struct {
		network network
		want    DNS
	}{
		"right address":         {network{doh: rightDoH, answer: []netip.Addr{realAddress}}, DNSCorrect},
		"wrong address":         {network{doh: rightDoH, answer: []netip.Addr{wrongAddress}}, DNSWrong},
		"no such name":          {network{doh: rightDoH}, DNSWrong},
		"another real server":   {network{doh: `{"Answer":[{"type":1,"data":"192.0.2.1"}]}`, answer: []netip.Addr{realAddress}}, DNSCorrect},
		"right, connection cut": {network{doh: `{"Answer":[{"type":1,"data":"127.0.0.2"}]}`, answer: []netip.Addr{wrongAddress}}, DNSCorrect},
		"DNS does not answer":   {network{doh: rightDoH, err: errors.New("timeout")}, DNSUnknown},
		"nothing to compare":    {network{doh: `{"Status":2}`, answer: []netip.Addr{wrongAddress}}, DNSUnknown},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := test.network.checker(t).networkDNS(t.Context(), false); got != test.want {
				t.Errorf("got %s, want %s", got, test.want)
			}
		})
	}
}

func TestNetworkDNSAsksNothingWhileTheTunnelIsOn(t *testing.T) {
	c := checker{lookup: func(context.Context, string) ([]netip.Addr, error) {
		t.Error("the network was asked")
		return nil, nil
	}}
	if got := c.networkDNS(t.Context(), true); got != DNSSkipped {
		t.Errorf("got %s, want %s", got, DNSSkipped)
	}
}

func TestWait(t *testing.T) {
	failure := errors.New("no program")
	tests := map[string]struct {
		onAfter time.Duration
		err     error
		want    Warp
		took    time.Duration
	}{
		"at once":     {0, nil, WarpOn, 0},
		"after 4 s":   {4 * time.Second, nil, WarpOn, 4 * time.Second},
		"never":       {time.Hour, nil, WarpOff, 10 * time.Second},
		"check fails": {time.Hour, failure, WarpOff, 0},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				start := time.Now()
				got, err := Wait(10*time.Second, func() (Result, error) {
					if time.Since(start) >= test.onAfter {
						return Result{Warp: WarpOn}, test.err
					}
					return Result{Warp: WarpOff}, test.err
				})
				if got.Warp != test.want || !errors.Is(err, test.err) || time.Since(start) != test.took {
					t.Errorf("got %s, %v after %s", got.Warp, err, time.Since(start))
				}
			})
		})
	}
}

// TestMain lets the test program stand in for the wirecord copy.
func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == Command {
		fmt.Print(os.Getenv("PROBE_TEST_OUTPUT"))
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestRun(t *testing.T) {
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PROBE_TEST_OUTPUT", `{"warp":"on","discord":"dns"}`)
	if got, err := Run(program); err != nil || got != (Result{WarpOn, DiscordDNS}) {
		t.Errorf("got %+v, %v", got, err)
	}
	t.Setenv("PROBE_TEST_OUTPUT", "not JSON")
	if _, err := Run(program); err == nil {
		t.Error("an unreadable answer was accepted")
	}
	if _, err := Run(program + "-missing"); err == nil {
		t.Error("a missing copy was accepted")
	}
}
