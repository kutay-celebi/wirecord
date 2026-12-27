package profile

import (
	"errors"
	"flag"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"wirecord/internal/warp"
)

var update = flag.Bool("update", false, "rewrite the expected files")

func connection() warp.Connection {
	return warp.Connection{
		PrivateKey:    "yAnz5TF+lXXJte14tji3zlMNq+hd2rYUIgJBgB3fBmk=",
		AddressV4:     netip.MustParseAddr("172.16.0.2"),
		AddressV6:     netip.MustParseAddr("2606:4700:110::2"),
		PeerPublicKey: "bmXOC+F1FxEMF9dyiK2H5/1SUtzH0JuVo51h2wPfgyo=",
		Endpoint:      "engage.cloudflareclient.com:2408",
	}
}

var apps = []string{`C:\Users\Çağrı Işık\AppData\Local\Discord`, `C:\Program Files\wirecord\wirecord.exe`}

func TestRenderMatchesExpectedFiles(t *testing.T) {
	for _, masking := range Steps {
		t.Run(string(masking), func(t *testing.T) {
			got, err := Render(connection(), apps, masking)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join("testdata", string(masking)+".conf")
			text := strings.ReplaceAll(string(got), "\r\n", "\n")
			if *update {
				if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if text != strings.ReplaceAll(string(want), "\r\n", "\n") {
				t.Errorf("got:\n%s\nwant:\n%s", text, want)
			}
			if !strings.Contains(text, "\nDNS = 1.1.1.1, ") {
				t.Error("there is no DNS line")
			}
		})
	}
}

func TestRenderRejectsUnsafeValues(t *testing.T) {
	const command = "\nPostUp = calc.exe"
	tests := map[string]func(*warp.Connection, *[]string, *Masking){
		"private key": func(c *warp.Connection, _ *[]string, _ *Masking) { c.PrivateKey += command },
		"public key":  func(c *warp.Connection, _ *[]string, _ *Masking) { c.PeerPublicKey += command },
		"no address":  func(c *warp.Connection, _ *[]string, _ *Masking) { c.AddressV4 = netip.Addr{} },
		"address zone": func(c *warp.Connection, _ *[]string, _ *Masking) {
			c.AddressV6 = netip.MustParseAddr("fe80::1%x" + command)
		},
		"server name":     func(c *warp.Connection, _ *[]string, _ *Masking) { c.Endpoint = "host" + command + ":2408" },
		"server port":     func(c *warp.Connection, _ *[]string, _ *Masking) { c.Endpoint = "host:2408" + command },
		"no programs":     func(_ *warp.Connection, a *[]string, _ *Masking) { *a = nil },
		"empty program":   func(_ *warp.Connection, a *[]string, _ *Masking) { *a = []string{""} },
		"program command": func(_ *warp.Connection, a *[]string, _ *Masking) { *a = []string{"C:\\a" + command} },
		"program comma":   func(_ *warp.Connection, a *[]string, _ *Masking) { *a = []string{`C:\a,b`} },
		"masking":         func(_ *warp.Connection, _ *[]string, m *Masking) { *m = "other" },
	}
	for name, change := range tests {
		c, a, m := connection(), apps, Plain
		change(&c, &a, &m)
		if got, err := Render(c, a, m); err == nil {
			t.Errorf("%s: accepted:\n%s", name, got)
		}
	}
}

func TestWithMaskingEqualsRender(t *testing.T) {
	render := func(masking Masking) string {
		config, err := Render(connection(), apps, masking)
		if err != nil {
			t.Fatal(err)
		}
		return string(config)
	}
	for _, from := range Steps {
		for _, to := range Steps {
			got, err := WithMasking([]byte(render(from)), to)
			if err != nil || string(got) != render(to) {
				t.Errorf("%s to %s: %v\n%s", from, to, err, got)
			}
		}
	}
	for _, damaged := range []string{"", "MTU = 1280\r\n", render(Junk)[:120]} {
		if _, err := WithMasking([]byte(damaged), Plain); !errors.Is(err, ErrDamaged) {
			t.Errorf("%q: %v, want ErrDamaged", damaged, err)
		}
	}
	if _, err := WithMasking([]byte(render(Plain)), "new"); err == nil {
		t.Error("an unknown masking was accepted")
	}
}
