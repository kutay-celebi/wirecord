package main

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"

	"wirecord/internal/desktop"
	"wirecord/internal/discord"
	"wirecord/internal/elevate"
	"wirecord/internal/probe"
	"wirecord/internal/schedule"
	"wirecord/internal/store"
	"wirecord/internal/tray"
	"wirecord/internal/wiresock"
)

type windowsComputer struct {
	store.Layout
	wiresock.Windows
	program string
	guard   string
}

func thisComputer() (computer, error) {
	layout, err := store.Default()
	if err != nil {
		return nil, err
	}
	program, err := store.ProgramPath()
	if err != nil {
		return nil, err
	}
	guard, err := store.GuardPath()
	if err != nil {
		return nil, err
	}
	return windowsComputer{Layout: layout, program: program, guard: guard}, nil
}

func (windowsComputer) Elevated() bool { return elevate.Active() }

func (windowsComputer) Elevate(args []string, in io.Reader, out, errOut io.Writer) (int, error) {
	return elevate.Run(args, in, out, errOut)
}

func (windowsComputer) Users() (running, signedIn discord.User, err error) {
	if running, err = discord.RunningUser(); err != nil {
		return running, signedIn, err
	}
	signedIn, err = discord.SignedInUser()
	return running, signedIn, err
}

func (windowsComputer) ProfileDir(sid string) (string, error) { return discord.ProfileDir(sid) }
func (windowsComputer) HasMatch(pattern string) bool          { return discord.HasMatch(pattern) }

func (c windowsComputer) ProgramPath() string { return c.program }

func (c windowsComputer) InstallProgram() error {
	return errors.Join(store.InstallProgram(c.program), store.InstallProgram(c.guard))
}

func (c windowsComputer) RemoveProgram() error {
	return errors.Join(store.RemoveProgram(c.guard), store.RemoveProgram(c.program))
}

func (c windowsComputer) IsInstalledProgram() (bool, error) { return store.IsThisProgram(c.program) }
func (c windowsComputer) InstallEntries() error             { return desktop.Install(c.program) }
func (windowsComputer) RemoveEntries() error                { return desktop.Remove() }

func (windowsComputer) CloseTray() (bool, error) { return tray.CloseRunning() }

// OpenTray never gives the tray app administrator rights.
func (c windowsComputer) OpenTray() error {
	if elevate.Active() {
		return schedule.Start(schedule.Tray)
	}
	command := exec.Command(c.program, schedule.Tray)
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.DETACHED_PROCESS}
	if err := command.Start(); err != nil {
		return err
	}
	return command.Process.Release()
}

func (c windowsComputer) HasFiles() bool {
	for _, path := range []string{c.Root, c.program} {
		if _, err := os.Lstat(path); err == nil {
			return true
		}
	}
	return desktop.Installed()
}

func (windowsComputer) Service() (wiresock.ServiceInfo, error) { return wiresock.Inspect() }

func (c windowsComputer) InstallService(client wiresock.Client, automatic bool) error {
	return wiresock.InstallService(client, c.ConfigPath(), automatic)
}

func (windowsComputer) SetAutomaticStart(on bool) error { return wiresock.SetAutomaticStart(on) }

func (windowsComputer) StartService() error  { return wiresock.StartService() }
func (windowsComputer) StopService() error   { return wiresock.StopService() }
func (windowsComputer) RemoveService() error { return wiresock.RemoveService() }

func (c windowsComputer) InstallTasks(userSID string) error {
	return schedule.Install(c.guard, c.program, userSID, c.PrivateDir())
}

func (windowsComputer) RemoveTasks() error          { return schedule.Remove() }
func (windowsComputer) HasGuard() bool              { return schedule.GuardInstalled() }
func (windowsComputer) StartTask(name string) error { return schedule.Start(name) }

func (windowsComputer) Online() bool { return probe.Online(context.Background()) }

func (windowsComputer) FlushDNS() error                { return probe.FlushDNS() }
func (c windowsComputer) Check() (probe.Result, error) { return probe.Run(c.program) }

func (windowsComputer) NetworkDNS(tunnelOn bool) probe.DNS {
	return probe.NetworkDNS(context.Background(), tunnelOn)
}
