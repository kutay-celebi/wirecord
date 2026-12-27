package main

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"wirecord/internal/discord"
	"wirecord/internal/elevate"
	"wirecord/internal/i18n"
	"wirecord/internal/probe"
	"wirecord/internal/store"
	"wirecord/internal/warp"
	"wirecord/internal/wiresock"
)

// explain turns an error into a message that says what the user can do.
func (a *app) explain(err error) string {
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
	)
	switch {
	case errors.As(err, &step):
		return a.lang.Text(i18n.SetupStopped, a.lang.Text(step.name), a.explain(step.err))
	case errors.Is(err, errNotInstalled):
		return a.lang.Text(i18n.NotInstalled)
	case errors.Is(err, store.ErrLocked):
		return a.lang.Text(i18n.Locked)
	case errors.Is(err, errTargetDeclined):
		return a.lang.Text(i18n.TargetDeclined)
	case errors.Is(err, errRemoveDeclined):
		return a.lang.Text(i18n.RemoveDeclined)
	case errors.Is(err, elevate.ErrDeclined):
		return a.lang.Text(i18n.AdminDeclined)
	case errors.Is(err, warp.ErrTermsDeclined):
		return a.lang.Text(i18n.TermsDeclined)
	case errors.As(err, &rejected) && rejected.Status == 0:
		return a.lang.Text(i18n.WarpUnexpected)
	case errors.As(err, &rejected):
		return a.lang.Text(i18n.WarpRejected, rejected.Status)
	case errors.As(err, &network):
		return a.lang.Text(i18n.WarpOffline, network.Err)
	case errors.As(err, &untrusted):
		return a.lang.Text(i18n.FolderUntrusted, untrusted.Path)
	case errors.As(err, &path):
		return a.lang.Text(i18n.ProfileComma, path.Path)
	case errors.Is(err, wiresock.ErrLicenseDeclined):
		return a.lang.Text(i18n.WiresockDeclined)
	case errors.Is(err, wiresock.ErrWingetMissing):
		return a.lang.Text(i18n.WingetMissing, wiresock.DownloadURL)
	case errors.As(err, &install):
		return a.lang.Text(i18n.WiresockInstallFailed, install.Code, wiresock.DownloadURL)
	case errors.Is(err, wiresock.ErrServiceKept):
		return a.lang.Text(i18n.ServiceKept)
	case errors.Is(err, wiresock.ErrBusy):
		return a.lang.Text(i18n.ServiceBusy)
	case errors.As(err, &start):
		return a.lang.Text(i18n.ServiceStartFailed, start.Err)
	case errors.Is(err, wiresock.ErrAppKept):
		return a.lang.Text(i18n.AppKept)
	case errors.Is(err, wiresock.ErrAppConnected):
		return a.lang.Text(i18n.AppStillConnected)
	case errors.As(err, &connect):
		var tried []string
		for _, masking := range connect.tried {
			tried = append(tried, a.maskingName(masking))
		}
		return a.lang.Text(i18n.ConnectFailed, strings.Join(tried, ", "))
	case errors.As(err, &uninstall):
		return a.lang.Text(i18n.UninstallFailed, uninstall.Code)
	case errors.As(err, &noDiscord) && noDiscord.result == probe.DiscordDNS:
		return a.lang.Text(i18n.DiscordWrongAddress)
	case errors.As(err, &noDiscord):
		return a.lang.Text(i18n.DiscordUnreachable)
	case errors.As(err, &check):
		return a.lang.Text(i18n.CheckFailed, check.Err)
	}
	return err.Error()
}

// confirm asks a yes or no question and returns true only for a clear yes.
func (a *app) confirm(question i18n.Key, args ...any) (bool, error) {
	fmt.Fprint(a.out, a.lang.Text(question, args...))
	line, err := a.in.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	return slices.Contains([]string{"y", "yes", "e", "evet"}, answer), nil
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
		a.print(i18n.AppAutoConnect)
	}
	return err
}
