package main

import (
	"bytes"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"wirecord/internal/i18n"
	"wirecord/internal/probe"
	"wirecord/internal/profile"
	"wirecord/internal/wiresock"
)

func pause(c *fakeComputer) { c.state.PausedAt = time.Now().Add(-time.Minute) }

// guardOn makes one check as the daemon does.
func guardOn(c *fakeComputer, networkChanged bool) (output string, err error) {
	var out bytes.Buffer
	err = newApp(i18n.English, input(""), &out, &out, asSystem{c}).guard(networkChanged)
	return out.String(), err
}

func TestGuard(t *testing.T) {
	const timer, network = false, true
	long := func(c *fakeComputer) { c.state.PausedAt = time.Now().Add(-retryAfter) }
	blocked := func(c *fakeComputer) { c.works = "none" }
	tests := map[string]struct {
		network bool
		running bool
		change  []func(*fakeComputer)
		started bool // The guard started the service.
		runs    bool // The service runs afterwards.
		paused  bool
		took    time.Duration
	}{
		"connected":            {timer, true, nil, false, true, false, 0},
		"connected after boot": {timer, true, []func(*fakeComputer){pause}, false, true, false, 0},
		"no internet": {timer, true, []func(*fakeComputer){blocked, func(c *fakeComputer) { c.offline = true }},
			true, true, false, connectLimit},
		"no network": {timer, true, []func(*fakeComputer){blocked, func(c *fakeComputer) { c.noNet = true }},
			false, true, false, 0},
		"WARP is blocked":            {timer, true, []func(*fakeComputer){blocked}, false, false, true, connectLimit},
		"too early to retry":         {timer, false, []func(*fakeComputer){pause}, false, false, true, 0},
		"retry works":                {timer, false, []func(*fakeComputer){long}, true, true, false, 0},
		"retry fails":                {timer, false, []func(*fakeComputer){long, blocked}, true, false, true, connectLimit},
		"new network":                {network, false, []func(*fakeComputer){pause}, true, true, false, 0},
		"new network, still blocked": {network, false, []func(*fakeComputer){pause, blocked}, true, false, true, connectLimit},
		"stopped by the user":        {network, false, nil, false, false, false, 0},
		"app is connected": {network, false, []func(*fakeComputer){pause, func(c *fakeComputer) { c.desktop = wiresock.AppConnected }},
			false, false, true, 0},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				c, begin := installed(t, test.running), time.Now()
				c.admin = true
				c.state.Masking = string(profile.Plain)
				for _, change := range test.change {
					change(c)
				}
				before := *c.state
				if output, err := guardOn(c, test.network); err != nil || output != "" {
					t.Errorf("%v, output %q", err, output)
				}
				if c.changed("start") != test.started || c.service.Running != test.runs || c.state.PausedAt.IsZero() == test.paused {
					t.Errorf("changes %v, running %t, state %+v", c.changes, c.service.Running, *c.state)
				}
				if took := time.Since(begin); took != test.took {
					t.Errorf("took %s, want %s", took, test.took)
				}
				// After a failed try the next one must wait again.
				if test.paused && test.took > 0 && time.Since(c.state.PausedAt) > time.Second {
					t.Errorf("paused at %s", c.state.PausedAt)
				}
				if before.PausedAt = c.state.PausedAt; before != *c.state {
					t.Errorf("state changed to %+v", *c.state)
				}
				if c.changed("stop") && !c.pausedAtStop && !test.started {
					t.Error("the service was stopped before the pause was saved")
				}
				if c.locked {
					t.Error("the lock was not released")
				}
			})
		})
	}
}

func TestGuardLeavesOtherThingsAlone(t *testing.T) {
	busy := installed(t, true)
	busy.works, busy.locked = "none", true
	other := installed(t, true)
	other.service.Command = `x service -config "` + otherConfig + `"`
	for name, c := range map[string]*fakeComputer{"another command runs": busy, "other service": other, "not set up": newComputer()} {
		_, _ = guardOn(c, true)
		if len(c.changes) != 0 {
			t.Errorf("%s: changes %v", name, c.changes)
		}
	}
	if _, err := guardOn(busy, false); err != nil {
		t.Errorf("a busy lock is not a failure: %v", err)
	}
}

func TestGuardPausesWhenTheServiceDoesNotStart(t *testing.T) {
	c := installed(t, false)
	pause(c)
	before := c.state.PausedAt
	c.fail["start"] = &wiresock.StartError{Err: errors.New("timeout")}
	_, _ = guardOn(c, true)
	if c.service.Running || !c.state.PausedAt.After(before) {
		t.Errorf("running %t, paused at %s", c.service.Running, c.state.PausedAt)
	}
}

// Without the internet the tunnel is stopped for a moment. If it cannot start
// again, it must count as paused and not as stopped by the user.
func TestGuardKeepsTryingWithoutInternet(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := installed(t, true)
		c.works, c.offline = "none", true
		c.fail["start"] = &wiresock.StartError{Err: errors.New("timeout")}
		if _, err := guardOn(c, false); err == nil || c.state.PausedAt.IsZero() {
			t.Errorf("%v, state %+v", err, *c.state)
		}
		c.fail, c.works, c.offline = map[string]error{}, profile.Plain, false
		if _, err := guardOn(c, true); err != nil || !c.service.Running || !c.state.PausedAt.IsZero() {
			t.Errorf("%v, running %t, state %+v", err, c.service.Running, *c.state)
		}
	})
}

func TestGuardClearsAWrongAddress(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := installed(t, false)
		pause(c)
		c.discord = probe.DiscordDNS
		_, _ = guardOn(c, true)
		if !c.changed("flush") {
			t.Errorf("changes %v", c.changes)
		}
	})
}

func TestCommandsWaitForTheLock(t *testing.T) {
	for name, answers := range map[string]string{"setup": "", "up": "", "down": "", "remove": "y\nn\n"} {
		c := installed(t, true)
		c.locked = true
		code, output := runOn(c, i18n.English, answers, name)
		if code != exitFailure || len(c.changes) != 0 {
			t.Errorf("%s: code %d, changes %v", name, code, c.changes)
		}
		expect(t, output, text(i18n.Locked))
	}
}
