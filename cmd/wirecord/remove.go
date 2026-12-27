package main

import (
	"errors"

	"wirecord/internal/i18n"
)

var errRemoveDeclined = errors.New("removal was not confirmed")

func remove(a *app) error {
	_, err := a.ownService()
	if errors.Is(err, errNotInstalled) && !a.computer.HasFiles() {
		a.print(i18n.RemoveNothing)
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
	return a.asAdministrator("remove")
}

// removePrivileged deletes the state last, so a failed removal can be repeated
// and still knows who installed WireSock.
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
	if err := c.RemoveGuard(); err != nil {
		return err
	}
	if own {
		if err := c.RemoveService(); err != nil {
			return err
		}
	} else if service.Exists {
		a.print(i18n.RemoveOtherService, service.Config())
	}
	if uninstall {
		if err := c.Uninstall(); err != nil {
			return err
		}
	}
	if err := c.RemoveProgram(); err != nil {
		return err
	}
	release() // The lock is one of the files.
	if err := c.RemoveFiles(); err != nil {
		return err
	}
	a.print(i18n.RemoveDone)
	return nil
}
