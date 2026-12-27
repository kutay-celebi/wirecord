package main

import (
	"errors"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"wirecord/internal/discord"
	"wirecord/internal/i18n"
	"wirecord/internal/probe"
	"wirecord/internal/profile"
	"wirecord/internal/release"
	"wirecord/internal/warp/warptest"
	"wirecord/internal/wiresock"
)

func text(key i18n.Key, args ...any) string { return i18n.English.Text(key, args...) }

func expect(t *testing.T, output string, wanted ...string) {
	t.Helper()
	for _, want := range wanted {
		if !strings.Contains(output, want) {
			t.Errorf("the output does not contain %q:\n%s", want, output)
		}
	}
}

func TestSetupOnAFreshComputer(t *testing.T) {
	for _, lang := range []i18n.Lang{i18n.English, i18n.Turkish} {
		t.Run(string(lang), func(t *testing.T) {
			server, c := warptest.Start(t), newComputer()
			code, output := runOn(c, lang, "y\ny\n", "setup")
			if code != exitOK {
				t.Fatalf("%s: code %d:\n%s", lang, code, output)
			}
			// The administrator's process must use the language of the user.
			expect(t, output, lang.Text(i18n.DNSNotice), lang.Text(i18n.AdminNotice), lang.Text(i18n.StepAccount), lang.Text(i18n.Connected))
			notice, start := strings.Index(output, lang.Text(i18n.DNSNotice)), strings.Index(output, lang.Text(i18n.StepConnect))
			if notice < 0 || start < notice {
				t.Errorf("%s: the DNS notice comes after the start", lang)
			}
			if server.Registrations != 1 || !c.service.Running || !c.service.Uses(fakeConfig) || !c.program || !c.daemonRuns || c.locked {
				t.Errorf("%s: %d registrations, service %+v, program %t", lang, server.Registrations, c.service, c.program)
			}
			if c.state.TargetSID != userSID || !c.state.InstalledWiresock || c.state.Masking != string(profile.Plain) {
				t.Errorf("%s: state %+v", lang, *c.state)
			}
			if want := `AllowedApps = C:\Users\user\AppData\Local\Discord, C:\Users\user\AppData\Local\DiscordPTB, ` +
				`C:\Users\user\AppData\Local\DiscordCanary, ` + fakeProgram; !strings.Contains(string(c.config), want) {
				t.Errorf("%s: config:\n%s", lang, c.config)
			}
			if regexp.MustCompile(`[A-Za-z0-9+/]{43}=`).MatchString(output) || strings.Contains(output, warptest.Token) {
				t.Errorf("%s: the output contains a secret:\n%s", lang, output)
			}
		})
	}
}

// Setup is stopped at every step and then repeated. The second run must finish
// without asking again for what was already done.
func TestSetupContinuesAfterAFailure(t *testing.T) {
	broken := errors.New("broken")
	breakAt := func(change string) func(*fakeComputer, *warptest.Server) {
		return func(c *fakeComputer, _ *warptest.Server) { c.fail[change] = broken }
	}
	tests := map[string]struct {
		breakIt  func(*fakeComputer, *warptest.Server)
		answers  string
		step     i18n.Key
		again    string // Answers that the second run may still need.
		installs int
	}{
		"folder":           {breakAt("prepare"), "", i18n.StepFiles, "y\ny\n", 1},
		"program":          {breakAt("install program"), "", i18n.StepFiles, "y\ny\n", 1},
		"license declined": {func(*fakeComputer, *warptest.Server) {}, "n\n", i18n.StepWiresock, "y\ny\n", 1},
		"winget missing": {func(c *fakeComputer, _ *warptest.Server) { c.fail["install WireSock"] = wiresock.ErrWingetMissing },
			"y\n", i18n.StepWiresock, "y\ny\n", 2},
		"terms declined": {func(*fakeComputer, *warptest.Server) {}, "y\nn\n", i18n.StepAccount, "y\n", 1},
		"registration": {func(_ *fakeComputer, s *warptest.Server) { s.RegisterStatus = http.StatusTooManyRequests },
			"y\ny\n", i18n.StepAccount, "y\n", 1},
		"offline":         {func(_ *fakeComputer, s *warptest.Server) { s.Offline = true }, "y\ny\n", i18n.StepAccount, "y\n", 1},
		"install service": {breakAt("install service"), "y\ny\n", i18n.StepService, "", 1},
		"install daemon":  {breakAt("install daemon"), "y\ny\n", i18n.StepService, "", 1},
		"start":           {breakAt("start"), "y\ny\n", i18n.StepConnect, "", 1},
		"flush":           {breakAt("flush"), "y\ny\n", i18n.StepConnect, "", 1},
		"check":           {breakAt("check"), "y\ny\n", i18n.StepConnect, "", 1},
		"Discord":         {func(c *fakeComputer, _ *warptest.Server) { c.discord = probe.DiscordFailed }, "y\ny\n", i18n.StepConnect, "", 1},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			server, c := warptest.Start(t), newComputer()
			test.breakIt(c, server)
			code, output := runOn(c, i18n.English, test.answers, "setup")
			if code != exitFailure {
				t.Fatalf("code %d:\n%s", code, output)
			}
			expect(t, output, `Setup stopped at "`+text(test.step)+`"`)
			if strings.Contains(output, text(i18n.Connected)) {
				t.Error("a failed setup was reported as a success")
			}

			c.fail, c.discord = map[string]error{}, probe.DiscordOK
			server.RegisterStatus, server.Offline = 0, false
			if code, output := runOn(c, i18n.English, test.again, "setup"); code != exitOK {
				t.Fatalf("second run: code %d:\n%s", code, output)
			}
			installs := 0
			for _, change := range c.changes {
				if change == "install WireSock" {
					installs++
				}
			}
			if installs != test.installs || !c.state.InstalledWiresock {
				t.Errorf("%d installations of WireSock, state %+v", installs, *c.state)
			}
		})
	}
}

func TestSetupAgainKeepsTheAccount(t *testing.T) {
	server, c := warptest.Start(t), installed(t, true)
	if code, output := runOn(c, i18n.English, "", "setup"); code != exitOK {
		t.Fatalf("code %d:\n%s", code, output)
	}
	if server.Registrations != 0 || c.changed("install WireSock") || !c.service.Running {
		t.Errorf("%d registrations, changes %v", server.Registrations, c.changes)
	}
}

func TestDeclinedAdministratorRightsChangeNothing(t *testing.T) {
	tests := map[string]string{"setup": "", "up": "", "down": "", "remove": "y\n"}
	for name, answers := range tests {
		c := installed(t, true)
		c.declined = true
		code, output := runOn(c, i18n.English, answers, name)
		if code != exitFailure || len(c.changes) != 0 {
			t.Errorf("%s: code %d, changes %v", name, code, c.changes)
		}
		expect(t, output, text(i18n.AdminDeclined))
	}
}

func TestAdministratorTerminalAsksForNothing(t *testing.T) {
	c := installed(t, true)
	c.admin, c.declined = true, true
	if code, output := runOn(c, i18n.English, "", "down"); code != exitOK || strings.Contains(output, text(i18n.AdminNotice)) {
		t.Errorf("code %d:\n%s", code, output)
	}
}

func TestSetupConfirmsAnotherUser(t *testing.T) {
	warptest.Start(t)
	for answer, want := range map[string]int{"y\n": exitOK, "n\n": exitFailure} {
		c := installed(t, false)
		c.running = discord.User{SID: "S-1-5-21-1-2-3-500", Name: `PC\admin`}
		code, output := runOn(c, i18n.English, answer, "setup")
		if code != want || (want == exitFailure && len(c.changes) != 0) {
			t.Errorf("%q: code %d, changes %v", answer, code, c.changes)
		}
		expect(t, output, `PC\user`)
		if c.state.TargetSID != userSID {
			t.Errorf("target = %s", c.state.TargetSID)
		}
	}
}

func TestSetupWithoutDiscordContinues(t *testing.T) {
	warptest.Start(t)
	c := installed(t, false)
	c.hasDiscord = false
	code, output := runOn(c, i18n.English, "", "setup")
	if code != exitOK {
		t.Errorf("code %d", code)
	}
	expect(t, output, text(i18n.DiscordMissing))
}

func TestSetupStopsBeforeTouchingOthers(t *testing.T) {
	warptest.Start(t)
	app := func(c *fakeComputer) { c.desktop = wiresock.AppConnected }
	other := func(c *fakeComputer) {
		c.service = wiresock.ServiceInfo{Exists: true, Running: true, Command: `x service -config "` + otherConfig + `"`}
	}
	tests := map[string]struct {
		prepare func(*fakeComputer)
		answer  string
		code    int
		text    string
	}{
		"app declined":     {app, "n\n", exitFailure, text(i18n.AppKept)},
		"app accepted":     {app, "y\n", exitOK, text(i18n.AppAutoConnect)},
		"service declined": {other, "n\n", exitFailure, otherConfig},
		"service accepted": {other, "y\n", exitOK, otherConfig},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			c := installed(t, false)
			test.prepare(c)
			before, desktop := c.service, c.desktop
			code, output := runOn(c, i18n.English, test.answer, "setup")
			if code != test.code {
				t.Errorf("code %d:\n%s", code, output)
			}
			expect(t, output, test.text)
			if code == exitFailure && (c.service != before || c.desktop != desktop) {
				t.Errorf("service %+v, app %d were changed", c.service, c.desktop)
			}
		})
	}
}

func TestUp(t *testing.T) {
	tests := map[string]struct {
		computer func(*testing.T) *fakeComputer
		code     int
		text     i18n.Key
		started  bool
		running  bool
		took     time.Duration
	}{
		"already on": {func(t *testing.T) *fakeComputer { return installed(t, true) },
			exitOK, i18n.AlreadyConnected, false, true, 0},
		"off": {func(t *testing.T) *fakeComputer { return installed(t, false) }, exitOK, i18n.Connected, true, true, 0},
		"paused": {func(t *testing.T) *fakeComputer {
			c := installed(t, false)
			pause(c)
			return c
		}, exitOK, i18n.Connected, true, true, 0},
		"on after a pause": {func(t *testing.T) *fakeComputer {
			c := installed(t, true)
			pause(c)
			return c
		}, exitOK, i18n.AlreadyConnected, false, true, 0},
		"not set": {func(*testing.T) *fakeComputer { return newComputer() }, exitFailure, i18n.NotInstalled, false, false, 0},
		"other service": {func(t *testing.T) *fakeComputer {
			c := newComputer()
			c.service = wiresock.ServiceInfo{Exists: true, Command: "x"}
			return c
		}, exitFailure, i18n.NotInstalled, false, false, 0},
		"no configuration": {func(t *testing.T) *fakeComputer {
			c := installed(t, false)
			c.config = nil
			return c
		}, exitFailure, i18n.NotInstalled, false, false, 0},
		"running without connection": {func(t *testing.T) *fakeComputer {
			c := installed(t, true)
			c.works = profile.Junk
			return c
		}, exitOK, i18n.Connected, true, true, 2 * connectLimit},
		"no connection": {func(t *testing.T) *fakeComputer {
			c := installed(t, false)
			c.works = "none"
			return c
		}, exitFailure, "", true, false, 3 * connectLimit},
		"Discord is down": {func(t *testing.T) *fakeComputer {
			c := installed(t, true)
			c.discord = probe.DiscordFailed
			return c
		}, exitFailure, i18n.DiscordUnreachable, false, true, 0},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				c, begin := test.computer(t), time.Now()
				code, output := runOn(c, i18n.English, "", "up")
				if code != test.code || c.changed("start") != test.started || c.service.Running != test.running {
					t.Errorf("code %d, changes %v, service %+v:\n%s", code, c.changes, c.service, output)
				}
				if took := time.Since(begin); took != test.took {
					t.Errorf("took %s, want %s", took, test.took)
				}
				if test.text != "" {
					expect(t, output, text(test.text))
				} else {
					expect(t, output, "wirecord doctor")
				}
				if test.code == exitOK && !c.state.PausedAt.IsZero() {
					t.Error("the tunnel works but is still paused")
				}
				if (name == "no connection") != (c.state != nil && !c.state.PausedAt.IsZero()) {
					t.Errorf("state %+v", c.state)
				}
				if test.text == i18n.AlreadyConnected && (c.changed("stop") || !c.changed("flush")) {
					t.Errorf("a working tunnel was changed: %v", c.changes)
				}
			})
		})
	}
}

func TestUpAsksBeforeDisconnectingTheApp(t *testing.T) {
	c := installed(t, false)
	c.desktop = wiresock.AppConnected
	if code, output := runOn(c, i18n.English, "n\n", "up"); code != exitFailure || len(c.changes) != 0 {
		t.Errorf("code %d, changes %v:\n%s", code, c.changes, output)
	}
}

func TestDown(t *testing.T) {
	for name, running := range map[string]bool{"on": true, "off": false} {
		c := installed(t, running)
		code, output := runOn(c, i18n.English, "", "down")
		if code != exitOK || c.service.Running || c.changed("stop") != running {
			t.Errorf("%s: code %d, changes %v", name, code, c.changes)
		}
		expect(t, output, text(i18n.TunnelStopped))
	}
	c := installed(t, false)
	pause(c)
	if code, _ := runOn(c, i18n.English, "", "down"); code != exitOK || !c.state.PausedAt.IsZero() {
		t.Errorf("paused: code %d, state %+v", code, *c.state)
	}
	code, output := runOn(newComputer(), i18n.English, "", "down")
	if code != exitFailure {
		t.Errorf("not set up: code %d", code)
	}
	expect(t, output, text(i18n.NotInstalled))
}

func TestStatus(t *testing.T) {
	noConnection := installed(t, true)
	noConnection.works = "none"
	stopped := installed(t, false)
	pause(stopped)
	tests := map[string]struct {
		computer *fakeComputer
		code     int
		text     i18n.Key
	}{
		"connected":     {installed(t, true), exitOK, i18n.StatusConnected},
		"no connection": {noConnection, exitFailure, i18n.StatusNoConnection},
		"off":           {installed(t, false), exitFailure, i18n.StatusOff},
		"paused":        {stopped, exitFailure, i18n.StatusPaused},
		"not set up":    {newComputer(), exitFailure, i18n.StatusNotInstalled},
	}
	for name, test := range tests {
		for _, lang := range []i18n.Lang{i18n.English, i18n.Turkish} {
			test.computer.declined = true
			code, output := runOn(test.computer, lang, "", "status")
			if code != test.code || output != lang.Text(test.text)+"\n" {
				t.Errorf("%s, %s: code %d, output %q", name, lang, code, output)
			}
			if len(test.computer.changes) != 0 {
				t.Errorf("%s: changes %v", name, test.computer.changes)
			}
		}
	}
}

func TestDoctor(t *testing.T) {
	broken := errors.New("broken")
	const ok, problem, info, skipped = "OK", "PROBLEM", "INFO", "SKIPPED"
	healthy := map[i18n.Key]string{
		i18n.CheckWiresock: ok, i18n.CheckService: ok, i18n.CheckDaemon: ok, i18n.CheckConfig: ok, i18n.CheckFolders: ok,
		i18n.CheckNetworkDNS: skipped, i18n.CheckWarp: ok, i18n.CheckDiscord: ok,
		i18n.CheckUpdate: skipped,
	}
	off := map[i18n.Key]string{
		i18n.CheckService: problem, i18n.CheckNetworkDNS: ok, i18n.CheckWarp: skipped, i18n.CheckDiscord: skipped,
	}
	with := func(base map[i18n.Key]string, check i18n.Key, outcome string) map[i18n.Key]string {
		changed := map[i18n.Key]string{check: outcome}
		for key, value := range base {
			if key != check {
				changed[key] = value
			}
		}
		return changed
	}
	tests := map[string]struct {
		running bool
		change  func(*fakeComputer)
		differs map[i18n.Key]string // From healthy.
		code    int
		text    string
	}{
		"healthy": {true, func(*fakeComputer) {}, nil, exitOK, "version 3.10.1.0"},
		"no WireSock": {true, func(c *fakeComputer) { c.client = false },
			map[i18n.Key]string{i18n.CheckWiresock: problem}, exitFailure, text(i18n.DoctorNoWiresock)},
		"WireSock unreadable": {true, func(c *fakeComputer) { c.fail["find"] = broken },
			map[i18n.Key]string{i18n.CheckWiresock: problem}, exitFailure, "broken"},
		"off": {false, func(*fakeComputer) {}, off, exitFailure, text(i18n.DoctorStopped)},
		"off, app installed": {false, func(c *fakeComputer) { c.desktop = wiresock.AppDisconnected },
			off, exitFailure, text(i18n.DoctorAppConflict)},
		"off, app connected": {false, func(c *fakeComputer) { c.desktop = wiresock.AppConnected },
			with(off, i18n.CheckNetworkDNS, skipped), exitFailure, text(i18n.DoctorAppConflict)},
		"paused": {false, pause, off, exitFailure, text(i18n.DoctorPaused)},
		"paused, app installed": {false, func(c *fakeComputer) { pause(c); c.desktop = wiresock.AppDisconnected },
			off, exitFailure, text(i18n.DoctorPaused)},
		"paused, app connected": {false, func(c *fakeComputer) { pause(c); c.desktop = wiresock.AppConnected },
			with(off, i18n.CheckNetworkDNS, skipped), exitFailure, text(i18n.DoctorAppConflict)},
		"no daemon": {true, func(c *fakeComputer) { c.daemonRuns = false },
			map[i18n.Key]string{i18n.CheckDaemon: problem}, exitFailure, text(i18n.DoctorNoDaemon)},
		"daemon unreadable": {true, func(c *fakeComputer) { c.fail["daemon"] = broken },
			map[i18n.Key]string{i18n.CheckDaemon: problem}, exitFailure, "broken"},
		"off, network blocks": {false, func(c *fakeComputer) { c.dns = probe.DNSWrong },
			with(off, i18n.CheckNetworkDNS, info), exitFailure, text(i18n.DoctorDNSWrong)},
		"off, no internet": {false, func(c *fakeComputer) { c.dns = probe.DNSUnknown },
			with(off, i18n.CheckNetworkDNS, info), exitFailure, text(i18n.DoctorDNSUnknown)},
		"no service": {false, func(c *fakeComputer) { c.service = wiresock.ServiceInfo{} },
			with(off, i18n.CheckDaemon, skipped), exitFailure, text(i18n.DoctorNoService)},
		"other service": {false, func(c *fakeComputer) {
			c.service = wiresock.ServiceInfo{Exists: true, Running: true, Command: `x -config ` + otherConfig}
		}, with(with(off, i18n.CheckNetworkDNS, skipped), i18n.CheckDaemon, skipped), exitFailure, otherConfig},
		"service unreadable": {false, func(c *fakeComputer) { c.fail["service"], c.service = broken, wiresock.ServiceInfo{} },
			with(off, i18n.CheckDaemon, skipped), exitFailure, "broken"},
		"no configuration": {true, func(c *fakeComputer) { c.config, c.works = nil, "none" },
			map[i18n.Key]string{i18n.CheckConfig: problem, i18n.CheckWarp: problem, i18n.CheckDiscord: skipped},
			exitFailure, text(i18n.DoctorNoConfig)},
		"no Discord": {true, func(c *fakeComputer) { c.hasDiscord = false },
			map[i18n.Key]string{i18n.CheckFolders: info}, exitOK, text(i18n.DoctorNoDiscord)},
		"no profile": {true, func(c *fakeComputer) { c.fail["profile"] = broken },
			map[i18n.Key]string{i18n.CheckFolders: problem}, exitFailure, "broken"},
		"no state": {true, func(c *fakeComputer) { c.state = nil },
			map[i18n.Key]string{i18n.CheckFolders: skipped}, exitOK, text(i18n.DoctorNoSetup)},
		"no WARP": {true, func(c *fakeComputer) { c.works = "none" },
			map[i18n.Key]string{i18n.CheckWarp: problem, i18n.CheckDiscord: skipped}, exitFailure, text(i18n.DoctorNoWarp)},
		"no check": {true, func(c *fakeComputer) { c.fail["check"] = &probe.RunError{Path: "x", Err: broken} },
			map[i18n.Key]string{i18n.CheckWarp: problem, i18n.CheckDiscord: skipped}, exitFailure, "broken"},
		"wrong address in the tunnel": {true, func(c *fakeComputer) { c.discord = probe.DiscordDNS },
			map[i18n.Key]string{i18n.CheckDiscord: problem}, exitFailure, "wrong address for Discord"},
		"Discord is down": {true, func(c *fakeComputer) { c.discord = probe.DiscordFailed },
			map[i18n.Key]string{i18n.CheckDiscord: problem}, exitFailure, "discordstatus.com"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			c := installed(t, test.running)
			c.declined = true
			test.change(c)
			code, output := runOn(c, i18n.English, "", "doctor")
			if code != test.code || len(c.changes) != 0 {
				t.Errorf("code %d, changes %v", code, c.changes)
			}
			expect(t, output, test.text)
			lines := strings.Split(strings.TrimSpace(output), "\n")
			if len(lines) != len(healthy) {
				t.Errorf("%d checks, want %d", len(lines), len(healthy))
			}
			for check, want := range healthy {
				if other := test.differs[check]; other != "" {
					want = other
				}
				if !slices.ContainsFunc(lines, func(line string) bool {
					outcome, rest, _ := strings.Cut(line, " ")
					return outcome == want && strings.HasPrefix(strings.TrimSpace(rest), text(check)+": ")
				}) {
					t.Errorf("%q is not %s:\n%s", text(check), want, output)
				}
			}
		})
	}
}

func TestDoctorShowsTheVersion(t *testing.T) {
	tests := map[string]struct {
		version, latest string
		outcome, text   i18n.Key
		args            []any
	}{
		"new version": {"0.1.0", "0.2.0", i18n.DoctorInfo, i18n.DoctorNewVersion, []any{"0.2.0", "0.1.0", release.Page}},
		"current":     {"0.2.0", "0.2.0", i18n.DoctorOK, i18n.DoctorCurrent, []any{"0.2.0"}},
		"unpublished": {"0.3.0", "0.2.0", i18n.DoctorOK, i18n.DoctorCurrent, []any{"0.3.0"}},
		"prerelease":  {"0.2.0-rc.1", "0.2.0", i18n.DoctorInfo, i18n.DoctorNewVersion, []any{"0.2.0", "0.2.0-rc.1", release.Page}},
		"no answer":   {"0.1.0", "", i18n.DoctorInfo, i18n.DoctorNoAnswer, []any{"0.1.0"}},
		"local build": {"dev", "0.2.0", i18n.DoctorSkipped, i18n.DoctorLocalBuild, nil},
	}
	for name, test := range tests {
		for _, lang := range i18n.Languages {
			setVersion(t, test.version)
			c := installed(t, true)
			c.latest = test.latest
			code, output := runOn(c, lang, "", "doctor")
			if code != exitOK || len(c.changes) != 0 || c.notified != "" {
				t.Errorf("%s: code %d, changes %v", name, code, c.changes)
			}
			lines := strings.Split(strings.TrimSpace(output), "\n")
			last := lines[len(lines)-1]
			if !strings.HasPrefix(last, lang.Text(test.outcome)+" ") ||
				!strings.HasSuffix(last, " "+lang.Text(i18n.CheckUpdate)+": "+lang.Text(test.text, test.args...)) {
				t.Errorf("%s, %s: %q", name, lang, last)
			}
			if (test.version == "dev") != (c.searches == 0) {
				t.Errorf("%s: %d searches", name, c.searches)
			}
		}
	}
}

func TestRemove(t *testing.T) {
	other := wiresock.ServiceInfo{Exists: true, Running: true, Command: `x service -config "` + otherConfig + `"`}
	tests := map[string]struct {
		change    func(*fakeComputer)
		answers   string
		code      int
		uninstall bool // WireSock is gone afterwards.
		asked     bool // About WireSock.
		text      string
	}{
		"with WireSock":    {func(*fakeComputer) {}, "y\ny\n", exitOK, true, true, text(i18n.RemoveDone)},
		"without WireSock": {func(*fakeComputer) {}, "y\nn\n", exitOK, false, true, text(i18n.RemoveDone)},
		"WireSock was there before": {func(c *fakeComputer) { c.state.InstalledWiresock = false },
			"y\ny\n", exitOK, false, false, text(i18n.RemoveDone)},
		"other service":      {func(c *fakeComputer) { c.service = other }, "y\ny\n", exitOK, false, false, otherConfig},
		"half finished":      {func(c *fakeComputer) { c.service, c.config = wiresock.ServiceInfo{}, nil }, "y\nn\n", exitOK, false, true, text(i18n.RemoveDone)},
		"WireSock gone":      {func(c *fakeComputer) { c.client = false }, "y\n", exitOK, true, false, text(i18n.RemoveDone)},
		"uninstall fails":    {func(c *fakeComputer) { c.fail["uninstall WireSock"] = &wiresock.UninstallError{Code: 1} }, "y\ny\n", exitFailure, false, true, "0x1"},
		"service is stuck":   {func(c *fakeComputer) { c.fail["remove service"] = errors.New("stuck") }, "y\nn\n", exitFailure, false, true, "stuck"},
		"daemon is stuck":    {func(c *fakeComputer) { c.fail["remove daemon"] = errors.New("stuck") }, "y\nn\n", exitFailure, false, true, "stuck"},
		"declined":           {func(*fakeComputer) {}, "n\n", exitFailure, false, false, text(i18n.RemoveDeclined)},
		"nothing was set up": {func(c *fakeComputer) { *c = *newComputer() }, "", exitOK, true, false, text(i18n.RemoveNothing)},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			c := installed(t, true)
			test.change(c)
			before := c.service
			code, output := runOn(c, i18n.English, test.answers, "remove")
			if code != test.code || c.client == test.uninstall || strings.Contains(output, text(i18n.UninstallQuestion)) != test.asked {
				t.Errorf("code %d, WireSock %t:\n%s", code, c.client, output)
			}
			expect(t, output, test.text)
			if before == other && c.service != other {
				t.Error("the other program's service was changed")
			}
			switch {
			case code == exitOK && (c.HasFiles() || c.daemon || c.state != nil || c.service.Uses(fakeConfig)):
				t.Errorf("something is left: %+v", c)
			case code == exitFailure && c.state == nil:
				t.Error("a failed removal forgot who installed WireSock")
			case name == "declined" && len(c.changes) != 0:
				t.Errorf("changes %v", c.changes)
			}
		})
	}
}

func TestRunPrivilegedRejectsUnknownCommands(t *testing.T) {
	for _, args := range [][]string{nil, {"en"}, {"en", "terminal"}, {"en", "terminal", "status"}, {"en", "windows", "format"}} {
		a := newApp(i18n.English, input(""), io.Discard, io.Discard, newComputer())
		if code := a.runPrivileged(args); code != exitUsage {
			t.Errorf("%v: code %d", args, code)
		}
	}
}
