package main

import (
	"bufio"
	"bytes"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"wirecord/internal/daemon"
	"wirecord/internal/discord"
	"wirecord/internal/elevate"
	"wirecord/internal/i18n"
	"wirecord/internal/probe"
	"wirecord/internal/profile"
	"wirecord/internal/store"
	"wirecord/internal/warp"
	"wirecord/internal/warp/warptest"
	"wirecord/internal/wiresock"
)

func input(text string) *bufio.Reader { return bufio.NewReader(strings.NewReader(text)) }

func TestAcceptTerms(t *testing.T) {
	answers := map[string]bool{
		"y\n": true, "YES\r\n": true, "e\n": true, "Evet": true,
		"": false, "\n": false, "n\n": false, "h\n": false, "yeah no\n": false,
	}
	for _, lang := range []i18n.Lang{i18n.English, i18n.Turkish} {
		for answer, want := range answers {
			var out bytes.Buffer
			a := newApp(lang, input(answer), &out, &out, nil)
			if got, err := a.acceptTerms(); got != want || err != nil {
				t.Errorf("%s %q = %t, %v, want %t", lang, answer, got, err, want)
			}
			if !strings.Contains(out.String(), warp.TermsURL) {
				t.Errorf("%s: the terms link is missing: %s", lang, &out)
			}
		}
	}
}

func TestErrorsHaveTheirOwnMessages(t *testing.T) {
	for _, lang := range []i18n.Lang{i18n.English, i18n.Turkish} {
		seen := map[string]error{}
		for _, err := range []error{
			warp.ErrTermsDeclined,
			&warp.RejectedError{},
			&warp.RejectedError{Status: 429},
			&warp.NetworkError{Err: errors.New("timeout")},
			&store.UntrustedFolderError{Path: `C:\x`, Reason: "owner"},
			&discord.PathError{Path: `C:\a,b`},
			wiresock.ErrLicenseDeclined,
			wiresock.ErrWingetMissing,
			&wiresock.InstallError{Code: 0x8A150006},
			wiresock.ErrServiceKept,
			wiresock.ErrBusy,
			&wiresock.StartError{Err: errors.New("timeout")},
			wiresock.ErrAppKept,
			wiresock.ErrAppConnected,
			&connectError{tried: profile.Steps},
			&discordError{probe.DiscordDNS},
			&discordError{probe.DiscordFailed},
			&probe.RunError{Path: `C:\x`, Err: errors.New("missing")},
			&wiresock.UninstallError{Code: 1},
			&stepError{i18n.StepAccount, warp.ErrTermsDeclined},
			&pageError{errors.New("no browser")},
			errNotInstalled,
			daemon.ErrSilent,
			store.ErrLocked,
			errTargetDeclined,
			errRemoveDeclined,
			elevate.ErrDeclined,
		} {
			text := explain(lang, err)
			if text == err.Error() || seen[text] != nil {
				t.Errorf("%s: %T has no message of its own: %s", lang, err, text)
			}
			seen[text] = err
		}
	}
}

// Every way of opening a WARP account that fails is printed like a real
// command would print it, and the output must not contain a secret.
func TestFailuresDoNotPrintSecrets(t *testing.T) {
	anyKey := regexp.MustCompile(`[A-Za-z0-9+/]{43}=`)
	status := func(code int) func(string) int { return func(string) int { return code } }
	failures := map[string]func(*warptest.Server, *warptest.Files){
		"register offline":    func(s *warptest.Server, _ *warptest.Files) { s.Offline = true },
		"register rejected":   func(s *warptest.Server, _ *warptest.Files) { s.RegisterStatus = http.StatusForbidden },
		"register unexpected": func(s *warptest.Server, _ *warptest.Files) { s.RegisterBody = `"` + warptest.Token + `"` },
		"register incomplete": func(s *warptest.Server, _ *warptest.Files) { s.RegisterBody = `{"token":"` + warptest.Token + `"}` },
		"save":                func(_ *warptest.Server, f *warptest.Files) { f.Err = errors.New("disk full") },
		"device rejected":     func(s *warptest.Server, _ *warptest.Files) { s.DeviceStatus = status(http.StatusForbidden) },
		"new account unknown": func(s *warptest.Server, _ *warptest.Files) { s.DeviceStatus = status(http.StatusUnauthorized) },
		"device unexpected":   func(s *warptest.Server, _ *warptest.Files) { s.DeviceBody = `"` + warptest.Token + `"` },
		"device address":      func(s *warptest.Server, _ *warptest.Files) { s.DeviceBody = warptest.DeviceAnswer(warptest.PrivateKey) },
		"stored offline": func(s *warptest.Server, f *warptest.Files) {
			f.Data = []byte(warptest.Account)
			s.Offline = true
		},
		"stored rejected": func(s *warptest.Server, f *warptest.Files) {
			f.Data = []byte(warptest.Account)
			s.DeviceStatus = status(http.StatusTooManyRequests)
		},
		"stored damaged": func(s *warptest.Server, f *warptest.Files) {
			f.Data = []byte(warptest.Account[:len(warptest.Account)-5])
			s.RegisterStatus = http.StatusForbidden
		},
	}
	for name, prepare := range failures {
		for _, lang := range []i18n.Lang{i18n.English, i18n.Turkish} {
			t.Run(name+" "+string(lang), func(t *testing.T) {
				server, files := warptest.Start(t), &warptest.Files{}
				prepare(server, files)
				var output bytes.Buffer
				a := newApp(lang, input("y\n"), &output, &output, nil)
				a.commands = []command{
					{"open", i18n.CommandSetup, func(a *app) error {
						_, err := warp.Open(files, a.acceptTerms)
						return err
					}},
				}
				if code := a.run([]string{"open"}); code != exitFailure {
					t.Errorf("code %d, want %d", code, exitFailure)
				}
				text := output.String()
				if strings.Contains(text, warptest.Token) || anyKey.MatchString(text) {
					t.Errorf("the output contains a secret: %s", text)
				}
			})
		}
	}
}

func TestQuestionsReadOneAnswerEach(t *testing.T) {
	var out bytes.Buffer
	a := newApp(i18n.English, input("y\nn\ny\n"), &out, &out, nil)
	license, err1 := a.acceptWiresock()
	service, err2 := a.acceptServiceReplacement(`C:\other\tunnel.conf`)
	app, err3 := a.acceptAppDisconnect(wiresock.AppUnknown)
	if err := errors.Join(err1, err2, err3); err != nil {
		t.Fatal(err)
	}
	if !license || service || !app {
		t.Errorf("answers = %t, %t, %t, want true, false, true", license, service, app)
	}
	for _, want := range []string{wiresock.LicenseURL, `C:\other\tunnel.conf`, "may be connected"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the questions do not show %q", want)
		}
	}
}

type desktopApp struct{ state wiresock.AppState }

func (d *desktopApp) State() wiresock.AppState { return d.state }
func (d *desktopApp) Disconnect() error        { d.state = wiresock.AppDisconnected; return nil }

func TestReleaseAppExplainsAutomaticConnection(t *testing.T) {
	note := i18n.English.Text(i18n.AppAutoConnect)
	for answer, want := range map[string]bool{"y\n": true, "n\n": false} {
		var out bytes.Buffer
		a := newApp(i18n.English, input(answer), &out, &out, nil)
		err := a.releaseApp(&desktopApp{wiresock.AppConnected})
		if (err == nil) != want || strings.Contains(out.String(), note) != want {
			t.Errorf("answer %q: err = %v, output %q", answer, err, &out)
		}
	}
}
