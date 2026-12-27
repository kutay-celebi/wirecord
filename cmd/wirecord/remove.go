package main

import (
	"errors"

	"wirecord/internal/i18n"
)

var errRemoveDeclined = errors.New("removal was not confirmed")

func remove(a *app) error {
	_, err := a.ownService()
	if errors.Is(err, errNotInstalled) && !a.computer.HasFiles() {
		a.note(i18n.RemoveNothing)
		return nil
	}
	if err != nil && !errors.Is(err, errNotInstalled) {
		return err
	}
	accepted, err := a.confirm(i18n.RemoveQuestion)
	if err != nil {
		return err
	}
	if !accepted {
		return errRemoveDeclined
	}
	wasOpen, err := a.computer.CloseTray()
	if err != nil {
		return err
	}
	// Windows does not know whose notice it is once the shortcut is gone.
	a.computer.CloseNotice()
	err = a.asAdministrator("remove")
	if err != nil && wasOpen {
		// After a removal that got far enough there is no program to open.
		_ = a.computer.OpenTray()
	}
	if err != nil {
		return err
	}
	// The administrator can be somebody else and could not delete it.
	return a.computer.ForgetNotifiedVersion()
}

// removePrivileged can be repeated when it fails. The state goes after WireSock,
// because it knows who installed it. The entry in the list of installed apps
// goes last, after the program that it starts.
func removePrivileged(a *app, _ []string) error {
	c := a.computer
	service, err := c.Service()
	if err != nil {
		return err
	}
	own := service.Uses(c.ConfigPath())
	uninstall := false
	// Another program that has taken over the service needs WireSock.
	if state, err := c.ReadState(); err == nil && state.InstalledWiresock && (own || !service.Exists) {
		if _, found, err := c.Find(); err != nil {
			return err
		} else if found {
			if uninstall, err = a.confirm(i18n.UninstallQuestion); err != nil {
				return err
			}
		}
	}
	release, err := a.lock()
	if err != nil {
		return err
	}
	defer release()
	if err := c.RemoveDaemon(); err != nil {
		return err
	}
	if own {
		if err := c.RemoveService(); err != nil {
			return err
		}
	} else if service.Exists {
		a.note(i18n.RemoveOtherService, service.Config())
	}
	if _, err := c.SetDiscordDNS(false); err != nil {
		return err
	}
	if uninstall {
		if err := c.Uninstall(); err != nil {
			return err
		}
	}
	release() // The lock is one of the files.
	if err := c.RemoveFiles(); err != nil {
		return err
	}
	if err := c.RemoveProgram(); err != nil {
		return err
	}
	if err := c.RemoveEntries(); err != nil {
		return err
	}
	a.note(i18n.RemoveDone)
	return nil
}
