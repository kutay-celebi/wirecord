package main

import (
	"cmp"
	"errors"
	"slices"

	"wirecord/internal/discord"
	"wirecord/internal/i18n"
	"wirecord/internal/profile"
	"wirecord/internal/store"
	"wirecord/internal/warp"
	"wirecord/internal/wiresock"
)

var (
	errTargetDeclined = errors.New("the user was not confirmed")
	errOtherDesktop   = errors.New("another user is signed in to this desktop")
)

// stepError tells at which step setup stopped.
type stepError struct {
	name i18n.Key
	err  error
}

func (e *stepError) Error() string { return string(e.name) + ": " + e.err.Error() }
func (e *stepError) Unwrap() error { return e.err }

// setupSteps are the parts of setupPrivileged.
var setupSteps = []i18n.Key{i18n.StepFiles, i18n.StepWiresock, i18n.StepAccount, i18n.StepService, i18n.StepConnect}

func setup(a *app) error {
	a.print(i18n.DNSNotice)
	return setupTunnel(a)
}

// setupTunnel finds the user before it asks for administrator rights, because the
// administrator can be somebody else.
func setupTunnel(a *app) error {
	running, signedIn, err := a.computer.Users()
	if err != nil {
		return err
	}
	target := discord.SelectTarget(running, signedIn)
	if target.NeedsConfirmation {
		accepted, err := a.confirm(i18n.TargetQuestion, target.Name)
		if err != nil {
			return err
		}
		if !accepted {
			return errTargetDeclined
		}
	}
	folders, err := a.discordFolders(target.SID)
	if err != nil {
		return err
	}
	if len(discord.Installed(folders, a.computer.HasMatch)) == 0 {
		a.note(i18n.DiscordMissing)
	}
	// Windows cannot replace the copy that the tray app runs from.
	wasOpen, err := a.computer.CloseTray()
	if err != nil {
		return err
	}
	if err := a.asAdministrator("setup", target.SID); err != nil {
		if wasOpen {
			err = errors.Join(err, a.computer.OpenTray())
		}
		return err
	}
	err = a.computer.OpenTray()
	if errors.Is(err, errOtherDesktop) {
		a.note(i18n.OpenFromStart)
		return nil
	}
	return err
}

// setupPrivileged can run again at any time. Every step finds out by itself
// what is already done, so nothing is asked or installed twice.
func setupPrivileged(a *app, args []string) (err error) {
	if len(args) != 1 {
		return errNotInstalled
	}
	c := a.computer
	daemonRan := false
	release := func() {}
	defer func() {
		release()
		if err != nil && daemonRan {
			// A failed update must not end the protection of an older setup.
			_ = c.StartDaemon()
		}
	}()
	var (
		state      store.State
		client     wiresock.Client
		connection warp.Connection
	)
	steps := map[i18n.Key]func() error{
		i18n.StepFiles: func() error {
			a.print(i18n.FilesCopying)
			unlock, err := a.lock()
			if err != nil {
				return err
			}
			release = unlock
			// A missing or damaged file means starting over.
			if saved, err := c.ReadState(); err == nil {
				state = saved
			}
			state.TargetSID = args[0]
			if err := c.WriteState(state); err != nil {
				return err
			}
			// Windows cannot replace the program while the daemon runs from it.
			if daemonRan, err = c.StopDaemon(); err != nil {
				return err
			}
			// From here on wirecord can be opened and removed without this file.
			if err := errors.Join(c.InstallProgram(), c.InstallEntries()); err != nil {
				return err
			}
			a.print(i18n.FilesReady)
			return nil
		},
		i18n.StepWiresock: func() (err error) {
			installed := false
			if client, installed, err = wiresock.Ensure(c, a.acceptWiresock, a.printStage); err != nil {
				return err
			}
			if !installed {
				a.print(i18n.WiresockFound, client.Version)
				return nil
			}
			a.print(i18n.WiresockInstalled, client.Version)
			state.InstalledWiresock = true
			return c.WriteState(state)
		},
		i18n.StepAccount: func() (err error) {
			a.print(i18n.AccountChecking)
			result := i18n.AccountKept
			connection, err = warp.Open(c, func() (bool, error) {
				accepted, err := a.acceptTerms()
				if accepted {
					a.print(i18n.AccountOpening)
					result = i18n.AccountOpened
				}
				return accepted, err
			})
			if err == nil {
				a.print(result)
			}
			return err
		},
		i18n.StepService: func() error {
			service, err := c.Service()
			if err != nil {
				return err
			}
			if err := wiresock.Claim(service, c.ConfigPath(), a.acceptServiceReplacement); err != nil {
				return err
			}
			if err := a.releaseApp(c); err != nil {
				return err
			}
			a.print(i18n.ServicesInstalling)
			folders, err := a.discordFolders(state.TargetSID)
			if err != nil {
				return err
			}
			masking := cmp.Or(savedMasking(state), profile.Plain)
			config, err := profile.Render(connection, append(folders, c.ProgramPath()), masking)
			if err != nil {
				return err
			}
			if err := c.WriteConfig(config); err != nil {
				return err
			}
			if err := c.InstallService(client, !state.ManualStart); err != nil {
				return err
			}
			if err := c.InstallDaemon(); err != nil {
				return err
			}
			a.print(i18n.ServicesReady)
			return nil
		},
		i18n.StepConnect: func() error {
			a.print(i18n.ConnectWaiting)
			return a.start(state)
		},
	}
	for i, name := range setupSteps {
		a.view.step(i+1, len(setupSteps), name)
		if err := steps[name](); err != nil {
			return &stepError{name, err}
		}
	}
	return nil
}

func (a *app) printStage(stage wiresock.Stage) {
	a.print(map[wiresock.Stage]i18n.Key{
		wiresock.Searching:   i18n.WiresockSearching,
		wiresock.Downloading: i18n.WiresockDownloading,
		wiresock.Installing:  i18n.WiresockInstalling,
	}[stage])
}

func (a *app) discordFolders(sid string) ([]string, error) {
	dir, err := a.computer.ProfileDir(sid)
	if err != nil {
		return nil, err
	}
	return discord.Folders(dir)
}

// savedMasking is empty when there is none that this version knows.
func savedMasking(state store.State) profile.Masking {
	if masking := profile.Masking(state.Masking); slices.Contains(profile.Steps, masking) {
		return masking
	}
	return ""
}
