package main

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"time"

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
	running  discord.User

	hasDiscord bool
	client     bool
	desktop    wiresock.AppState
	service    wiresock.ServiceInfo
	prepared   bool
	state      *store.State
	config     []byte
	program    bool
	guard      bool
	locked     bool // By another wirecord process.

	works   profile.Masking // The masking that reaches WARP.
	discord probe.Discord
	dns     probe.DNS
	offline bool

	pausedAtStop bool // Whether the state said so at the last stop.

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
	c.client, c.prepared, c.program, c.guard = true, true, true, true
	c.state = &store.State{TargetSID: userSID, Masking: string(profile.Plain), InstalledWiresock: true}
	c.Data = []byte(warptest.Account)
	c.config = []byte("[Interface]\r\nMTU = 1280\r\n\r\n[Peer]\r\n")
	c.service = ownService(running)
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
	other := app{lang: "xx", in: input(readAll(in)), out: out, errOut: errOut, computer: c}
	return other.runPrivileged(args), nil
}

func readAll(r io.Reader) string {
	data, _ := io.ReadAll(r)
	return string(data)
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
	c.program = true
	return c.change("install program")
}
func (c *fakeComputer) RemoveProgram() error {
	c.program = false
	return c.change("remove program")
}
func (c *fakeComputer) HasFiles() bool { return c.prepared || c.program }

func (c *fakeComputer) Find() (wiresock.Client, bool, error) {
	return wiresock.Client{Path: "client", Version: "3.10.1.0"}, c.client, c.fail["find"]
}
func (c *fakeComputer) Install() error {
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
	c.desktop = wiresock.AppDisconnected
	return c.change("disconnect app")
}

func (c *fakeComputer) Service() (wiresock.ServiceInfo, error) { return c.service, c.fail["service"] }
func (c *fakeComputer) InstallService(wiresock.Client) error {
	c.service = ownService(false)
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

func (c *fakeComputer) InstallGuard() error {
	c.guard = true
	return c.change("install guard")
}
func (c *fakeComputer) RemoveGuard() error {
	c.guard = false
	return c.change("remove guard")
}
func (c *fakeComputer) HasGuard() bool { return c.guard }
func (c *fakeComputer) Online() bool   { return !c.offline }

func (c *fakeComputer) FlushDNS() error { return c.change("flush") }
func (c *fakeComputer) Check() (probe.Result, error) {
	want, _ := profile.WithMasking(c.config, c.works)
	if c.service.Running && want != nil && bytes.Equal(want, c.config) {
		return probe.Result{Warp: probe.WarpOn, Discord: c.discord}, c.fail["check"]
	}
	return probe.Result{Warp: probe.WarpFailed, Discord: probe.DiscordSkipped}, c.fail["check"]
}
func (c *fakeComputer) NetworkDNS(tunnelOn bool) probe.DNS {
	if tunnelOn {
		return probe.DNSSkipped
	}
	return c.dns
}

func (c *fakeComputer) changed(name string) bool { return slices.Contains(c.changes, name) }

// runOn runs one command as a user would. answers are the typed lines.
func runOn(c *fakeComputer, lang i18n.Lang, answers string, args ...string) (code int, output string) {
	var out bytes.Buffer
	a := app{lang: lang, in: input(answers), out: &out, errOut: &out, commands: defaultCommands(), computer: c}
	return a.run(args), out.String()
}
