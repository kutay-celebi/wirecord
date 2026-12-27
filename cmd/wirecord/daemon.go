package main

import (
	"context"
	"errors"
	"io"
	"slices"
	"time"

	"wirecord/internal/daemon"
	"wirecord/internal/i18n"
)

// daemonLimit is longer than any command takes that the daemon runs.
const daemonLimit = 5 * time.Minute

// askDaemon lets the daemon run a privileged command, which needs no
// administrator rights. taken is false when it takes none from this user.
func (a *app) askDaemon(name string) (taken bool, err error) {
	if !slices.Contains(daemon.Commands, name) {
		return false, nil
	}
	conn, err := a.computer.DialDaemon()
	if err != nil {
		return false, nil
	}
	code, err := daemon.Call(conn, daemonLimit, name, string(a.lang), func(text string, isError bool) {
		said := func(i18n.Lang) string { return text }
		if isError {
			a.view.fail(said)
		} else {
			a.view.show(said)
		}
	})
	if err == nil && code != exitOK {
		err = errReported
	}
	return true, err
}

// runDaemon is the hidden command behind wirecord's own service.
func runDaemon(a *app) error {
	return a.computer.RunDaemon(daemon.Service{
		User: func() (string, error) {
			state, err := a.computer.ReadState()
			if err != nil {
				return "", err
			}
			// This fails for an ID that is not one person's account.
			_, err = a.computer.ProfileDir(state.TargetSID)
			return state.TargetSID, err
		},
		Handle: a.answer,
		Watch: func(ctx context.Context, changed <-chan struct{}) {
			// There is nobody to tell about an error. The next check tries again.
			daemon.Watch(ctx, changed, func(networkChanged bool) { _ = a.guard(networkChanged) })
		},
	})
}

// answer is the other side of askDaemon.
func (a *app) answer(conn io.ReadWriteCloser) {
	daemon.Answer(conn, func(command, lang string, show daemon.Show) int {
		client := *a
		client.lang = i18n.Match(lang)
		client.view = daemonView{client.lang, show}
		return client.finish(privileged(command)(&client, nil))
	})
}

// daemonView shows what a command says to the client of the daemon.
type daemonView struct {
	lang i18n.Lang
	send daemon.Show
}

func (v daemonView) show(m message) { v.send(m(v.lang), false) }
func (v daemonView) note(m message) { v.send(m(v.lang), false) }
func (v daemonView) done(m message) { v.send(m(v.lang), false) }
func (v daemonView) fail(m message) { v.send(m(v.lang), true) }
func (daemonView) close()           {}

func (daemonView) step(int, int, i18n.Key) {} // The daemon does nothing that has steps.

func (daemonView) ask(message) (bool, error) {
	return false, errors.New("the wirecord service cannot ask questions")
}
