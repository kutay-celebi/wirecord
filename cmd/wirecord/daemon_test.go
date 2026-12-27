package main

import (
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"wirecord/internal/daemon"
	"wirecord/internal/discord"
	"wirecord/internal/i18n"
	"wirecord/internal/profile"
	"wirecord/internal/warp/warptest"
	"wirecord/internal/wiresock"
)

// withDaemon is a computer after a setup that installed the daemon. Its user
// would say no if Windows asked for administrator rights.
func withDaemon(t *testing.T, running bool) *fakeComputer {
	c := installed(t, running)
	c.daemonUser, c.declined, c.automatic = userSID, true, true
	return c
}

func TestDaemonNeedsNoAdministratorRights(t *testing.T) {
	for _, lang := range i18n.Languages {
		c := withDaemon(t, true)
		if code, output := runOn(c, lang, "", "down"); code != exitOK || c.service.Running || output != lang.Text(i18n.TunnelStopped)+"\n" {
			t.Errorf("down: code %d:\n%s", code, output)
		}
		if code, output := runOn(c, lang, "", "up"); code != exitOK || !c.service.Running || output != lang.Text(i18n.Connected)+"\n" {
			t.Errorf("up: code %d:\n%s", code, output)
		}
		if c.asked != 2 {
			t.Errorf("the daemon was asked %d times", c.asked)
		}
	}
}

func TestDaemonReportsProgressAndErrors(t *testing.T) {
	for _, lang := range i18n.Languages {
		synctest.Test(t, func(t *testing.T) {
			c := withDaemon(t, false)
			c.works = profile.Junk
			_, output := runOn(c, lang, "", "up")
			expect(t, output, lang.Text(i18n.MaskingUsed, i18n.MaskingJunk), lang.Text(i18n.Connected))

			c = withDaemon(t, false)
			c.works = "none"
			code, output := runOn(c, lang, "", "up")
			if code != exitFailure {
				t.Errorf("code %d", code)
			}
			expect(t, output, lang.Text(i18n.ErrorPrefix, explain(lang, &connectError{tried: profile.Steps})))
		})
	}
	c := withDaemon(t, true)
	c.locked = true
	code, output := runOn(c, i18n.English, "", "down")
	if code != exitFailure || !c.service.Running {
		t.Errorf("busy lock: code %d", code)
	}
	expect(t, output, text(i18n.Locked))
}

func TestDaemonThatNeverAnswers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, begin := withDaemon(t, true), time.Now()
		c.hung = true
		code, output := runOn(c, i18n.English, "", "down")
		if took := time.Since(begin); code != exitFailure || took != daemonLimit {
			t.Errorf("code %d after %s", code, took)
		}
		expect(t, output, text(i18n.DaemonSilent))
	})
}

func TestWhoNeedsAdministratorRights(t *testing.T) {
	warptest.Start(t)
	other := func(c *fakeComputer) { c.running = discord.User{SID: "S-1-5-21-1-2-3-1002", Name: `PC\other`} }
	tests := map[string]struct {
		command, answers string
		change           func(*fakeComputer)
		asks             bool
	}{
		"user":                 {"down", "", func(*fakeComputer) {}, false},
		"another user":         {"down", "", other, true},
		"no daemon":            {"down", "", func(c *fakeComputer) { c.daemonRuns = false }, true},
		"administrator":        {"down", "", func(c *fakeComputer) { c.admin = true }, false},
		"setup always asks":    {"setup", "", func(*fakeComputer) {}, true},
		"removing always asks": {"remove", "y\nn\n", func(*fakeComputer) {}, true},
	}
	for name, test := range tests {
		c := withDaemon(t, true)
		c.declined = false
		test.change(c)
		admin := c.admin
		code, output := runOn(c, i18n.English, test.answers, test.command)
		if code != exitOK || strings.Contains(output, text(i18n.AdminNotice)) != test.asks {
			t.Errorf("%s: code %d:\n%s", name, code, output)
		}
		if (admin || test.asks) && c.asked != 0 {
			t.Errorf("%s: the daemon was asked %d times", name, c.asked)
		}
	}
}

func TestUpAsksAboutTheAppBeforeTheDaemon(t *testing.T) {
	tests := map[string]struct {
		running bool
		app     wiresock.AppState
		answer  string
		asks    bool
		code    int
	}{
		"accepted":         {false, wiresock.AppConnected, "y\n", true, exitOK},
		"declined":         {false, wiresock.AppConnected, "n\n", true, exitFailure},
		"unknown accepted": {false, wiresock.AppUnknown, "y\n", true, exitOK},
		"unknown declined": {false, wiresock.AppUnknown, "n\n", true, exitFailure},
		"not connected":    {false, wiresock.AppDisconnected, "", false, exitOK},
		"already on":       {true, wiresock.AppUnknown, "", false, exitOK},
	}
	for name, test := range tests {
		c := withDaemon(t, test.running)
		c.desktop, c.keepsUnknown = test.app, test.app == wiresock.AppUnknown
		code, output := runOn(c, i18n.English, test.answer, "up")
		asked := strings.Contains(output, text(i18n.YesNo))
		if code != test.code || asked != test.asks || c.service.Running != (test.code == exitOK) {
			t.Errorf("%s: code %d, asked %t, running %t:\n%s", name, code, asked, c.service.Running, output)
		}
		if test.code == exitFailure && (c.asked != 0 || c.desktop != test.app) {
			t.Errorf("%s: asked %d, app %d", name, c.asked, c.desktop)
		}
	}
}

func TestAppThatConnectsAgainStopsUp(t *testing.T) {
	c := installed(t, false)
	c.admin, c.desktop = true, wiresock.AppConnected
	a := newApp(i18n.English, input(""), nil, nil, c)
	if err := upPrivileged(a, nil); !errors.Is(err, wiresock.ErrAppConnected) || c.changed("start") {
		t.Errorf("err = %v, changes %v", err, c.changes)
	}
}

func TestAutostart(t *testing.T) {
	c := withDaemon(t, true)
	a := newApp(i18n.English, input(""), io.Discard, io.Discard, c)
	for _, on := range []bool{false, true} {
		name := map[bool]string{true: "autostart-on", false: "autostart-off"}[on]
		if err := a.asAdministrator(name); err != nil {
			t.Fatal(err)
		}
		if c.state.ManualStart == on || c.automatic != on || !c.service.Running {
			t.Errorf("%s: state %+v, automatic %t, running %t", name, *c.state, c.automatic, c.service.Running)
		}
	}
	c.fail["set start"] = errors.New("broken")
	if err := a.asAdministrator("autostart-off"); !errors.Is(err, errReported) {
		t.Errorf("err = %v", err)
	}
	if c.state.ManualStart || !c.automatic {
		t.Errorf("a failed change was kept: %+v, automatic %t", *c.state, c.automatic)
	}
}

func TestSetupKeepsTheStartChoice(t *testing.T) {
	warptest.Start(t)
	for _, manual := range []bool{false, true} {
		c := installed(t, true)
		c.state.ManualStart = manual
		code, output := runOn(c, i18n.English, "", "setup")
		if code != exitOK || c.state.ManualStart != manual || c.automatic == manual || c.daemonUser != userSID {
			t.Errorf("manual %t: code %d, state %+v, automatic %t", manual, code, *c.state, c.automatic)
		}
		want := map[bool]i18n.Key{false: i18n.Connected, true: i18n.ConnectedManual}[manual]
		expect(t, output, text(want))
	}
}

func TestDownSaysWhetherTheTunnelComesBack(t *testing.T) {
	for _, lang := range i18n.Languages {
		for _, running := range []bool{true, false} {
			c := withDaemon(t, running)
			c.state.ManualStart = true
			if _, output := runOn(c, lang, "", "down"); output != lang.Text(i18n.TunnelStoppedManual)+"\n" {
				t.Errorf("output %q", output)
			}
		}
	}
}

func TestDaemonRunsOnlyItsCommands(t *testing.T) {
	for _, name := range daemon.Commands {
		if privileged(name) == nil {
			t.Errorf("%s is not a command", name)
		}
	}
	for _, name := range []string{"setup", "remove"} {
		if slices.Contains(daemon.Commands, name) {
			t.Errorf("the daemon runs %s", name)
		}
	}
}

func TestSetupStopsAndStartsTheDaemon(t *testing.T) {
	broken := errors.New("broken")
	for _, step := range []string{"", "install program", "find", "install service", "install daemon", "start"} {
		warptest.Start(t)
		c := installed(t, true)
		c.fail[step] = broken
		code, output := runOn(c, i18n.English, "", "setup")
		if (code == exitOK) != (step == "") || !c.daemonRuns {
			t.Errorf("%q: code %d, daemon %t:\n%s", step, code, c.daemonRuns, output)
		}
	}
	c := newComputer()
	c.fail["install program"] = broken
	if runOn(c, i18n.English, "", "setup"); c.daemonRuns {
		t.Error("a failed first setup started the daemon")
	}
}

func TestSetupFromAnotherAccount(t *testing.T) {
	warptest.Start(t)
	c := installed(t, true)
	c.otherDesktop = true
	code, output := runOn(c, i18n.English, "", "setup")
	if code != exitOK || c.trayOpen {
		t.Errorf("code %d, tray %t", code, c.trayOpen)
	}
	expect(t, output, text(i18n.OpenFromStart))
}

// The computer is connected twice and one connection blocks Discord.
func TestDiscordRuleFollowsTheTunnel(t *testing.T) {
	warptest.Start(t)
	c := newComputer()
	c.twice = true
	run := func(answers, command string, want bool) {
		t.Helper()
		if code, output := runOn(c, i18n.English, answers, command); code != exitOK || c.rule != want {
			t.Errorf("%s: code %d, rule %t:\n%s", command, code, c.rule, output)
		}
	}
	run("y\ny\n", "setup", true)
	run("", "down", false)
	run("", "up", true)
	c.rule = false // As after an update of a running older version.
	run("", "up", true)
	run("y\ny\n", "remove", false)

	synctest.Test(t, func(t *testing.T) {
		c := installed(t, true)
		guard := func(want bool) {
			t.Helper()
			if _, err := guardOn(c, true); err != nil || c.rule != want {
				t.Errorf("rule %t, %v", c.rule, err)
			}
		}
		c.rule = false
		guard(true)
		if !c.changed("flush") {
			t.Error("old answers were kept")
		}
		c.works = "none"
		guard(false) // Paused.
		c.works = profile.Plain
		guard(true)
		c.works, c.offline = "none", true
		guard(true)               // No internet, so the tunnel stays on.
		c.service.Running = false // The computer was shut down with the tunnel on.
		guard(false)
	})

	c = installed(t, false)
	c.fail["start"] = &wiresock.StartError{Err: errors.New("timeout")}
	if code, _ := runOn(c, i18n.English, "", "up"); code != exitFailure || c.rule {
		t.Errorf("after a failed start: code %d, rule %t", code, c.rule)
	}
}
