package main

import (
	"errors"
	"strings"

	"wirecord/internal/daemon"
	"wirecord/internal/discord"
	"wirecord/internal/elevate"
	"wirecord/internal/i18n"
	"wirecord/internal/probe"
	"wirecord/internal/release"
	"wirecord/internal/store"
	"wirecord/internal/tray"
	"wirecord/internal/warp"
	"wirecord/internal/wiresock"
)

// explain turns an error into a message that says what the user can do.
func explain(lang i18n.Lang, err error) string {
	var (
		rejected  *warp.RejectedError
		network   *warp.NetworkError
		untrusted *store.UntrustedFolderError
		path      *discord.PathError
		install   *wiresock.InstallError
		start     *wiresock.StartError
		uninstall *wiresock.UninstallError
		connect   *connectError
		noDiscord *discordError
		check     *probe.RunError
		step      *stepError
		ended     *endedError
		page      *pageError
	)
	switch {
	case errors.As(err, &step):
		return lang.Text(i18n.SetupStopped, step.name, explain(lang, step.err))
	case errors.As(err, &ended):
		return lang.Text(i18n.ElevatedEnded, ended.code)
	case errors.Is(err, errNotInstalled):
		return lang.Text(i18n.NotInstalled)
	case errors.Is(err, store.ErrLocked):
		return lang.Text(i18n.Locked)
	case errors.Is(err, tray.ErrStillOpen):
		return lang.Text(i18n.TrayStillOpen)
	case errors.Is(err, daemon.ErrSilent):
		return lang.Text(i18n.DaemonSilent)
	case errors.Is(err, errTargetDeclined):
		return lang.Text(i18n.TargetDeclined)
	case errors.Is(err, errRemoveDeclined):
		return lang.Text(i18n.RemoveDeclined)
	case errors.Is(err, elevate.ErrDeclined):
		return lang.Text(i18n.AdminDeclined)
	case errors.Is(err, warp.ErrTermsDeclined):
		return lang.Text(i18n.TermsDeclined)
	case errors.As(err, &rejected) && rejected.Status == 0:
		return lang.Text(i18n.WarpUnexpected)
	case errors.As(err, &rejected):
		return lang.Text(i18n.WarpRejected, rejected.Status)
	case errors.As(err, &network):
		return lang.Text(i18n.WarpOffline, network.Err)
	case errors.As(err, &untrusted):
		return lang.Text(i18n.FolderUntrusted, untrusted.Path)
	case errors.As(err, &path):
		return lang.Text(i18n.ProfileComma, path.Path)
	case errors.Is(err, wiresock.ErrLicenseDeclined):
		return lang.Text(i18n.WiresockDeclined)
	case errors.Is(err, wiresock.ErrWingetMissing):
		return lang.Text(i18n.WingetMissing, wiresock.DownloadURL)
	case errors.As(err, &install):
		return lang.Text(i18n.WiresockInstallFailed, install.Code, wiresock.DownloadURL)
	case errors.Is(err, wiresock.ErrServiceKept):
		return lang.Text(i18n.ServiceKept)
	case errors.Is(err, wiresock.ErrBusy):
		return lang.Text(i18n.ServiceBusy)
	case errors.As(err, &start):
		return lang.Text(i18n.ServiceStartFailed, start.Err)
	case errors.Is(err, wiresock.ErrAppKept):
		return lang.Text(i18n.AppKept)
	case errors.Is(err, wiresock.ErrAppConnected):
		return lang.Text(i18n.AppStillConnected)
	case errors.As(err, &connect):
		var tried []string
		for _, masking := range connect.tried {
			tried = append(tried, lang.Text(maskingName(masking)))
		}
		return lang.Text(i18n.ConnectFailed, strings.Join(tried, ", "))
	case errors.As(err, &uninstall):
		return lang.Text(i18n.UninstallFailed, uninstall.Code)
	case errors.As(err, &noDiscord) && noDiscord.result == probe.DiscordDNS:
		return lang.Text(i18n.DiscordWrongAddress)
	case errors.As(err, &noDiscord):
		return lang.Text(i18n.DiscordUnreachable)
	case errors.As(err, &check):
		return lang.Text(i18n.CheckFailed, check.Err)
	case errors.As(err, &page):
		return lang.Text(i18n.PageNotOpened, release.Page)
	}
	return err.Error()
}

func (a *app) acceptTerms() (bool, error) {
	return a.confirm(i18n.TermsQuestion, warp.TermsURL)
}

func (a *app) acceptWiresock() (bool, error) {
	return a.confirm(i18n.WiresockQuestion, wiresock.LicenseURL)
}

func (a *app) acceptServiceReplacement(otherConfig string) (bool, error) {
	return a.confirm(i18n.ServiceQuestion, otherConfig)
}

func (a *app) acceptAppDisconnect(state wiresock.AppState) (bool, error) {
	if state == wiresock.AppConnected {
		return a.confirm(i18n.AppConnectedQuestion)
	}
	return a.confirm(i18n.AppUnknownQuestion)
}

// releaseApp frees the connection for wirecord's service.
func (a *app) releaseApp(desktop wiresock.App) error {
	disconnected, err := wiresock.ReleaseApp(desktop, a.acceptAppDisconnect)
	if disconnected {
		a.note(i18n.AppAutoConnect)
	}
	return err
}
