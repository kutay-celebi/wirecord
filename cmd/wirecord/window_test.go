package main

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"wirecord/internal/desktop"
	"wirecord/internal/i18n"
	"wirecord/internal/probe"
	"wirecord/internal/warp/warptest"
	"wirecord/internal/wiresock"
)

// fakeDialogs answers the questions in order and then says no.
type fakeDialogs struct {
	answers []bool
	asked   []string
	infos   []string
	fails   []string
	steps   []string
	open    int // Progress windows.
}

func (d *fakeDialogs) Ask(question string) bool {
	d.asked = append(d.asked, question)
	if len(d.answers) == 0 {
		return false
	}
	answer := d.answers[0]
	d.answers = d.answers[1:]
	return answer
}
func (d *fakeDialogs) Info(text string) { d.infos = append(d.infos, text) }
func (d *fakeDialogs) Fail(text string) { d.fails = append(d.fails, text) }
func (d *fakeDialogs) StartProgress(text string) progress {
	d.open++
	d.SetText(text)
	return d
}
func (d *fakeDialogs) SetText(text string) { d.steps = append(d.steps, text) }
func (d *fakeDialogs) Close()              { d.open-- }

// inWindowsOn runs what a double click or the list of installed apps starts.
func inWindowsOn(c *fakeComputer, lang i18n.Lang, run func(*app) error, answers ...bool) (int, *fakeDialogs) {
	d := &fakeDialogs{answers: answers}
	a := newApp(lang, input(""), nil, nil, c)
	a.dialogs = d
	a.useWindows(i18n.SetupRetry)
	return a.finish(run(a)), d
}

func TestSetupInWindows(t *testing.T) {
	for _, lang := range i18n.Languages {
		t.Run(string(lang), func(t *testing.T) {
			server, c := warptest.Start(t), newComputer()
			code, d := inWindowsOn(c, lang, open, true, true, true)
			if code != exitOK || !c.service.Running || !c.trayOpen || !c.entries || server.Registrations != 1 || len(d.fails) != 0 {
				t.Errorf("code %d, tray %t, entries %t, failures %q", code, c.trayOpen, c.entries, d.fails)
			}
			if len(d.asked) != 3 || !strings.Contains(d.asked[0], lang.Text(i18n.DNSNotice)) || !strings.Contains(d.asked[1], wiresock.LicenseURL) {
				t.Errorf("questions %q", d.asked)
			}
			if !slices.Equal(d.infos, []string{lang.Text(i18n.SetupFinished)}) || d.open != 0 {
				t.Errorf("messages %q, %d progress windows left", d.infos, d.open)
			}
			if !slices.Contains(d.steps, lang.Text(i18n.SetupStep, 2, 5, i18n.StepWiresock)) {
				t.Errorf("steps %q", d.steps)
			}
		})
	}
}

func TestSetupInWindowsStops(t *testing.T) {
	none := func(*fakeComputer) {}
	tests := map[string]struct {
		change  func(*fakeComputer)
		answers []bool
		code    int
		fails   []i18n.Key // All in one window.
	}{
		"setup declined":   {none, nil, exitOK, nil},
		"license declined": {none, []bool{true}, exitFailure, []i18n.Key{i18n.StepWiresock, i18n.WiresockDeclined}},
		"terms declined":   {none, []bool{true, true}, exitFailure, []i18n.Key{i18n.StepAccount, i18n.TermsDeclined}},
		"app declined": {func(c *fakeComputer) { c.desktop = wiresock.AppConnected },
			[]bool{true, true, true}, exitFailure, []i18n.Key{i18n.StepService, i18n.AppKept}},
		"rights declined": {func(c *fakeComputer) { c.declined = true }, []bool{true}, exitFailure, []i18n.Key{i18n.AdminDeclined}},
		"step fails": {func(c *fakeComputer) { c.discord = probe.DiscordFailed },
			[]bool{true, true, true}, exitFailure, []i18n.Key{i18n.StepConnect, i18n.DiscordUnreachable}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			warptest.Start(t)
			c := newComputer()
			test.change(c)
			code, d := inWindowsOn(c, i18n.English, open, test.answers...)
			if code != test.code || c.trayOpen || d.open != 0 || len(d.infos) != 0 {
				t.Errorf("code %d, tray %t, %d progress windows left, messages %q", code, c.trayOpen, d.open, d.infos)
			}
			if test.fails == nil {
				if len(d.fails) != 0 || len(c.changes) != 0 {
					t.Errorf("failures %q, changes %v", d.fails, c.changes)
				}
				return
			}
			if len(d.fails) != 1 {
				t.Fatalf("failures %q", d.fails)
			}
			for _, key := range append(test.fails, i18n.SetupRetry) {
				expect(t, d.fails[0], text(key))
			}
		})
	}
}

func TestOpenInstalled(t *testing.T) {
	tests := map[string]struct {
		different bool
		answer    bool
		asks      int
		updated   bool
	}{
		"same file":       {false, false, 0, false},
		"update accepted": {true, true, 1, true},
		"update declined": {true, false, 1, false},
	}
	for name, test := range tests {
		server, c := warptest.Start(t), installed(t, true)
		c.different, c.state.ManualStart, c.trayOpen = test.different, true, true
		code, d := inWindowsOn(c, i18n.English, open, test.answer)
		if code != exitOK || !c.trayOpen || len(d.asked) != test.asks || c.changed("install program") != test.updated {
			t.Errorf("%s: code %d, questions %q, changes %v", name, code, d.asked, c.changes)
		}
		if server.Registrations != 0 || !c.state.ManualStart || c.automatic {
			t.Errorf("%s: the account or the start choice was lost", name)
		}
	}
}

func TestQuestionNamesTheVersions(t *testing.T) {
	tests := map[string]struct {
		opened, installed string
		question          i18n.Key
		args              []any
	}{
		"newer":               {"0.2.0", "0.1.0", i18n.NewerQuestion, []any{"0.2.0", "0.1.0"}},
		"older":               {"0.1.0", "0.2.0", i18n.OlderQuestion, []any{"0.1.0", "0.2.0"}},
		"after a prerelease":  {"0.2.0", "0.2.0-rc.1", i18n.NewerQuestion, []any{"0.2.0", "0.2.0-rc.1"}},
		"same":                {"0.2.0", "0.2.0", i18n.UpdateQuestion, nil},
		"unreadable":          {"0.2.0", "", i18n.UpdateQuestion, nil},
		"local build":         {"dev", "0.2.0", i18n.UpdateQuestion, nil},
		"local build is here": {"0.2.0", "dev", i18n.UpdateQuestion, nil},
	}
	for name, test := range tests {
		for _, lang := range i18n.Languages {
			setVersion(t, test.opened)
			c := installed(t, true)
			c.different, c.version = true, test.installed
			code, d := inWindowsOn(c, lang, open, false)
			if code != exitOK || !c.trayOpen || !slices.Equal(d.asked, []string{lang.Text(test.question, test.args...)}) {
				t.Errorf("%s, %s: code %d, questions %q", name, lang, code, d.asked)
			}
		}
	}
}

func TestSetupReplacesTheOpenTray(t *testing.T) {
	warptest.Start(t)
	c := installed(t, true)
	c.trayOpen, c.fail["close tray"] = true, errors.New("open")
	if code, _ := runOn(c, i18n.English, "", "setup"); code != exitFailure || len(c.changes) != 0 {
		t.Errorf("an open tray app: code %d, changes %v", code, c.changes)
	}
	c = installed(t, true)
	c.trayOpen, c.declined = true, true
	if code, _ := runOn(c, i18n.English, "", "setup"); code != exitFailure || !c.trayOpen {
		t.Errorf("declined: code %d, tray %t", code, c.trayOpen)
	}
	for _, trayOpen := range []bool{true, false} {
		c = installed(t, true)
		c.trayOpen = trayOpen
		if code, _ := runOn(c, i18n.English, "", "setup"); code != exitOK || !c.trayOpen {
			t.Errorf("code %d, tray %t", code, c.trayOpen)
		}
	}
}

func TestRemoveInWindows(t *testing.T) {
	broken := errors.New("broken")
	tests := map[string]struct {
		change  func(*fakeComputer)
		answers []bool
		code    int
		removed bool
		client  bool
		fails   int
	}{
		"accepted":             {func(*fakeComputer) {}, []bool{true, true}, exitOK, true, false, 0},
		"WireSock stays":       {func(*fakeComputer) {}, []bool{true, false}, exitOK, true, true, 0},
		"declined":             {func(*fakeComputer) {}, []bool{false}, exitOK, false, true, 0},
		"rights declined":      {func(c *fakeComputer) { c.declined = true }, []bool{true}, exitFailure, false, true, 1},
		"files cannot be gone": {func(c *fakeComputer) { c.fail["remove files"] = broken }, []bool{true, false}, exitFailure, false, true, 1},
		"program is stuck":     {func(c *fakeComputer) { c.fail["remove program"] = broken }, []bool{true, false}, exitFailure, false, true, 1},
	}
	for name, test := range tests {
		for _, trayOpen := range []bool{true, false} {
			c := installed(t, true)
			c.trayOpen, c.notified, c.notice = trayOpen, "0.2.0", desktop.Notice{Title: "0.2.0"}
			test.change(c)
			code, d := inWindowsOn(c, i18n.English, removeInWindows, test.answers...)
			if code != test.code || c.client != test.client || len(d.fails) != test.fails || d.open != 0 {
				t.Errorf("%s: code %d, WireSock %t, failures %q", name, code, c.client, d.fails)
			}
			if c.entries == test.removed || c.trayOpen != (trayOpen && !test.removed) {
				t.Errorf("%s: entries %t, tray %t", name, c.entries, c.trayOpen)
			}
			if test.removed != (c.notified == "") {
				t.Errorf("%s: the notified version is %q", name, c.notified)
			}
			if test.removed && c.notice != (desktop.Notice{}) {
				t.Errorf("%s: the notice stays", name)
			}
			if test.removed != slices.Equal(d.infos, []string{text(i18n.RemoveDone)}) {
				t.Errorf("%s: messages %q", name, d.infos)
			}
		}
	}
}

// An entry without a program could not be removed from the list any more.
func TestRemoveCanBeRepeated(t *testing.T) {
	c := installed(t, true)
	c.fail["remove entries"] = errors.New("broken")
	runOn(c, i18n.English, "y\nn\n", "remove")
	c.fail, c.entries = map[string]error{}, true
	if code, output := runOn(c, i18n.English, "y\n", "remove"); code != exitOK || c.entries {
		t.Errorf("code %d, entries %t:\n%s", code, c.entries, output)
	}
}
