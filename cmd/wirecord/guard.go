package main

import (
	"errors"
	"time"

	"wirecord/internal/i18n"
	"wirecord/internal/probe"
	"wirecord/internal/store"
	"wirecord/internal/wiresock"
)

const (
	// retryAfter is how long a paused tunnel waits when no network is
	// connected in the meantime. Each try stops all DNS for connectLimit.
	retryAfter = 30 * time.Minute

	// lockWait is longer than a guard needs, so a command does not fail
	// because of one.
	lockWait = 90 * time.Second
)

// guard protects the internet of other programs. The tunnel carries all DNS
// queries, so nothing can be resolved while WARP cannot be reached.
func (a *app) guard(networkChanged bool) error {
	c := a.computer
	service, err := a.ownService()
	if err != nil {
		return err
	}
	release, err := c.Lock(0)
	if errors.Is(err, store.ErrLocked) {
		return nil // The other command knows better what the user wants.
	}
	if err != nil {
		return err
	}
	defer release()

	state, err := c.ReadState()
	if err != nil {
		return err
	}
	if service, err = a.ownService(); err != nil {
		return err
	}
	if service.Running {
		return a.watch(state)
	}
	due := networkChanged || time.Since(state.PausedAt) >= retryAfter
	// A tunnel that is off but not paused was stopped by the user.
	if state.PausedAt.IsZero() || !due || c.State() == wiresock.AppConnected {
		// The tunnel may have ended without wirecord, such as with the computer.
		_, err := c.SetDiscordDNS(false)
		return err
	}
	return a.retry(state)
}

// watch pauses a running tunnel that has lost WARP. Without any internet it
// keeps the tunnel, which connects by itself when the internet is back.
func (a *app) watch(state store.State) error {
	if !a.computer.HasNetwork() {
		return nil
	}
	result, err := probe.Wait(connectLimit, a.computer.Check)
	if err != nil {
		return err
	}
	if result.Warp == probe.WarpOn {
		return errors.Join(a.resume(state), a.keepDiscordDNS())
	}
	// The tunnel covers this program too, so it sees the internet only while
	// the tunnel is off.
	if err := a.pause(state); err != nil || a.computer.Online() {
		return err
	}
	if err := startTunnel(a.computer); err != nil {
		return err // The tunnel stays paused, so it is tried again.
	}
	state.PausedAt = time.Time{}
	return a.computer.WriteState(state)
}

// keepDiscordDNS brings the rule back when something else has removed it.
func (a *app) keepDiscordDNS() error {
	changed, err := a.computer.SetDiscordDNS(true)
	if err != nil || !changed {
		return err
	}
	return a.computer.FlushDNS()
}

func (a *app) retry(state store.State) error {
	tunnel := &serviceTunnel{a.computer, state}
	result, err := attempt(tunnel)
	if err != nil || result.Warp != probe.WarpOn {
		return errors.Join(err, a.pause(state))
	}
	return a.resume(state)
}

// pause writes the state first: a tunnel that is off without a pause counts as
// stopped by the user and would never be tried again.
func (a *app) pause(state store.State) error {
	state.PausedAt = time.Now()
	return errors.Join(a.computer.WriteState(state), stopTunnel(a.computer))
}

// resume forgets an earlier pause.
func (a *app) resume(state store.State) error {
	if state.PausedAt.IsZero() {
		return nil
	}
	state.PausedAt = time.Time{}
	return a.computer.WriteState(state)
}

// lock keeps the guard and other commands away until release is called.
func (a *app) lock() (release func(), err error) { return a.computer.Lock(lockWait) }

// paused reports whether the guard has stopped the tunnel.
func (a *app) paused(service wiresock.ServiceInfo) bool {
	state, err := a.computer.ReadState()
	return err == nil && !service.Running && !state.PausedAt.IsZero()
}

func (a *app) printStopped(service wiresock.ServiceInfo) {
	if a.paused(service) {
		a.print(i18n.StatusPaused)
	} else {
		a.print(i18n.StatusOff)
	}
}
