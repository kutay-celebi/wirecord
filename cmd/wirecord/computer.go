package main

import (
	"io"
	"time"

	"wirecord/internal/discord"
	"wirecord/internal/probe"
	"wirecord/internal/store"
	"wirecord/internal/warp"
	"wirecord/internal/wiresock"
)

// computer is everything the commands read or change outside this process.
type computer interface {
	// Elevated reports whether this process has administrator rights, and
	// Elevate runs a privileged command in a process that has them.
	Elevated() bool
	Elevate(args []string, in io.Reader, out, errOut io.Writer) (exitCode int, err error)

	Users() (running, signedIn discord.User, err error)
	ProfileDir(sid string) (string, error)
	HasMatch(pattern string) bool

	// Lock creates wirecord's folders or checks who can change them, and
	// keeps other wirecord processes away.
	Lock(limit time.Duration) (release func(), err error)
	ReadState() (store.State, error)
	WriteState(store.State) error
	ReadConfig() ([]byte, error)
	WriteConfig([]byte) error
	HasConfig() (bool, error)
	ConfigPath() string
	RemoveFiles() error
	warp.Files

	// The program is the copy of wirecord that the tunnel covers. A second
	// copy runs the guard.
	ProgramPath() string
	InstallProgram() error
	RemoveProgram() error
	// IsInstalledProgram compares this program with the copy. The error
	// matches fs.ErrNotExist when there is no copy.
	IsInstalledProgram() (bool, error)
	// The entries are the Start menu shortcut and the line in the list of
	// installed apps.
	InstallEntries() error
	RemoveEntries() error
	// CloseTray closes the tray app but not the tunnel.
	CloseTray() (wasOpen bool, err error)
	OpenTray() error
	// HasFiles reports whether wirecord left anything on this computer.
	HasFiles() bool

	wiresock.Installer
	Uninstall() error
	wiresock.App
	Service() (wiresock.ServiceInfo, error)
	InstallService(client wiresock.Client, automatic bool) error
	SetAutomaticStart(bool) error
	StartService() error
	StopService() error
	RemoveService() error

	// InstallTasks registers the guard and what the user may start without
	// administrator rights.
	InstallTasks(userSID string) error
	RemoveTasks() error
	HasGuard() bool
	// StartTask fails when this user has no such task.
	StartTask(name string) error
	ReadResult(task string) store.Result
	WriteResult(task string, result store.Result) error

	FlushDNS() error
	Check() (probe.Result, error)
	NetworkDNS(tunnelOn bool) probe.DNS
	Online() bool
}
