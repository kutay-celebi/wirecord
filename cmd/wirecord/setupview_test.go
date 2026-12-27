package main

import (
	"slices"
	"strings"
	"testing"

	"wirecord/internal/i18n"
	"wirecord/internal/probe"
	"wirecord/internal/tray"
	"wirecord/internal/warp/warptest"
	"wirecord/internal/wiresock"
)

// fakeSetupWindow answers the questions in order and then says no.
type fakeSetupWindow struct {
	answers []bool
	looks   []tray.SetupLook // Everything that was shown.
	asked   []tray.SetupLook
	open    bool
}

func (w *fakeSetupWindow) Show(look tray.SetupLook) { w.looks = append(w.looks, look) }
func (w *fakeSetupWindow) Ask(look tray.SetupLook) int {
	w.Show(look)
	w.asked = append(w.asked, look)
	if len(w.answers) > 0 {
		answer := w.answers[0]
		w.answers = w.answers[1:]
		if answer {
			return 0
		}
	}
	return len(look.Choices) - 1
}
func (w *fakeSetupWindow) Close() { w.open = false }

func (w *fakeSetupWindow) last() tray.SetupLook { return w.looks[len(w.looks)-1] }

// saw reports whether a step was shown with this detail while it ran.
func (w *fakeSetupWindow) saw(name, detail string) bool {
	return slices.ContainsFunc(w.looks, func(look tray.SetupLook) bool {
		return slices.Contains(look.Steps, tray.SetupStep{Name: name, Detail: detail, State: tray.StepRunning})
	})
}

func openWithSetupWindow(c *fakeComputer, lang i18n.Lang, answers ...bool) (int, *fakeSetupWindow, *fakeDialogs) {
	w, d := &fakeSetupWindow{answers: answers}, &fakeDialogs{}
	a := newApp(lang, input(""), nil, nil, c)
	a.dialogs = d
	a.openSetup = func(look tray.SetupLook) setupWindow {
		w.open = true
		w.Show(look)
		return w
	}
	a.useWindows(i18n.SetupRetry)
	return a.finish(open(a)), w, d
}

func states(look tray.SetupLook) (states []tray.StepState) {
	for _, step := range look.Steps {
		states = append(states, step.State)
	}
	return states
}

const (
	waits = tray.StepWaiting
	runs  = tray.StepRunning
	done  = tray.StepDone
	fails = tray.StepFailed
)

func TestSetupWindowShowsEveryStep(t *testing.T) {
	for _, lang := range i18n.Languages {
		t.Run(string(lang), func(t *testing.T) {
			warptest.Start(t)
			c := newComputer()
			code, w, d := openWithSetupWindow(c, lang, true, true, true)
			if code != exitOK || !c.trayOpen || w.open {
				t.Errorf("code %d, tray %t, window %t", code, c.trayOpen, w.open)
			}
			if len(d.asked)+len(d.infos)+len(d.fails)+len(d.steps) != 0 {
				t.Errorf("a dialog was used: %+v", d)
			}
			if len(w.asked) != 4 {
				t.Fatalf("questions %+v", w.asked)
			}
			for i, want := range [][]tray.StepState{
				{waits, waits, waits, waits, waits, waits},
				{done, done, runs, waits, waits, waits},
				{done, done, done, runs, waits, waits},
				{done, done, done, done, done, done},
			} {
				if got := states(w.asked[i]); !slices.Equal(got, want) {
					t.Errorf("steps at question %d: %v, want %v", i, got, want)
				}
			}
			for i, want := range []i18n.Key{i18n.DNSNotice, i18n.WiresockQuestion, i18n.TermsQuestion} {
				part, _, _ := strings.Cut(lang.Text(want), "%s")
				if !strings.Contains(w.asked[i].Text, part) {
					t.Errorf("question %d: %q", i, w.asked[i].Text)
				}
			}
			for _, detail := range []struct {
				step i18n.Key
				key  i18n.Key
				args []any
			}{
				{i18n.StepAdmin, i18n.AdminNotice, nil},
				{i18n.StepFiles, i18n.FilesCopying, nil},
				{i18n.StepFiles, i18n.FilesReady, nil},
				{i18n.StepWiresock, i18n.WiresockSearching, nil},
				{i18n.StepWiresock, i18n.WiresockDownloading, nil},
				{i18n.StepWiresock, i18n.WiresockInstalling, nil},
				{i18n.StepWiresock, i18n.WiresockInstalled, []any{"3.10.1.0"}},
				{i18n.StepAccount, i18n.AccountOpening, nil},
				{i18n.StepAccount, i18n.AccountOpened, nil},
				{i18n.StepService, i18n.ServicesInstalling, nil},
				{i18n.StepService, i18n.ServicesReady, nil},
				{i18n.StepConnect, i18n.ConnectWaiting, nil},
				{i18n.StepConnect, i18n.Connected, nil},
			} {
				if !w.saw(lang.Text(detail.step), lang.Text(detail.key, detail.args...)) {
					t.Errorf("%s did not show %s", detail.step, detail.key)
				}
			}
			title, _, _ := strings.Cut(lang.Text(i18n.SetupFinished), "\n")
			if last := w.last(); last.Title != title || last.Steps[2].Detail != lang.Text(i18n.WiresockInstalled, "3.10.1.0") {
				t.Errorf("result %+v", last)
			}
		})
	}
}

func TestSetupWindowKeepsNotes(t *testing.T) {
	warptest.Start(t)
	c := newComputer()
	c.hasDiscord, c.desktop = false, wiresock.AppConnected
	if code, w, _ := openWithSetupWindow(c, i18n.English, true, true, true, true); code != exitOK {
		t.Errorf("code %d", code)
	} else {
		expect(t, w.last().Text, text(i18n.DiscordMissing))
		expect(t, w.last().Text, text(i18n.AppAutoConnect))
	}
}

func TestSetupWindowStops(t *testing.T) {
	none := func(*fakeComputer) {}
	tests := map[string]struct {
		change  func(*fakeComputer)
		answers []bool
		steps   []tray.StepState
		reason  i18n.Key
	}{
		"rights declined": {func(c *fakeComputer) { c.declined = true }, []bool{true},
			[]tray.StepState{fails, waits, waits, waits, waits, waits}, i18n.AdminDeclined},
		"no message": {func(c *fakeComputer) { c.crash = true }, []bool{true},
			[]tray.StepState{fails, waits, waits, waits, waits, waits}, i18n.ElevatedEnded},
		"license declined": {none, []bool{true},
			[]tray.StepState{done, done, fails, waits, waits, waits}, i18n.WiresockDeclined},
		"no connection": {func(c *fakeComputer) { c.discord = probe.DiscordFailed }, []bool{true, true, true},
			[]tray.StepState{done, done, done, done, done, fails}, i18n.DiscordUnreachable},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			warptest.Start(t)
			c := newComputer()
			test.change(c)
			code, w, d := openWithSetupWindow(c, i18n.English, test.answers...)
			if code != exitFailure || c.trayOpen || w.open || len(d.fails) != 0 {
				t.Errorf("code %d, tray %t, window %t, dialogs %q", code, c.trayOpen, w.open, d.fails)
			}
			last := w.last()
			if got := states(last); !slices.Equal(got, test.steps) || last.Title != text(i18n.SetupFailed) {
				t.Errorf("steps %v, title %q", got, last.Title)
			}
			reason, _, _ := strings.Cut(text(test.reason), "%d")
			expect(t, last.Text, reason)
			expect(t, last.Text, text(i18n.SetupRetry))
		})
	}

	c := newComputer()
	if code, w, _ := openWithSetupWindow(c, i18n.English); code != exitOK || w.open || len(w.asked) != 1 || len(c.changes) != 0 {
		t.Errorf("setup declined: code %d, window %t, questions %d, changes %v", code, w.open, len(w.asked), c.changes)
	}
}

func TestUpdateInTheSetupWindow(t *testing.T) {
	for _, accepted := range []bool{true, false} {
		warptest.Start(t)
		c := installed(t, true)
		c.different, c.trayOpen = true, true
		code, w, _ := openWithSetupWindow(c, i18n.English, accepted)
		if code != exitOK || !c.trayOpen || w.open || c.changed("install program") != accepted {
			t.Errorf("accepted %t: code %d, changes %v", accepted, code, c.changes)
		}
		if found := w.saw(text(i18n.StepWiresock), i18n.English.Text(i18n.WiresockFound, "3.10.1.0")); found != accepted {
			t.Errorf("accepted %t: WireSock shown as installed %t", accepted, found)
		}
	}
	// Nothing to set up, so no window.
	if _, w, _ := openWithSetupWindow(installed(t, true), i18n.English); len(w.looks) != 0 {
		t.Errorf("shown %+v", w.looks)
	}
}
