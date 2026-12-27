package main

import (
	"fmt"
	"strings"

	"wirecord/internal/discord"
	"wirecord/internal/i18n"
	"wirecord/internal/probe"
	"wirecord/internal/wiresock"
)

// diagnosis prints one line for each check and counts the problems.
type diagnosis struct {
	*app
	problems int
}

func (d *diagnosis) line(outcome, check, text i18n.Key, args ...any) {
	if outcome == i18n.DoctorProblem {
		d.problems++
	}
	fmt.Fprintf(d.out, "%-9s %s: %s\n", d.lang.Text(outcome), d.lang.Text(check), d.lang.Text(text, args...))
}

// doctor changes nothing and needs no administrator rights.
func doctor(a *app) error {
	d := &diagnosis{app: a}
	d.checkWiresock()
	running, anyTunnel := d.checkService()
	d.checkDaemon()
	d.checkConfig()
	d.checkFolders()
	d.checkNetworkDNS(anyTunnel)
	d.checkConnection(running)
	d.checkUpdate()
	if d.problems > 0 {
		return errReported
	}
	return nil
}

func (d *diagnosis) checkWiresock() {
	client, found, err := d.computer.Find()
	switch {
	case err != nil:
		d.line(i18n.DoctorProblem, i18n.CheckWiresock, i18n.DoctorFailed, err)
	case !found:
		d.line(i18n.DoctorProblem, i18n.CheckWiresock, i18n.DoctorNoWiresock)
	default:
		d.line(i18n.DoctorOK, i18n.CheckWiresock, i18n.DoctorVersion, client.Version)
	}
}

// checkService reports whether wirecord's service runs, and whether any tunnel
// carries the DNS queries.
func (d *diagnosis) checkService() (running, anyTunnel bool) {
	service, err := d.computer.Service()
	app := d.computer.State()
	own := service.Uses(d.computer.ConfigPath())
	switch {
	case err != nil:
		d.line(i18n.DoctorProblem, i18n.CheckService, i18n.DoctorFailed, err)
	case !service.Exists:
		d.line(i18n.DoctorProblem, i18n.CheckService, i18n.DoctorNoService)
	case !own:
		d.line(i18n.DoctorProblem, i18n.CheckService, i18n.DoctorOtherService, service.Config())
	case service.Running:
		d.line(i18n.DoctorOK, i18n.CheckService, i18n.DoctorRunning)
	case app != wiresock.AppConnected && d.paused(service):
		d.line(i18n.DoctorProblem, i18n.CheckService, i18n.DoctorPaused)
	case app == wiresock.AppAbsent:
		d.line(i18n.DoctorProblem, i18n.CheckService, i18n.DoctorStopped)
	default:
		d.line(i18n.DoctorProblem, i18n.CheckService, i18n.DoctorAppConflict)
	}
	return own && service.Running, service.Running || app == wiresock.AppConnected
}

func (d *diagnosis) checkDaemon() {
	if _, err := d.ownService(); err != nil {
		d.line(i18n.DoctorSkipped, i18n.CheckDaemon, i18n.DoctorNoSetup)
		return
	}
	switch running, err := d.computer.DaemonRunning(); {
	case err != nil:
		d.line(i18n.DoctorProblem, i18n.CheckDaemon, i18n.DoctorFailed, err)
	case !running:
		d.line(i18n.DoctorProblem, i18n.CheckDaemon, i18n.DoctorNoDaemon)
	default:
		d.line(i18n.DoctorOK, i18n.CheckDaemon, i18n.DoctorRunning)
	}
}

func (d *diagnosis) checkConfig() {
	found, err := d.computer.HasConfig()
	switch {
	case err != nil:
		d.line(i18n.DoctorProblem, i18n.CheckConfig, i18n.DoctorFailed, err)
	case !found:
		d.line(i18n.DoctorProblem, i18n.CheckConfig, i18n.DoctorNoConfig)
	default:
		d.line(i18n.DoctorOK, i18n.CheckConfig, i18n.DoctorFound)
	}
}

func (d *diagnosis) checkFolders() {
	state, err := d.computer.ReadState()
	if err != nil {
		d.line(i18n.DoctorSkipped, i18n.CheckFolders, i18n.DoctorNoSetup)
		return
	}
	folders, err := d.discordFolders(state.TargetSID)
	if err != nil {
		d.line(i18n.DoctorProblem, i18n.CheckFolders, i18n.DoctorFailed, explain(d.lang, err))
		return
	}
	installed := discord.Installed(folders, d.computer.HasMatch)
	if len(installed) == 0 {
		d.line(i18n.DoctorInfo, i18n.CheckFolders, i18n.DoctorNoDiscord)
		return
	}
	for i, folder := range installed {
		installed[i] = folder[strings.LastIndex(folder, `\`)+1:]
	}
	fmt.Fprintf(d.out, "%-9s %s: %s\n", d.lang.Text(i18n.DoctorOK), d.lang.Text(i18n.CheckFolders), strings.Join(installed, ", "))
}

func (d *diagnosis) checkNetworkDNS(tunnelOn bool) {
	switch d.computer.NetworkDNS(tunnelOn) {
	case probe.DNSSkipped:
		d.line(i18n.DoctorSkipped, i18n.CheckNetworkDNS, i18n.DoctorTunnelOn)
	case probe.DNSCorrect:
		d.line(i18n.DoctorOK, i18n.CheckNetworkDNS, i18n.DoctorDNSCorrect)
	case probe.DNSWrong:
		d.line(i18n.DoctorInfo, i18n.CheckNetworkDNS, i18n.DoctorDNSWrong)
	default:
		d.line(i18n.DoctorInfo, i18n.CheckNetworkDNS, i18n.DoctorDNSUnknown)
	}
}

func (d *diagnosis) checkConnection(running bool) {
	if !running {
		d.line(i18n.DoctorSkipped, i18n.CheckWarp, i18n.DoctorNeedsService)
		d.line(i18n.DoctorSkipped, i18n.CheckDiscord, i18n.DoctorNeedsService)
		return
	}
	result, err := d.computer.Check()
	if err != nil || result.Warp != probe.WarpOn {
		if err != nil {
			d.line(i18n.DoctorProblem, i18n.CheckWarp, i18n.DoctorFailed, explain(d.lang, err))
		} else {
			d.line(i18n.DoctorProblem, i18n.CheckWarp, i18n.DoctorNoWarp)
		}
		d.line(i18n.DoctorSkipped, i18n.CheckDiscord, i18n.DoctorNeedsWarp)
		return
	}
	d.line(i18n.DoctorOK, i18n.CheckWarp, i18n.DoctorConnected)
	switch result.Discord {
	case probe.DiscordOK:
		d.line(i18n.DoctorOK, i18n.CheckDiscord, i18n.DoctorConnected)
	case probe.DiscordDNS:
		d.line(i18n.DoctorProblem, i18n.CheckDiscord, i18n.DiscordWrongAddress)
	default:
		d.line(i18n.DoctorProblem, i18n.CheckDiscord, i18n.DiscordUnreachable)
	}
}
