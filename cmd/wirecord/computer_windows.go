package main

import (
	"context"
	"io"
	"os"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"

	"wirecord/internal/daemon"
	"wirecord/internal/desktop"
	"wirecord/internal/discord"
	"wirecord/internal/elevate"
	"wirecord/internal/nameserver"
	"wirecord/internal/probe"
	"wirecord/internal/release"
	"wirecord/internal/store"
	"wirecord/internal/tray"
	"wirecord/internal/wiresock"
)

type windowsComputer struct {
	store.Layout
	wiresock.Windows
	program string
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
	return windowsComputer{Layout: layout, program: program}, nil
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

func (c windowsComputer) InstallProgram() error             { return store.InstallProgram(c.program) }
func (c windowsComputer) RemoveProgram() error              { return store.RemoveProgram(c.program) }
func (c windowsComputer) IsInstalledProgram() (bool, error) { return store.IsThisProgram(c.program) }
func (c windowsComputer) InstalledVersion() (string, error) { return store.ProgramVersion(c.program) }
func (c windowsComputer) InstallEntries() error             { return desktop.Install(c.program) }
func (windowsComputer) RemoveEntries() error                { return desktop.Remove() }

func (windowsComputer) CloseTray() (bool, error) { return tray.CloseRunning() }

// OpenTray never gives the tray app administrator rights.
func (c windowsComputer) OpenTray() error {
	if elevate.Active() {
		running, signedIn, err := c.Users()
		if err != nil {
			return err
		}
		if running.SID != signedIn.SID {
			return errOtherDesktop
		}
		return desktop.OpenShortcut()
	}
	command := exec.Command(c.program, tray.Command)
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

func (c windowsComputer) InstallDaemon() error                  { return daemon.Install(c.program) }
func (windowsComputer) StartDaemon() error                      { return daemon.Start() }
func (windowsComputer) StopDaemon() (bool, error)               { return daemon.Stop() }
func (windowsComputer) RemoveDaemon() error                     { return daemon.Remove() }
func (windowsComputer) DaemonRunning() (bool, error)            { return daemon.Running() }
func (windowsComputer) RunDaemon(service daemon.Service) error  { return service.Run() }
func (windowsComputer) DialDaemon() (io.ReadWriteCloser, error) { return daemon.Dial() }

func (windowsComputer) HasNetwork() bool { return probe.HasNetwork() }
func (windowsComputer) Online() bool     { return probe.Online(context.Background()) }

func (windowsComputer) SetDiscordDNS(on bool) (bool, error) { return nameserver.Set(on) }

func (windowsComputer) FlushDNS() error                { return probe.FlushDNS() }
func (c windowsComputer) Check() (probe.Result, error) { return probe.Run(c.program) }

func (windowsComputer) NetworkDNS(tunnelOn bool) probe.DNS {
	return probe.NetworkDNS(context.Background(), tunnelOn)
}

func (windowsComputer) LatestVersion() (string, error) { return release.Latest() }
func (windowsComputer) NotifiedVersion() string        { return desktop.NotifiedVersion() }
func (windowsComputer) SetNotifiedVersion(version string) error {
	return desktop.SetNotifiedVersion(version)
}
func (windowsComputer) ForgetNotifiedVersion() error           { return desktop.ForgetNotifiedVersion() }
func (windowsComputer) ShowNotice(notice desktop.Notice) error { return notice.Show() }
func (windowsComputer) CloseNotice()                           { desktop.CloseNotice() }
func (windowsComputer) OpenPage(url string) error              { return desktop.OpenPage(url) }
