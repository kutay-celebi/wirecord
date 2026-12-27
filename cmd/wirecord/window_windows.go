package main

import (
	"os"

	"wirecord/internal/desktop"
	"wirecord/internal/dialog"
	"wirecord/internal/i18n"
	"wirecord/internal/tray"
)

type realDialogs struct{}

func (realDialogs) Ask(question string) bool           { return dialog.Ask(question) }
func (realDialogs) Info(text string)                   { dialog.Info(text) }
func (realDialogs) Fail(text string)                   { dialog.Fail(text) }
func (realDialogs) StartProgress(text string) progress { return dialog.StartProgress(text) }

func openSetup(look tray.SetupLook) setupWindow {
	if window := tray.OpenSetup(look); window != nil {
		return window
	}
	return nil
}

// useDesktop gives a its windows and its icon, and reports whether wirecord was
// double-clicked.
func useDesktop(a *app) (doubleClicked bool) {
	a.dialogs, a.runTray, a.openSetup = realDialogs{}, showTray, openSetup
	if len(os.Args) > 1 || !desktop.OpenedOutsideTerminal() {
		return false
	}
	desktop.LeaveConsole()
	a.useWindows(i18n.SetupRetry)
	return true
}
