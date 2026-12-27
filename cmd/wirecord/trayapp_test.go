package main

import (
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"wirecord/internal/desktop"
	"wirecord/internal/discord"
	"wirecord/internal/i18n"
	"wirecord/internal/tray"
	"wirecord/internal/wiresock"
)

// shownTray is a tray app that runs in a test.
type shownTray struct {
	t       *testing.T
	look    tray.Look
	looks   []tray.State
	events  chan tray.Event
	dialogs *fakeDialogs
	shown   bool
	closed  bool
	code    int

	computer *fakeComputer
	labels   tray.Labels
}

// startTray must run in a synctest bubble, and the app must be closed there.
func startTray(t *testing.T, c *fakeComputer, command string, answers ...bool) *shownTray {
	s := &shownTray{t: t, computer: c, dialogs: &fakeDialogs{answers: answers}}
	a := newApp(i18n.English, input(""), nil, nil, c)
	a.dialogs = s.dialogs
	a.runTray = func(labels tray.Labels, events chan tray.Event, work func(func(tray.Look))) error {
		s.labels, s.events, s.shown = labels, events, true
		work(func(look tray.Look) {
			s.look = look
			s.looks = append(s.looks, look.State)
		})
		return nil
	}
	go func() {
		s.code = a.run([]string{command})
		s.closed = true
	}()
	synctest.Wait()
	return s
}

func (s *shownTray) send(event tray.Event) {
	s.events <- event
	synctest.Wait()
}

func (s *shownTray) wait(d time.Duration) {
	time.Sleep(d)
	synctest.Wait()
}

func (s *shownTray) expect(state tray.State, status i18n.Key) {
	s.t.Helper()
	reconnect := state == tray.Off || state == tray.Paused || state == tray.NoConnection
	disconnect := state == tray.Connected || state == tray.NoConnection
	if s.look.State != state || s.look.Disconnect != disconnect || s.look.Status != text(status) || s.look.Reconnect != reconnect || s.look.Locked {
		s.t.Errorf("the icon shows %+v, want %s", s.look, text(status))
	}
}

func inBubble(t *testing.T, name string, test func(t *testing.T)) {
	t.Run(name, func(t *testing.T) { synctest.Test(t, test) })
}

func TestTrayShowsTheTunnel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := withDaemon(t, false)
		s := startTray(t, c, tray.Command)
		if !c.service.Running || s.looks[0] != tray.Busy {
			t.Errorf("running %t, looks %v", c.service.Running, s.looks)
		}
		s.expect(tray.Connected, i18n.TrayConnected)

		works := c.works
		c.works = "none"
		s.wait(2 * time.Minute)
		s.expect(tray.NoConnection, i18n.TrayNoConnection)
		c.works = works
		s.wait(2 * time.Minute)
		s.expect(tray.Connected, i18n.TrayConnected)

		c.service.Running = false // wirecord down in a terminal.
		s.wait(10 * time.Second)
		s.expect(tray.Off, i18n.TrayOff)

		c.state.PausedAt = time.Now() // The guard.
		s.wait(10 * time.Second)
		s.expect(tray.Paused, i18n.TrayPaused)

		s.send(tray.Reconnect)
		s.expect(tray.Connected, i18n.TrayConnected)
		if !c.state.PausedAt.IsZero() || len(s.dialogs.fails) != 0 {
			t.Errorf("state %+v, failures %q", *c.state, s.dialogs.fails)
		}
		s.send(tray.Quit)
		if !s.closed || !c.service.Running {
			t.Errorf("closed %t, running %t", s.closed, c.service.Running)
		}
	})
}

func TestTrayReportsAFailedConnection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := withDaemon(t, false)
		c.works = "none"
		s := startTray(t, c, tray.Command)
		if !s.look.Locked || s.look.State != tray.Busy {
			t.Errorf("the icon shows %+v", s.look)
		}
		s.wait(3*connectLimit + time.Second)
		s.expect(tray.Paused, i18n.TrayPaused)
		if len(s.dialogs.fails) != 1 {
			t.Fatalf("failures %q", s.dialogs.fails)
		}
		expect(t, s.dialogs.fails[0], "wirecord doctor")
		s.send(tray.Quit)
	})
}

func TestTrayAsksAboutTheApp(t *testing.T) {
	for name, accepted := range map[string]bool{"accepted": true, "declined": false} {
		inBubble(t, name, func(t *testing.T) {
			c := withDaemon(t, false)
			c.desktop = wiresock.AppConnected
			s := startTray(t, c, tray.Command, accepted)
			if len(s.dialogs.asked) != 1 || c.service.Running != accepted || (c.desktop == wiresock.AppConnected) == accepted {
				t.Errorf("questions %q, running %t, app %d", s.dialogs.asked, c.service.Running, c.desktop)
			}
			if accepted {
				s.expect(tray.Connected, i18n.TrayConnected)
			} else {
				s.expect(tray.Off, i18n.TrayOff)
			}
			s.send(tray.Quit)
		})
	}
}

func TestTrayCloseStopsTheTunnel(t *testing.T) {
	inBubble(t, "connected", func(t *testing.T) {
		c := withDaemon(t, true)
		s := startTray(t, c, tray.Command)
		s.send(tray.Close)
		if !s.closed || c.service.Running {
			t.Errorf("closed %t, running %t", s.closed, c.service.Running)
		}
	})
	inBubble(t, "paused", func(t *testing.T) {
		c := withDaemon(t, true)
		s := startTray(t, c, tray.Command)
		c.service.Running, c.state.PausedAt = false, time.Now()
		s.send(tray.Close)
		if !s.closed || !c.state.PausedAt.IsZero() {
			t.Errorf("closed %t, state %+v", s.closed, *c.state)
		}
	})
	inBubble(t, "not installed any more", func(t *testing.T) {
		c := withDaemon(t, true)
		s := startTray(t, c, tray.Command)
		c.service = wiresock.ServiceInfo{}
		s.send(tray.Close)
		if !s.closed || len(s.dialogs.fails) != 0 {
			t.Errorf("closed %t, failures %q", s.closed, s.dialogs.fails)
		}
	})
	inBubble(t, "cannot be stopped", func(t *testing.T) {
		c := withDaemon(t, true)
		s := startTray(t, c, tray.Command)
		c.locked = true
		s.send(tray.Close)
		if s.closed || len(s.dialogs.fails) != 1 {
			t.Errorf("closed %t, failures %q", s.closed, s.dialogs.fails)
		}
		s.expect(tray.Connected, i18n.TrayConnected)
		s.send(tray.Quit)
	})
}

func TestTrayDisconnect(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := withDaemon(t, true)
		s := startTray(t, c, tray.Command)
		s.send(tray.Disconnect)
		if s.closed || c.service.Running {
			t.Errorf("closed %t, running %t", s.closed, c.service.Running)
		}
		s.expect(tray.Off, i18n.TrayOff)
		s.wait(2 * checkInterval)
		s.expect(tray.Off, i18n.TrayOff)

		s.send(tray.Reconnect)
		s.expect(tray.Connected, i18n.TrayConnected)

		c.locked = true
		s.send(tray.Disconnect)
		if len(s.dialogs.fails) != 1 {
			t.Errorf("failures %q", s.dialogs.fails)
		}
		s.expect(tray.Connected, i18n.TrayConnected)
		s.send(tray.Quit)
	})
}

func TestTrayAutostart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := withDaemon(t, true)
		s := startTray(t, c, tray.Command)
		if !s.look.Autostart {
			t.Error("the mark is missing after the first setup")
		}
		s.send(tray.ToggleAutostart)
		if s.look.Autostart || !c.state.ManualStart || c.automatic || !c.service.Running {
			t.Errorf("mark %t, state %+v, running %t", s.look.Autostart, *c.state, c.service.Running)
		}
		c.fail["set start"] = errors.New("broken")
		s.send(tray.ToggleAutostart)
		if s.look.Autostart || !c.state.ManualStart || len(s.dialogs.fails) != 1 {
			t.Errorf("mark %t, state %+v, failures %q", s.look.Autostart, *c.state, s.dialogs.fails)
		}
		s.send(tray.Quit)
	})
}

func TestTrayOpenedAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := withDaemon(t, true)
		s := startTray(t, c, tray.Command)
		changes := len(c.changes)
		s.send(tray.Opened)
		if len(c.changes) != changes {
			t.Errorf("a working tunnel was changed: %v", c.changes)
		}
		c.service.Running = false
		s.send(tray.Opened)
		if !c.service.Running {
			t.Error("the tunnel stayed off")
		}
		s.expect(tray.Connected, i18n.TrayConnected)
		s.send(tray.Quit)
	})
}

func TestTrayAtSignIn(t *testing.T) {
	inBubble(t, "tunnel is on", func(t *testing.T) {
		c := withDaemon(t, true)
		s := startTray(t, c, desktop.LogonCommand)
		s.expect(tray.Connected, i18n.TrayConnected)
		// A program may have looked up Discord before the service started.
		if !c.changed("flush") || c.changed("stop") {
			t.Errorf("changes %v", c.changes)
		}
		s.send(tray.Quit)
	})
	inBubble(t, "network is slow", func(t *testing.T) {
		c := withDaemon(t, true)
		works := c.works
		c.works = "none"
		s := startTray(t, c, desktop.LogonCommand)
		s.wait(time.Minute)
		if c.changed("stop") || len(s.dialogs.fails) != 0 {
			t.Errorf("changes %v, failures %q", c.changes, s.dialogs.fails)
		}
		c.works = works
		s.wait(2 * time.Minute)
		s.expect(tray.Connected, i18n.TrayConnected)
		if !c.changed("flush") {
			t.Error("the DNS cache was not cleared")
		}
		s.send(tray.Quit)
	})
	inBubble(t, "fast startup kept the tunnel off", func(t *testing.T) {
		c := withDaemon(t, false)
		s := startTray(t, c, desktop.LogonCommand)
		s.expect(tray.Connected, i18n.TrayConnected)
		s.send(tray.Quit)
	})
	inBubble(t, "nothing works", func(t *testing.T) {
		c := withDaemon(t, false)
		c.works = "none"
		s := startTray(t, c, desktop.LogonCommand)
		s.wait(time.Minute)
		s.expect(tray.Paused, i18n.TrayPaused)
		if len(s.dialogs.fails) != 0 {
			t.Errorf("failures %q", s.dialogs.fails)
		}
		s.send(tray.Quit)
	})
}

func TestNothingOpensAtSignInWithoutTheChoice(t *testing.T) {
	for _, state := range []string{"on", "paused", "off"} {
		inBubble(t, state, func(t *testing.T) {
			c := withDaemon(t, state == "on")
			c.state.ManualStart = true
			if state == "paused" {
				c.state.PausedAt = time.Now()
			}
			s := startTray(t, c, desktop.LogonCommand)
			if s.shown || !s.closed || c.service.Running || !c.state.PausedAt.IsZero() || c.changed("start") {
				t.Errorf("shown %t, running %t, state %+v", s.shown, c.service.Running, *c.state)
			}
			if d := s.dialogs; len(d.infos)+len(d.fails)+len(d.asked)+len(d.steps) != 0 {
				t.Errorf("windows were opened: %+v", d)
			}
		})
	}
}

// Windows ends the message loop of the icon when the user signs out. Only Close
// may stop the tunnel.
func TestSigningOutKeepsTheTunnel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := withDaemon(t, true)
		a := newApp(i18n.English, input(""), nil, nil, c)
		a.dialogs = &fakeDialogs{}
		var events chan tray.Event
		a.runTray = func(_ tray.Labels, queue chan tray.Event, work func(func(tray.Look))) error {
			events = queue
			go work(func(tray.Look) {})
			synctest.Wait()
			return nil
		}
		if code := a.run([]string{tray.Command}); code != exitOK || !c.service.Running || c.changed("stop") {
			t.Errorf("code %d, running %t, changes %v", code, c.service.Running, c.changes)
		}
		events <- tray.Quit // The test must not leave the other goroutine behind.
		synctest.Wait()
	})
}

// The entry in the startup apps runs for every user of the computer.
func TestNothingHappensWhenAnotherUserSignsIn(t *testing.T) {
	for name, change := range map[string]func(*fakeComputer){
		"another user": func(c *fakeComputer) { c.running = discord.User{SID: "S-1-5-21-1-2-3-1002"} },
		"not set up":   func(c *fakeComputer) { c.state = nil },
	} {
		inBubble(t, name, func(t *testing.T) {
			for _, manual := range []bool{true, false} {
				c := withDaemon(t, true)
				c.state.ManualStart = manual
				change(c)
				s := startTray(t, c, desktop.LogonCommand)
				if s.shown || !s.closed || s.code != exitOK || len(c.changes) != 0 || c.asked != 0 || len(s.dialogs.fails) != 0 {
					t.Errorf("shown %t, code %d, changes %v", s.shown, s.code, c.changes)
				}
			}
		})
	}
}

func TestSigningInNeverAsksForPermission(t *testing.T) {
	for _, manual := range []bool{true, false} {
		synctest.Test(t, func(t *testing.T) {
			c := withDaemon(t, manual)
			c.state.ManualStart, c.daemonRuns, c.declined = manual, false, false
			s := startTray(t, c, desktop.LogonCommand)
			if len(c.changes) != 0 || len(s.dialogs.fails) != 0 {
				t.Errorf("changes %v, failures %q", c.changes, s.dialogs.fails)
			}
			if s.shown {
				s.send(tray.Reconnect) // Now the user has asked for something.
				if !c.service.Running {
					t.Error("the user could not connect")
				}
				s.send(tray.Quit)
			}
		})
	}
}
