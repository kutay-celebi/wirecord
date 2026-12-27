package main

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"wirecord/internal/daemon"
	"wirecord/internal/desktop"
	"wirecord/internal/discord"
	"wirecord/internal/elevate"
	"wirecord/internal/i18n"
	"wirecord/internal/probe"
	"wirecord/internal/profile"
	"wirecord/internal/store"
	"wirecord/internal/warp/warptest"
	"wirecord/internal/wiresock"
)

const (
	fakeConfig  = `C:\ProgramData\wirecord\private\wirecord.conf`
	fakeProgram = `C:\Program Files\wirecord\wirecord.exe`
	otherConfig = `C:\other\tunnel.conf`
	userSID     = "S-1-5-21-1-2-3-1001"
)

// fakeComputer behaves like Windows with WireSock. Every change is logged.
type fakeComputer struct {
	warptest.Files
	admin    bool
	declined bool // The user says no in the Windows window.
	crash    bool // The process with administrator rights ends at once.
	running  discord.User

	hasDiscord   bool
	client       bool
	desktop      wiresock.AppState
	keepsUnknown bool // The state cannot be read, also after disconnecting.
	service      wiresock.ServiceInfo
	automatic    bool
	prepared     bool
	state        *store.State
	config       []byte
	program      bool
	different    bool   // The program is not the running one.
	version      string // Of the program.
	entries      bool
	trayOpen     bool
	daemon       bool
	daemonRuns   bool
	daemonUser   string // The user who may send it commands.
	locked       bool   // By another wirecord process.

	works   profile.Masking // The masking that reaches WARP.
	discord probe.Discord
	dns     probe.DNS
	twice   bool // Another network adapter answers with a wrong address.
	rule    bool // Windows asks for Discord's names only through the tunnel.
	offline bool // The network does not lead to the internet.
	noNet   bool // There is no network at all.

	pausedAtStop bool // Whether the state said so at the last stop.

	otherDesktop bool // Another user is signed in.

	asked int  // Commands that the daemon took.
	hung  bool // The daemon takes commands but does nothing.

	latest   string        // The last published version.
	searches int           // How often somebody asked for it.
	answer   chan struct{} // If set, the answer comes when it is closed.
	notified string
	notices  []string       // The titles of all that were shown.
	notice   desktop.Notice // On the screen now.
	pages    []string       // Opened in the browser.

	fail    map[string]error // By name of the change.
	changes []string
}

func newComputer() *fakeComputer {
	return &fakeComputer{
		running:    discord.User{SID: userSID, Name: `PC\user`},
		hasDiscord: true,
		desktop:    wiresock.AppAbsent,
		works:      profile.Plain,
		discord:    probe.DiscordOK,
		dns:        probe.DNSCorrect,
		fail:       map[string]error{},
	}
}

func ownService(running bool) wiresock.ServiceInfo {
	return wiresock.ServiceInfo{Exists: true, Running: running, Command: `x service -config "` + fakeConfig + `"`}
}

// installed is a computer after a successful setup.
func installed(t *testing.T, running bool) *fakeComputer {
	t.Helper()
	c := newComputer()
	c.client, c.prepared, c.program, c.entries = true, true, true, true
	c.daemon, c.daemonRuns = true, true
	c.state = &store.State{TargetSID: userSID, Masking: string(profile.Plain), InstalledWiresock: true}
	c.Data = []byte(warptest.Account)
	c.config = []byte("[Interface]\r\nMTU = 1280\r\n\r\n[Peer]\r\n")
	c.service, c.rule = ownService(running), running
	return c
}

func (c *fakeComputer) change(name string) error {
	c.changes = append(c.changes, name)
	return c.fail[name]
}

func (c *fakeComputer) Elevated() bool { return c.admin }

// Elevate runs the real other side in this process.
func (c *fakeComputer) Elevate(args []string, in io.Reader, out, errOut io.Writer) (int, error) {
	if c.declined {
		return 0, elevate.ErrDeclined
	}
	c.admin = true
	defer func() { c.admin = false }()
	// The administrator's own language must not matter.
	other := newApp("xx", in, out, errOut, c)
	if c.crash {
		return 9, nil
	}
	return other.runPrivileged(args), nil
}

func (c *fakeComputer) Users() (running, signedIn discord.User, err error) {
	return c.running, discord.User{SID: userSID, Name: `PC\user`}, nil
}
func (c *fakeComputer) ProfileDir(string) (string, error) { return `C:\Users\user`, c.fail["profile"] }
func (c *fakeComputer) HasMatch(pattern string) bool {
	return c.hasDiscord && strings.HasSuffix(pattern, `\Discord\app-*`)
}

func (c *fakeComputer) Lock(time.Duration) (func(), error) {
	if c.locked {
		return nil, store.ErrLocked
	}
	if err := c.fail["prepare"]; err != nil {
		return nil, err
	}
	c.prepared, c.locked = true, true
	return func() { c.locked = false }, nil
}
func (c *fakeComputer) ReadState() (store.State, error) {
	if c.state == nil {
		return store.State{}, fs.ErrNotExist
	}
	return *c.state, nil
}
func (c *fakeComputer) WriteState(s store.State) error { c.state = &s; return nil }
func (c *fakeComputer) ReadConfig() ([]byte, error) {
	if c.config == nil {
		return nil, fs.ErrNotExist
	}
	return c.config, nil
}
func (c *fakeComputer) WriteConfig(data []byte) error { c.config = data; return nil }
func (c *fakeComputer) HasConfig() (bool, error)      { return c.config != nil, nil }
func (c *fakeComputer) ConfigPath() string            { return fakeConfig }
func (c *fakeComputer) RemoveFiles() error {
	if c.locked {
		return errors.New("the lock file is in use")
	}
	c.prepared, c.state, c.config, c.Data = false, nil, nil, nil
	return c.change("remove files")
}

func (c *fakeComputer) ProgramPath() string { return fakeProgram }
func (c *fakeComputer) InstallProgram() error {
	if c.daemonRuns {
		return errors.New("the program is in use")
	}
	c.program, c.different = true, false
	return c.change("install program")
}
func (c *fakeComputer) RemoveProgram() error {
	if c.daemonRuns {
		return errors.New("the program is in use")
	}
	err := c.change("remove program")
	c.program = err != nil
	return err
}
func (c *fakeComputer) IsInstalledProgram() (bool, error) {
	if !c.program {
		return false, fs.ErrNotExist
	}
	return !c.different, nil
}
func (c *fakeComputer) InstalledVersion() (string, error) {
	if c.version == "" {
		return "", errors.New("no properties")
	}
	return c.version, nil
}
func (c *fakeComputer) InstallEntries() error {
	c.entries = true
	return c.change("install entries")
}
func (c *fakeComputer) RemoveEntries() error {
	c.entries = false
	return c.change("remove entries")
}
func (c *fakeComputer) HasFiles() bool { return c.prepared || c.program || c.entries }

func (c *fakeComputer) CloseTray() (bool, error) {
	wasOpen := c.trayOpen
	c.trayOpen = false
	return wasOpen, c.fail["close tray"]
}
func (c *fakeComputer) OpenTray() error {
	if !c.program {
		return fs.ErrNotExist
	}
	if c.otherDesktop {
		return errOtherDesktop
	}
	c.trayOpen = true
	return nil
}

func (c *fakeComputer) Find() (wiresock.Client, bool, error) {
	return wiresock.Client{Path: "client", Version: "3.10.1.0"}, c.client, c.fail["find"]
}
func (c *fakeComputer) Install(report func(wiresock.Stage)) error {
	for _, stage := range []wiresock.Stage{wiresock.Searching, wiresock.Downloading, wiresock.Installing} {
		report(stage)
	}
	err := c.change("install WireSock")
	c.client = err == nil
	return err
}
func (c *fakeComputer) Uninstall() error {
	err := c.change("uninstall WireSock")
	c.client = err != nil
	return err
}

func (c *fakeComputer) State() wiresock.AppState { return c.desktop }
func (c *fakeComputer) Disconnect() error {
	if !c.keepsUnknown {
		c.desktop = wiresock.AppDisconnected
	}
	return c.change("disconnect app")
}

func (c *fakeComputer) Service() (wiresock.ServiceInfo, error) { return c.service, c.fail["service"] }
func (c *fakeComputer) InstallService(_ wiresock.Client, automatic bool) error {
	c.service, c.automatic = ownService(false), automatic
	return c.change("install service")
}
func (c *fakeComputer) StartService() error {
	err := c.change("start")
	c.service.Running = err == nil
	return err
}
func (c *fakeComputer) StopService() error {
	c.pausedAtStop = c.state != nil && !c.state.PausedAt.IsZero()
	c.service.Running = false
	return c.change("stop")
}
func (c *fakeComputer) RemoveService() error {
	c.service = wiresock.ServiceInfo{}
	return c.change("remove service")
}

func (c *fakeComputer) SetAutomaticStart(on bool) error {
	err := c.change("set start")
	if err == nil {
		c.automatic = on
	}
	return err
}

func (c *fakeComputer) InstallDaemon() error {
	if err := c.change("install daemon"); err != nil {
		return err
	}
	c.daemon, c.daemonUser = true, c.state.TargetSID
	return c.StartDaemon()
}
func (c *fakeComputer) StartDaemon() error {
	c.daemonRuns = c.daemon && c.program
	return nil
}
func (c *fakeComputer) StopDaemon() (bool, error) {
	wasRunning := c.daemonRuns
	c.daemonRuns = false
	return wasRunning, c.fail["stop daemon"]
}
func (c *fakeComputer) RemoveDaemon() error {
	if err := c.change("remove daemon"); err != nil {
		return err
	}
	c.daemon, c.daemonRuns, c.daemonUser = false, false, ""
	return nil
}
func (c *fakeComputer) DaemonRunning() (bool, error)   { return c.daemonRuns, c.fail["daemon"] }
func (c *fakeComputer) RunDaemon(daemon.Service) error { return errors.New("not used") }

// DialDaemon runs the real other side in this process, with SYSTEM's rights.
func (c *fakeComputer) DialDaemon() (io.ReadWriteCloser, error) {
	if !c.daemonRuns || c.daemonUser != c.running.SID {
		return nil, errors.New("access denied")
	}
	c.asked++
	client, server := net.Pipe()
	if c.hung {
		go func() { _, _ = io.Copy(io.Discard, server) }()
		return client, nil
	}
	go newApp("xx", input(""), io.Discard, io.Discard, asSystem{c}).answer(server)
	return client, nil
}

type asSystem struct{ *fakeComputer }

func (asSystem) Elevated() bool { return true }

// Online runs in the daemon, which the tunnel covers.
func (c *fakeComputer) Online() bool {
	return !c.offline && !c.noNet && (!c.service.Running || c.warpWorks())
}
func (c *fakeComputer) HasNetwork() bool { return !c.noNet }

func (c *fakeComputer) SetDiscordDNS(on bool) (bool, error) {
	if err := c.fail["set DNS rule"]; err != nil {
		return false, err
	}
	changed := c.rule != on
	c.rule = on
	return changed, nil
}
func (c *fakeComputer) FlushDNS() error { return c.change("flush") }
func (c *fakeComputer) Check() (probe.Result, error) {
	if c.warpWorks() {
		if c.twice && !c.rule {
			return probe.Result{Warp: probe.WarpOn, Discord: probe.DiscordDNS}, c.fail["check"]
		}
		return probe.Result{Warp: probe.WarpOn, Discord: c.discord}, c.fail["check"]
	}
	return probe.Result{Warp: probe.WarpFailed, Discord: probe.DiscordSkipped}, c.fail["check"]
}
func (c *fakeComputer) warpWorks() bool {
	want, _ := profile.WithMasking(c.config, c.works)
	return c.service.Running && want != nil && bytes.Equal(want, c.config)
}
func (c *fakeComputer) NetworkDNS(tunnelOn bool) probe.DNS {
	if tunnelOn {
		return probe.DNSSkipped
	}
	return c.dns
}

func (c *fakeComputer) LatestVersion() (string, error) {
	c.searches++
	if c.answer != nil {
		<-c.answer
	}
	if c.latest == "" {
		return "", errors.New("no answer from GitHub")
	}
	return c.latest, nil
}
func (c *fakeComputer) NotifiedVersion() string { return c.notified }
func (c *fakeComputer) SetNotifiedVersion(version string) error {
	if err := c.fail["save notified"]; err != nil {
		return err
	}
	c.notified = version
	return nil
}
func (c *fakeComputer) ForgetNotifiedVersion() error {
	if c.admin {
		return errors.New("this is the registry of the administrator")
	}
	c.notified = ""
	return nil
}
func (c *fakeComputer) ShowNotice(notice desktop.Notice) error {
	if err := c.fail["show notice"]; err != nil {
		return err
	}
	c.notices, c.notice = append(c.notices, notice.Title), notice
	return nil
}
func (c *fakeComputer) CloseNotice() { c.notice = desktop.Notice{} }
func (c *fakeComputer) OpenPage(url string) error {
	c.pages = append(c.pages, url)
	return c.fail["open page"]
}

func (c *fakeComputer) changed(name string) bool { return slices.Contains(c.changes, name) }

// runOn runs one command as a user would. answers are the typed lines.
func runOn(c *fakeComputer, lang i18n.Lang, answers string, args ...string) (code int, output string) {
	var out bytes.Buffer
	a := newApp(lang, input(answers), &out, &out, c)
	return a.run(args), out.String()
}
