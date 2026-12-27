package main

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"wirecord/internal/discord"
	"wirecord/internal/i18n"
	"wirecord/internal/profile"
	"wirecord/internal/schedule"
	"wirecord/internal/store"
	"wirecord/internal/warp/warptest"
	"wirecord/internal/wiresock"
)

// withTasks is a computer after a setup that registered the tasks. Its user
// would say no if Windows asked for administrator rights.
func withTasks(t *testing.T, running bool) *fakeComputer {
	c := installed(t, running)
	c.tasksOf, c.declined, c.automatic = userSID, true, true
	return c
}

func TestTasksNeedNoAdministratorRights(t *testing.T) {
	for _, lang := range i18n.Languages {
		c := withTasks(t, true)
		// An old result of the same task must not be taken for the new one.
		c.results["down"] = store.Result{Run: 7, Done: true, ExitCode: exitFailure,
			Messages: []store.Message{{Error: true, Texts: map[i18n.Lang]string{lang: "old"}}}}
		if code, output := runOn(c, lang, "", "down"); code != exitOK || c.service.Running || output != lang.Text(i18n.TunnelStopped)+"\n" {
			t.Errorf("down: code %d:\n%s", code, output)
		}
		if code, output := runOn(c, lang, "", "up"); code != exitOK || !c.service.Running || output != lang.Text(i18n.Connected)+"\n" {
			t.Errorf("up: code %d:\n%s", code, output)
		}
		if !slices.Equal(c.started, []string{"down", "up"}) {
			t.Errorf("tasks %v", c.started)
		}
	}
}

func TestTasksReportProgressAndErrors(t *testing.T) {
	for _, lang := range i18n.Languages {
		synctest.Test(t, func(t *testing.T) {
			c := withTasks(t, false)
			c.works = profile.Junk
			_, output := runOn(c, lang, "", "up")
			expect(t, output, lang.Text(i18n.MaskingUsed, i18n.MaskingJunk), lang.Text(i18n.Connected))

			c = withTasks(t, false)
			c.works = "none"
			code, output := runOn(c, lang, "", "up")
			if code != exitFailure {
				t.Errorf("code %d", code)
			}
			expect(t, output, lang.Text(i18n.ErrorPrefix, explain(lang, &connectError{tried: profile.Steps})))
		})
	}
	c := withTasks(t, true)
	c.locked = true
	code, output := runOn(c, i18n.English, "", "down")
	if code != exitFailure || !c.service.Running {
		t.Errorf("busy lock: code %d", code)
	}
	expect(t, output, text(i18n.Locked))
}

func TestTaskThatNeverAnswers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, begin := withTasks(t, true), time.Now()
		c.hung = true
		code, output := runOn(c, i18n.English, "", "down")
		if took := time.Since(begin); code != exitFailure || took != taskLimit {
			t.Errorf("code %d after %s", code, took)
		}
		expect(t, output, text(i18n.TaskSilent))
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
		"no tasks":             {"down", "", func(c *fakeComputer) { c.tasksOf = "" }, true},
		"administrator":        {"down", "", func(c *fakeComputer) { c.admin = true }, false},
		"setup always asks":    {"setup", "", func(*fakeComputer) {}, true},
		"removing always asks": {"remove", "y\nn\n", func(*fakeComputer) {}, true},
	}
	for name, test := range tests {
		c := withTasks(t, true)
		c.declined = false
		test.change(c)
		admin := c.admin
		code, output := runOn(c, i18n.English, test.answers, test.command)
		if code != exitOK || strings.Contains(output, text(i18n.AdminNotice)) != test.asks {
			t.Errorf("%s: code %d:\n%s", name, code, output)
		}
		if (admin || test.asks) && len(c.started) != 0 {
			t.Errorf("%s: tasks %v", name, c.started)
		}
	}
}

func TestUpAsksAboutTheAppBeforeTheTask(t *testing.T) {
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
		c := withTasks(t, test.running)
		c.desktop, c.keepsUnknown = test.app, test.app == wiresock.AppUnknown
		code, output := runOn(c, i18n.English, test.answer, "up")
		asked := strings.Contains(output, text(i18n.YesNo))
		if code != test.code || asked != test.asks || c.service.Running != (test.code == exitOK) {
			t.Errorf("%s: code %d, asked %t, running %t:\n%s", name, code, asked, c.service.Running, output)
		}
		if test.code == exitFailure && (len(c.started) != 0 || c.desktop != test.app) {
			t.Errorf("%s: tasks %v, app %d", name, c.started, c.desktop)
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
	c := withTasks(t, true)
	a := newApp(i18n.English, input(""), nil, nil, c)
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
	if code, _ := runOn(c, i18n.English, "", schedule.CommandPrefix+"autostart-off"); code != exitOK || c.results["autostart-off"].ExitCode != exitFailure {
		t.Errorf("result %+v", c.results["autostart-off"])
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
		if code != exitOK || c.state.ManualStart != manual || c.automatic == manual || c.tasksOf != userSID {
			t.Errorf("manual %t: code %d, state %+v, automatic %t", manual, code, *c.state, c.automatic)
		}
		want := map[bool]i18n.Key{false: i18n.Connected, true: i18n.ConnectedManual}[manual]
		expect(t, output, text(want))
	}
}

func TestDownSaysWhetherTheTunnelComesBack(t *testing.T) {
	for _, lang := range i18n.Languages {
		for _, running := range []bool{true, false} {
			c := withTasks(t, running)
			c.state.ManualStart = true
			if _, output := runOn(c, lang, "", "down"); output != lang.Text(i18n.TunnelStoppedManual)+"\n" {
				t.Errorf("output %q", output)
			}
		}
	}
}
