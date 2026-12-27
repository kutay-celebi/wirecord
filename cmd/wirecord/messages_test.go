package main

import (
	"bytes"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"wirecord/internal/discord"
	"wirecord/internal/i18n"
	"wirecord/internal/store"
	"wirecord/internal/warp"
	"wirecord/internal/warp/warptest"
)

func TestAcceptTerms(t *testing.T) {
	answers := map[string]bool{
		"y\n": true, "YES\r\n": true, "e\n": true, "Evet": true,
		"": false, "\n": false, "n\n": false, "h\n": false, "yeah no\n": false,
	}
	for _, lang := range []i18n.Lang{i18n.English, i18n.Turkish} {
		for answer, want := range answers {
			var out bytes.Buffer
			a := app{lang: lang, in: strings.NewReader(answer), out: &out}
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
		a := app{lang: lang}
		seen := map[string]error{}
		for _, err := range []error{
			warp.ErrTermsDeclined,
			&warp.RejectedError{},
			&warp.RejectedError{Status: 429},
			&warp.NetworkError{Err: errors.New("timeout")},
			&store.UntrustedFolderError{Path: `C:\x`, Reason: "owner"},
			&discord.PathError{Path: `C:\a,b`},
		} {
			text := a.explain(err)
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
				a := app{lang: lang, in: strings.NewReader("y\n"), out: &output, errOut: &output, commands: []command{
					{"open", i18n.CommandSetup, func(a *app) error {
						_, err := warp.Open(files, a.acceptTerms)
						return err
					}},
				}}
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
