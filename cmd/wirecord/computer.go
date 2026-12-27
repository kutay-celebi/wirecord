package main

import (
	"io"
	"time"

	"wirecord/internal/daemon"
	"wirecord/internal/desktop"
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

	// The program is the copy of wirecord that the tunnel covers and that
	// wirecord's own service runs.
	ProgramPath() string
	InstallProgram() error
	RemoveProgram() error
	// IsInstalledProgram compares this program with the copy. The error
	// matches fs.ErrNotExist when there is no copy.
	IsInstalledProgram() (bool, error)
	// InstalledVersion is the version of the copy.
	InstalledVersion() (string, error)
	// The entries are the Start menu shortcut, the line in the list of
	// installed apps and the line in the list of startup apps.
	InstallEntries() error
	RemoveEntries() error
	// CloseTray closes the tray app but not the tunnel. OpenTray returns
	// errOtherDesktop when this process cannot open it for the signed-in user.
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

	// The daemon is wirecord's own service, not the one of WireSock.
	// InstallDaemon also starts it. It must not run while the program is
	// replaced.
	InstallDaemon() error
	StartDaemon() error
	StopDaemon() (wasRunning bool, err error)
	RemoveDaemon() error
	DaemonRunning() (bool, error)
	RunDaemon(daemon.Service) error
	// DialDaemon fails when the daemon does not take commands from this user.
	DialDaemon() (io.ReadWriteCloser, error)

	// SetDiscordDNS makes Windows ask for Discord's names only through the
	// tunnel. It must be off while the tunnel is.
	SetDiscordDNS(on bool) (changed bool, err error)
	FlushDNS() error
	Check() (probe.Result, error)
	NetworkDNS(tunnelOn bool) probe.DNS
	// HasNetwork reports whether this computer is connected to any network
	// that could lead to the internet.
	HasNetwork() bool
	Online() bool

	// LatestVersion is the last published version of wirecord.
	LatestVersion() (string, error)
	// NotifiedVersion is the last version that this user has seen a
	// notification for, or empty.
	NotifiedVersion() string
	SetNotifiedVersion(string) error
	ForgetNotifiedVersion() error
	// ShowNotice shows a notification until the user closes it.
	ShowNotice(desktop.Notice) error
	CloseNotice()
	OpenPage(url string) error
}
