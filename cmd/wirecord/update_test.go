package main

import (
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"wirecord/internal/desktop"
	"wirecord/internal/i18n"
	"wirecord/internal/release"
	"wirecord/internal/tray"
)

func (s *shownTray) expectUpdate(version string, notices ...string) {
	s.t.Helper()
	want := ""
	if version != "" {
		want = i18n.English.Text(i18n.TrayUpdate, version)
	}
	if s.look.Update != want {
		s.t.Errorf("the menu offers %q, want %q", s.look.Update, want)
	}
	var titles []string
	for _, notice := range notices {
		titles = append(titles, i18n.English.Text(i18n.UpdateTitle, notice))
	}
	if !slices.Equal(s.computer.notices, titles) {
		s.t.Errorf("notifications %q, want %q", s.computer.notices, titles)
	}
}

func TestTrayTellsAboutANewVersion(t *testing.T) {
	setVersion(t, "0.1.0")
	synctest.Test(t, func(t *testing.T) {
		c := withDaemon(t, true)
		c.latest = "0.2.0"
		s := startTray(t, c, tray.Command)
		s.wait(firstSearch - time.Second)
		if c.searches != 0 {
			t.Error("the search disturbs the start of the tunnel")
		}
		s.wait(2 * lookInterval)
		s.expect(tray.Connected, i18n.TrayConnected)
		s.expectUpdate("0.2.0", "0.2.0")
		if c.notified != "0.2.0" {
			t.Errorf("saved %q", c.notified)
		}

		want := desktop.Notice{Title: "wirecord 0.2.0 is out", Text: i18n.English.Text(i18n.UpdateText),
			Open: "Open download page", Close: "Close", Page: release.Page}
		if c.notice != want {
			t.Errorf("notice %+v, want %+v", c.notice, want)
		}

		s.wait(3 * searchPeriod)
		if c.searches != 4 {
			t.Errorf("%d searches in three days", c.searches)
		}
		s.expectUpdate("0.2.0", "0.2.0")

		// The offer stays in every state.
		c.service.Running = false
		s.wait(2 * lookInterval)
		s.expect(tray.Off, i18n.TrayOff)
		s.expectUpdate("0.2.0", "0.2.0")
		c.works = "none"
		s.events <- tray.Reconnect
		synctest.Wait()
		if !s.look.Locked {
			t.Errorf("the icon shows %+v", s.look)
		}
		s.expectUpdate("0.2.0", "0.2.0")
		s.wait(3*connectLimit + time.Second)
		s.expect(tray.Paused, i18n.TrayPaused)
		s.expectUpdate("0.2.0", "0.2.0")

		c.latest = "0.3.0"
		s.wait(searchPeriod + time.Minute)
		s.expectUpdate("0.3.0", "0.2.0", "0.3.0")

		c.latest = "0.1.0" // The new versions were taken back.
		s.wait(searchPeriod + time.Minute)
		s.expectUpdate("", "0.2.0", "0.3.0")
		if c.notice != (desktop.Notice{}) {
			t.Errorf("the notice %+v stays", c.notice)
		}
		s.send(tray.Quit)
	})
}

func TestTrayShowsItsVersion(t *testing.T) {
	for _, v := range []string{"0.1.0", "0.2.0-rc.1", "dev"} {
		setVersion(t, v)
		synctest.Test(t, func(t *testing.T) {
			s := startTray(t, withDaemon(t, true), tray.Command)
			if s.labels.Version != v {
				t.Errorf("the menu shows %q, want %q", s.labels.Version, v)
			}
			s.send(tray.Quit)
		})
	}
}

func TestTrayNotifiesOncePerVersion(t *testing.T) {
	setVersion(t, "0.1.0")
	start := func(t *testing.T, change func(*fakeComputer)) (*fakeComputer, *shownTray) {
		c := withDaemon(t, true)
		c.latest = "0.2.0"
		s := startTray(t, c, tray.Command)
		change(c)
		s.wait(firstSearch + lookInterval)
		return c, s
	}
	inBubble(t, "after a restart", func(t *testing.T) {
		_, s := start(t, func(c *fakeComputer) { c.notified = "0.2.0" })
		s.expectUpdate("0.2.0")
		s.send(tray.Quit)
	})
	inBubble(t, "a later version after a restart", func(t *testing.T) {
		c, s := start(t, func(c *fakeComputer) { c.notified, c.latest = "0.2.0", "0.3.0" })
		s.expectUpdate("0.3.0", "0.3.0")
		if c.notified != "0.3.0" {
			t.Errorf("saved %q", c.notified)
		}
		s.send(tray.Quit)
	})
	inBubble(t, "cannot be saved", func(t *testing.T) {
		_, s := start(t, func(c *fakeComputer) { c.fail["save notified"] = errors.New("broken") })
		s.wait(3 * searchPeriod)
		s.expectUpdate("0.2.0", "0.2.0")
		if len(s.dialogs.fails) != 0 {
			t.Errorf("failures %q", s.dialogs.fails)
		}
		s.send(tray.Quit)
	})
	inBubble(t, "Windows does not take it", func(t *testing.T) {
		c, s := start(t, func(c *fakeComputer) { c.fail["show notice"] = errors.New("unknown app") })
		s.expectUpdate("0.2.0")
		if c.notified != "" {
			t.Errorf("saved %q", c.notified)
		}
		delete(c.fail, "show notice")
		s.wait(searchPeriod)
		s.expectUpdate("0.2.0", "0.2.0")
		s.send(tray.Quit)
	})
}

func TestTrayHasNothingToTell(t *testing.T) {
	for name, test := range map[string]struct{ version, latest string }{
		"current":     {"0.2.0", "0.2.0"},
		"newer":       {"0.3.0", "0.2.0"},
		"local build": {"dev", "0.2.0"},
	} {
		t.Run(name, func(t *testing.T) {
			setVersion(t, test.version)
			synctest.Test(t, func(t *testing.T) {
				c := withDaemon(t, true)
				c.latest = test.latest
				s := startTray(t, c, tray.Command)
				s.wait(searchPeriod + 2*firstSearch)
				s.expectUpdate("")
				if (c.searches == 0) != (test.version == "dev") {
					t.Errorf("%d searches", c.searches)
				}
				s.send(tray.Quit)
			})
		})
	}
}

func TestTraySearchesAgainAfterAnError(t *testing.T) {
	setVersion(t, "0.1.0")
	synctest.Test(t, func(t *testing.T) {
		c := withDaemon(t, true)
		s := startTray(t, c, tray.Command)
		s.wait(firstSearch + lookInterval)
		s.wait(searchRetry - 2*lookInterval)
		if c.searches != 1 {
			t.Errorf("%d searches in the first hour", c.searches)
		}
		s.expect(tray.Connected, i18n.TrayConnected)
		s.expectUpdate("")
		if d := s.dialogs; len(d.infos)+len(d.fails)+len(d.asked) != 0 {
			t.Errorf("windows were opened: %+v", d)
		}
		c.latest = "0.2.0"
		s.wait(4 * lookInterval)
		s.expectUpdate("0.2.0", "0.2.0")

		c.latest = "" // An offer does not go away because GitHub is down.
		s.wait(searchPeriod + time.Minute)
		s.expectUpdate("0.2.0", "0.2.0")
		s.send(tray.Quit)
	})
}

func TestSlowSearchHoldsNothingUp(t *testing.T) {
	setVersion(t, "0.1.0")
	synctest.Test(t, func(t *testing.T) {
		c := withDaemon(t, true)
		c.latest, c.answer = "0.2.0", make(chan struct{})
		s := startTray(t, c, tray.Command)
		s.wait(firstSearch + 2*lookInterval)
		s.send(tray.Disconnect)
		s.expect(tray.Off, i18n.TrayOff)
		s.wait(searchPeriod)
		if c.searches != 1 {
			t.Errorf("%d searches at the same time", c.searches)
		}
		s.send(tray.Close)
		if !s.closed {
			t.Error("the app waits for GitHub")
		}
		close(c.answer) // The test must not leave the search behind.
	})
}

// The clock for measuring time can stand still while the computer sleeps, so
// the time of the next search must not have one.
func TestSleepCountsForTheSearch(t *testing.T) {
	setVersion(t, "0.1.0")
	u := newUpdates()
	if u.next != u.next.Round(0) {
		t.Error("the first search does not count the sleep")
	}
	u.wait(searchPeriod)
	if u.next != u.next.Round(0) {
		t.Error("the next search does not count the sleep")
	}
}

func TestTrayOpensTheDownloadPage(t *testing.T) {
	setVersion(t, "0.1.0")
	synctest.Test(t, func(t *testing.T) {
		c := withDaemon(t, true)
		c.latest = "0.2.0"
		s := startTray(t, c, tray.Command)
		s.wait(firstSearch + lookInterval)
		changes := len(c.changes)
		s.send(tray.Update)
		if !slices.Equal(c.pages, []string{release.Page}) || len(c.changes) != changes || !c.service.Running {
			t.Errorf("pages %q, changes %v", c.pages, c.changes)
		}
		s.expect(tray.Connected, i18n.TrayConnected)
		s.expectUpdate("0.2.0", "0.2.0")
		if c.notice != (desktop.Notice{}) {
			t.Errorf("the notice %+v stays", c.notice)
		}

		c.fail["open page"] = errors.New("no browser")
		s.send(tray.Update)
		if len(s.dialogs.fails) != 1 {
			t.Fatalf("failures %q", s.dialogs.fails)
		}
		expect(t, s.dialogs.fails[0], release.Page)
		s.send(tray.Quit)
	})
}
