package main

import (
	"bytes"
	"cmp"
	"errors"
	"reflect"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"wirecord/internal/i18n"
	"wirecord/internal/probe"
	"wirecord/internal/profile"
)

// fakeTunnel connects two seconds after a start, but only with one masking.
type fakeTunnel struct {
	works     profile.Masking
	restart   error
	check     error
	config    profile.Masking // What the next start uses.
	active    profile.Masking // Empty while the tunnel is stopped.
	started   time.Time
	saved     profile.Masking
	stale     int // How many flushes the DNS cache still needs.
	attempted []profile.Masking
}

func (f *fakeTunnel) Configure(m profile.Masking) error   { f.config = m; return nil }
func (f *fakeTunnel) Stop() error                         { f.active = ""; return nil }
func (f *fakeTunnel) SaveMasking(m profile.Masking) error { f.saved = m; return nil }

func (f *fakeTunnel) FlushDNS() error {
	if f.active != "" {
		f.stale--
	}
	return nil
}

func (f *fakeTunnel) Restart() error {
	f.attempted = append(f.attempted, f.config)
	if f.restart != nil {
		return f.restart
	}
	f.active, f.started = f.config, time.Now()
	return nil
}

func (f *fakeTunnel) Check() (probe.Result, error) {
	if f.active == f.works && time.Since(f.started) >= 2*time.Second {
		if f.stale > 0 {
			return probe.Result{Warp: probe.WarpOn, Discord: probe.DiscordDNS}, f.check
		}
		return probe.Result{Warp: probe.WarpOn, Discord: probe.DiscordOK}, f.check
	}
	return probe.Result{Warp: probe.WarpFailed, Discord: probe.DiscordSkipped}, f.check
}

func TestConnect(t *testing.T) {
	broken := errors.New("broken")
	tests := map[string]struct {
		tunnel    fakeTunnel
		saved     profile.Masking
		attempted []profile.Masking
		config    profile.Masking
		err       error
		text      []string
	}{
		"plain works": {
			tunnel:    fakeTunnel{works: profile.Plain},
			saved:     profile.QUIC,
			attempted: profile.Steps[:1],
			config:    profile.Plain,
		},
		"wrong address cached again": {
			tunnel:    fakeTunnel{works: profile.Plain, stale: 2},
			attempted: profile.Steps[:1],
			config:    profile.Plain,
		},
		"wrong address for a few seconds": {
			tunnel:    fakeTunnel{works: profile.Plain, stale: dnsTries},
			attempted: profile.Steps[:1],
			config:    profile.Plain,
		},
		"masking works": {
			tunnel:    fakeTunnel{works: profile.Junk},
			attempted: profile.Steps[:2],
			config:    profile.Junk,
			text:      []string{"did not work with this setting: plain WireGuard", "hides the tunnel with this setting: extra packets."},
		},
		"nothing works": {
			tunnel:    fakeTunnel{works: "none"},
			saved:     profile.Junk,
			attempted: profile.Steps,
			config:    profile.Junk,
			err:       &connectError{profile.Steps},
			text:      []string{"next one: extra packets that look like web traffic"},
		},
		"nothing works, first setup": {
			tunnel:    fakeTunnel{works: "none"},
			attempted: profile.Steps,
			config:    profile.Plain,
			err:       &connectError{profile.Steps},
		},
		"service does not start": {
			tunnel:    fakeTunnel{works: profile.Plain, restart: broken},
			saved:     profile.QUIC,
			attempted: profile.Steps[:1],
			config:    profile.QUIC,
			err:       broken,
		},
		"check does not run": {
			tunnel:    fakeTunnel{works: profile.Plain, check: broken},
			attempted: profile.Steps[:1],
			config:    profile.Plain,
			err:       broken,
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var out bytes.Buffer
				a := newApp(i18n.English, input(""), &out, &out, nil)
				f := test.tunnel
				f.saved = test.saved
				f.stale = cmp.Or(f.stale, 1)
				result, err := a.connect(&f, test.saved)

				if !reflect.DeepEqual(f.attempted, test.attempted) || f.config != test.config {
					t.Errorf("attempted %v, left %q", f.attempted, f.config)
				}
				for _, want := range test.text {
					if !strings.Contains(out.String(), want) {
						t.Errorf("output does not contain %q: %s", want, &out)
					}
				}
				if test.err != nil {
					var failed, wanted *connectError
					if errors.As(test.err, &wanted) {
						if !errors.As(err, &failed) || !reflect.DeepEqual(failed, wanted) {
							t.Errorf("err = %v, want %v", err, test.err)
						}
					} else if !errors.Is(err, test.err) {
						t.Errorf("err = %v, want %v", err, test.err)
					}
					if f.active != "" || f.saved != test.saved {
						t.Errorf("after a failure: running with %q, saved %q", f.active, f.saved)
					}
					return
				}
				if err != nil || result != (probe.Result{Warp: probe.WarpOn, Discord: probe.DiscordOK}) {
					t.Errorf("result = %+v, %v", result, err)
				}
				if f.active != test.config || f.saved != test.config {
					t.Errorf("running with %q, saved %q, want %q", f.active, f.saved, test.config)
				}
				if len(test.text) == 0 && out.Len() != 0 {
					t.Errorf("masking was mentioned: %s", &out)
				}
			})
		})
	}
}

func TestConnectErrorListsTheSettings(t *testing.T) {
	for _, lang := range []i18n.Lang{i18n.English, i18n.Turkish} {
		message := explain(lang, &connectError{tried: profile.Steps})
		for _, want := range []string{lang.Text(maskingName(profile.Plain)), lang.Text(maskingName(profile.Junk)), lang.Text(maskingName(profile.QUIC)), "wirecord doctor"} {
			if !strings.Contains(message, want) {
				t.Errorf("%s: %q does not mention %q", lang, message, want)
			}
		}
	}
}
