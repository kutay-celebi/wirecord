package main

import (
	"errors"
	"time"

	"wirecord/internal/i18n"
	"wirecord/internal/probe"
	"wirecord/internal/tray"
)

const (
	// lookInterval is how often the tray app looks at the service, and
	// checkInterval how often it uses the tunnel to see whether WARP answers.
	lookInterval  = 5 * time.Second
	checkInterval = time.Minute
)

// openTray shows the icon. When the user has just signed in, it also applies
// the choice whether wirecord starts with the computer: Windows can keep
// services as they were when the computer was shut down.
func openTray(signedIn bool) func(*app) error {
	return func(a *app) error {
		a.useWindows("")
		if signedIn {
			// Windows runs this for every user of the computer.
			state, err := a.computer.ReadState()
			if user, _, _ := a.computer.Users(); err != nil || user.SID != state.TargetSID {
				return nil
			}
			if state.ManualStart {
				a.view, a.quiet = quietView{a.view}, true
				return down(a)
			}
		}
		labels := tray.Labels{
			Version:    version,
			Reconnect:  a.lang.Text(i18n.TrayReconnect),
			Disconnect: a.lang.Text(i18n.TrayDisconnect),
			Autostart:  a.lang.Text(i18n.TrayAutostart),
			Close:      a.lang.Text(i18n.TrayClose),
		}
		events := make(chan tray.Event, 8)
		return a.runTray(labels, events, func(show func(tray.Look)) {
			a.view = trayView{a.view}
			t := &trayApp{app: a, show: show, events: events, checks: make(chan checked, 1), updates: newUpdates()}
			t.run(signedIn)
		})
	}
}

// trayView shows only what the user must know. Its windows do not stop the app.
type trayView struct{ view }

func (trayView) show(message)     {}
func (v trayView) note(m message) { go v.view.note(m) }
func (v trayView) fail(m message) { go v.view.fail(m) }

// quietView reports nothing about what the user did not start.
type quietView struct{ view }

func (quietView) show(message) {}
func (quietView) fail(message) {}

type checked struct {
	generation int
	connected  bool
}

type trayApp struct {
	*app
	show   func(tray.Look)
	events <-chan tray.Event
	look   tray.Look

	checks     chan checked
	checking   bool
	generation int // Grows when the service changes, so older checks are ignored.
	known      bool
	connected  bool
	checkedAt  time.Time

	// flush is set until a tunnel that was on before the app has connected. A
	// program can have cached a wrong address before the service started.
	flush bool

	updates updates
}

// run returns when the icon should go.
func (t *trayApp) run(signedIn bool) {
	service, err := t.ownService()
	if t.flush = signedIn && err == nil && service.Running; t.flush {
		// The network may not be ready yet. up would give up too early.
		t.refresh()
	} else {
		t.connect(signedIn)
	}
	ticker := time.NewTicker(lookInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			t.refresh()
			t.searchUpdate()
		case result := <-t.checks:
			t.finishCheck(result)
		case found := <-t.updates.found:
			t.finishSearch(found)
		case event := <-t.events:
			if t.handle(event) {
				// The check runs from the installed copy, which setup and remove
				// want to replace.
				if t.checking {
					<-t.checks
				}
				return
			}
		}
	}
}

func (t *trayApp) handle(event tray.Event) (quit bool) {
	switch event {
	case tray.Reconnect:
		t.connect(false)
	case tray.Disconnect:
		t.work(i18n.TrayStopping, t.stop)
	case tray.Opened:
		if t.refresh(); t.look.State != tray.Connected {
			t.connect(false)
		}
	case tray.ToggleAutostart:
		name := "autostart-on"
		if t.look.Autostart {
			name = "autostart-off"
		}
		t.work(i18n.TraySaving, func() error { return t.asAdministrator(name) })
	case tray.Update:
		t.openDownloads()
	case tray.Close:
		return t.work(i18n.TrayClosing, t.stop) && !t.openedAgain()
	case tray.Quit:
		return true
	}
	return false
}

func (t *trayApp) stop() error {
	if err := down(t.app); !errors.Is(err, errNotInstalled) {
		return err
	}
	return nil // There is no tunnel to stop.
}

// openedAgain connects when the user has opened wirecord while it was closing.
func (t *trayApp) openedAgain() bool {
	select {
	case event := <-t.events:
		return event == tray.Opened && !t.handle(event)
	default:
		return false
	}
}

func (t *trayApp) connect(quiet bool) {
	t.flush = false
	if quiet {
		loud := t.view
		t.view, t.quiet = quietView{loud}, true
		defer func() { t.view, t.quiet = loud, false }()
	}
	t.work(i18n.TrayConnecting, func() error { return up(t.app) })
}

// work shows that something is going on until run has finished.
func (t *trayApp) work(status i18n.Key, run func() error) (ok bool) {
	t.generation++
	t.set(tray.Look{State: tray.Busy, Locked: true, Status: t.lang.Text(status), Autostart: t.look.Autostart})
	err := run()
	if err != nil {
		t.finish(err)
	}
	t.generation++
	t.known = false
	t.refresh()
	return err == nil
}

// refresh shows the state of the service, and of the last check when it runs.
func (t *trayApp) refresh() {
	look := tray.Look{State: tray.Off, Status: t.lang.Text(i18n.TrayOff)}
	if state, err := t.computer.ReadState(); err == nil {
		look.Autostart = !state.ManualStart
	}
	service, err := t.ownService()
	switch {
	case err == nil && service.Running:
		look.Disconnect = true
		if !t.known || time.Since(t.checkedAt) >= checkInterval {
			t.startCheck()
		}
		switch {
		case !t.known:
			look.State, look.Status = tray.Busy, t.lang.Text(i18n.TrayChecking)
		case t.connected:
			look.State, look.Status = tray.Connected, t.lang.Text(i18n.TrayConnected)
		default:
			look.State, look.Status = tray.NoConnection, t.lang.Text(i18n.TrayNoConnection)
		}
	case err == nil && t.paused(service):
		look.State, look.Status = tray.Paused, t.lang.Text(i18n.TrayPaused)
		fallthrough
	default:
		if t.known || t.checking {
			t.generation++
		}
		t.known = false
	}
	look.Reconnect = look.State == tray.Off || look.State == tray.Paused || look.State == tray.NoConnection
	t.set(look)
}

func (t *trayApp) set(look tray.Look) {
	look.Update = t.updateLabel()
	if look != t.look {
		t.look = look
		t.show(look)
	}
}

func (t *trayApp) startCheck() {
	if t.checking {
		return
	}
	t.checking = true
	generation := t.generation
	go func() {
		result, err := t.computer.Check()
		t.checks <- checked{generation, err == nil && result.Warp == probe.WarpOn}
	}()
}

func (t *trayApp) finishCheck(result checked) {
	t.checking = false
	if result.generation == t.generation {
		t.known, t.connected, t.checkedAt = true, result.connected, time.Now()
		if t.flush && t.connected {
			t.connect(true)
			return
		}
	}
	t.refresh()
}
