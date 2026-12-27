package main

import (
	"errors"
	"time"

	"wirecord/internal/i18n"
	"wirecord/internal/probe"
	"wirecord/internal/profile"
	"wirecord/internal/store"
	"wirecord/internal/wiresock"
)

var errNotInstalled = errors.New("wirecord is not set up")

// discordError means WARP works but Discord cannot be reached through it.
type discordError struct {
	result probe.Discord
}

func (e *discordError) Error() string { return "Discord cannot be reached: " + string(e.result) }

// ownService returns errNotInstalled when the service is missing or belongs to
// another program.
func (a *app) ownService() (wiresock.ServiceInfo, error) {
	service, err := a.computer.Service()
	if err == nil && !service.Uses(a.computer.ConfigPath()) {
		err = errNotInstalled
	}
	return service, err
}

func up(a *app) error {
	service, err := a.ownService()
	if err != nil {
		return err
	}
	if err := a.makeRoom(service); err != nil {
		return err
	}
	return a.asAdministrator("up")
}

// makeRoom asks about the WireSock app before up needs administrator rights,
// because the daemon cannot ask. A working tunnel has nothing to ask.
func (a *app) makeRoom(service wiresock.ServiceInfo) error {
	if service.Running {
		if result, err := a.computer.Check(); err == nil && result.Warp == probe.WarpOn {
			return nil
		}
	}
	return a.releaseApp(a.computer)
}

func upPrivileged(a *app, _ []string) error {
	release, err := a.lock()
	if err != nil {
		return err
	}
	defer release()
	service, err := a.ownService()
	if err != nil {
		return err
	}
	state, err := a.computer.ReadState()
	if err != nil {
		return errNotInstalled
	}
	if service.Running {
		if _, err := a.computer.SetDiscordDNS(true); err != nil {
			return err
		}
		result, err := waitForDiscord(a.computer)
		if err != nil {
			return err
		}
		if result.Warp == probe.WarpOn {
			if err := a.resume(state); err != nil {
				return err
			}
			if err := a.report(result); err != nil {
				return err
			}
			a.print(i18n.AlreadyConnected)
			return nil
		}
	}
	// The user was asked a moment ago, so an unknown state is no reason to stop.
	if a.computer.State() == wiresock.AppConnected {
		return wiresock.ErrAppConnected
	}
	return a.start(state)
}

func down(a *app) error {
	service, err := a.ownService()
	if err != nil {
		return err
	}
	if !service.Running && !a.paused(service) {
		a.printStart(i18n.TunnelStopped, i18n.TunnelStoppedManual)
		return nil
	}
	return a.asAdministrator("down")
}

func downPrivileged(a *app, _ []string) error {
	release, err := a.lock()
	if err != nil {
		return err
	}
	defer release()
	if _, err := a.ownService(); err != nil {
		return err
	}
	if err := stopTunnel(a.computer); err != nil {
		return err
	}
	// The guard must not start what the user has stopped.
	if state, err := a.computer.ReadState(); err == nil {
		if err := a.resume(state); err != nil {
			return err
		}
	}
	a.printStart(i18n.TunnelStopped, i18n.TunnelStoppedManual)
	return nil
}

func status(a *app) error {
	service, err := a.ownService()
	if errors.Is(err, errNotInstalled) {
		a.print(i18n.StatusNotInstalled)
		return errReported
	}
	if err != nil {
		return err
	}
	if !service.Running {
		a.printStopped(service)
		return errReported
	}
	result, err := a.computer.Check()
	if err != nil {
		return err
	}
	if result.Warp != probe.WarpOn {
		a.print(i18n.StatusNoConnection)
		return errReported
	}
	a.print(i18n.StatusConnected)
	return nil
}

// start connects the installed service and says how it went.
func (a *app) start(state store.State) error {
	result, err := a.connect(&serviceTunnel{a.computer, state}, savedMasking(state))
	if errors.Is(err, profile.ErrDamaged) {
		return errNotInstalled
	}
	var failed *connectError
	if errors.As(err, &failed) {
		// From here on the guard tries again.
		err = errors.Join(err, a.pause(state))
	}
	if err != nil {
		return err
	}
	if err := a.report(result); err != nil {
		return err
	}
	a.printStart(i18n.Connected, i18n.ConnectedManual)
	return nil
}

// printStart picks the text that is true for how wirecord starts.
func (a *app) printStart(automatic, manual i18n.Key) {
	if state, err := a.computer.ReadState(); err == nil && state.ManualStart {
		a.print(manual)
	} else {
		a.print(automatic)
	}
}

func (a *app) report(result probe.Result) error {
	if result.Discord != probe.DiscordOK {
		return &discordError{result.Discord}
	}
	return nil
}

// serviceTunnel is the tunnel that connect works with.
type serviceTunnel struct {
	computer
	state store.State
}

func (t *serviceTunnel) Configure(masking profile.Masking) error {
	config, err := t.ReadConfig()
	if err != nil {
		return errors.Join(profile.ErrDamaged, err)
	}
	if config, err = profile.WithMasking(config, masking); err != nil {
		return err
	}
	return t.WriteConfig(config)
}

func (t *serviceTunnel) Restart() error { return errors.Join(t.StopService(), startTunnel(t.computer)) }
func (t *serviceTunnel) Stop() error    { return stopTunnel(t.computer) }

func startTunnel(c computer) error {
	_, err := c.SetDiscordDNS(true)
	if err == nil {
		err = c.StartService()
	}
	if err != nil {
		_, ruleErr := c.SetDiscordDNS(false)
		err = errors.Join(err, ruleErr)
	}
	return err
}

func stopTunnel(c computer) error {
	err := c.StopService()
	_, ruleErr := c.SetDiscordDNS(false)
	return errors.Join(err, ruleErr)
}

func (t *serviceTunnel) SaveMasking(masking profile.Masking) error {
	t.state.Masking = string(masking)
	t.state.PausedAt = time.Time{}
	return t.WriteState(t.state)
}
