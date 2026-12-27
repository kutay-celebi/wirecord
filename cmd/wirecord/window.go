package main

import (
	"errors"
	"io"
	"io/fs"
	"strings"

	"wirecord/internal/i18n"
)

// dialogs are the Windows dialogs. Ask, Info and Fail return when the user has
// closed the window.
type dialogs interface {
	Ask(question string) bool
	Info(text string)
	Fail(text string)
	StartProgress(text string) progress
}

type progress interface {
	SetText(text string)
	Close()
}

// windowView is the view of a command that was started without a terminal.
type windowView struct {
	lang     i18n.Lang
	dialogs  dialogs
	hint     i18n.Key // What to do after a failure, if there is something to say.
	progress progress
}

func (w *windowView) show(m message) {
	if w.progress == nil {
		w.progress = w.dialogs.StartProgress(m(w.lang))
	} else {
		w.progress.SetText(m(w.lang))
	}
}

func (w *windowView) note(m message) {
	w.close()
	w.dialogs.Info(m(w.lang))
}

func (w *windowView) fail(m message) {
	w.close()
	text := m(w.lang)
	if w.hint != "" {
		text += "\n\n" + w.lang.Text(w.hint)
	}
	w.dialogs.Fail(text)
}

func (w *windowView) ask(question message) (bool, error) {
	w.close()
	return w.dialogs.Ask(question(w.lang)), nil
}

func (w *windowView) close() {
	if w.progress != nil {
		w.progress.Close()
		w.progress = nil
	}
}

func (a *app) useWindows(hint i18n.Key) {
	a.useTerminal(strings.NewReader(""), io.Discard, io.Discard)
	a.view = &windowView{lang: a.lang, dialogs: a.dialogs, hint: hint}
	a.windowed = true
}

// open is what a double click does.
func open(a *app) error {
	same, err := a.computer.IsInstalledProgram()
	_, notReady := a.ownService()
	if errors.Is(err, fs.ErrNotExist) || errors.Is(notReady, errNotInstalled) {
		return setupInWindows(a)
	}
	if err := errors.Join(err, notReady); err != nil {
		return err
	}
	if !same {
		update, err := a.confirm(i18n.UpdateQuestion)
		if err != nil {
			return err
		}
		if update {
			return setupTunnel(a)
		}
	}
	return a.computer.OpenTray()
}

func setupInWindows(a *app) error {
	accepted, err := a.view.ask(func(lang i18n.Lang) string {
		return lang.Text(i18n.SetupQuestion) + "\n" + lang.Text(i18n.DNSNotice)
	})
	if err != nil || !accepted {
		return err
	}
	if err := setupTunnel(a); err != nil {
		return err
	}
	a.note(i18n.SetupFinished)
	return nil
}

// removeInWindows is what the list of installed apps starts.
func removeInWindows(a *app) error {
	a.useWindows("")
	if err := remove(a); !errors.Is(err, errRemoveDeclined) {
		return err
	}
	return nil
}
