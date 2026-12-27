package main

import (
	"io"

	"wirecord/internal/daemon"
	"wirecord/internal/i18n"
)

// How the process with administrator rights talks to the user: it writes for the
// terminal of the first process, or sends what the first process shows in its
// windows.
const (
	inTerminal = "terminal"
	inWindows  = "windows"
)

// privileged returns the part of a command that needs administrator rights.
// Its arguments come from a process without them, so it must check them.
func privileged(name string) func(a *app, args []string) error {
	switch name {
	case "setup":
		return setupPrivileged
	case "up":
		return upPrivileged
	case "down":
		return downPrivileged
	case "autostart-on":
		return setAutostart(true)
	case "autostart-off":
		return setAutostart(false)
	case "remove":
		return removePrivileged
	}
	return nil
}

// asAdministrator runs the privileged part of a command, in this process if it
// has the rights, in the daemon if this user may send it commands, and
// otherwise in a new process that uses the same terminal.
func (a *app) asAdministrator(name string, args ...string) error {
	if a.computer.Elevated() {
		return privileged(name)(a, args)
	}
	if taken, err := a.askDaemon(name); taken {
		return err
	}
	if a.quiet {
		return daemon.ErrSilent
	}
	a.print(i18n.AdminNotice)
	command := func(mode string) []string { return append([]string{string(a.lang), mode, name}, args...) }
	if a.windowed {
		return relayTo(a.view, func(in io.Reader, out io.Writer) (int, error) {
			return a.computer.Elevate(command(inWindows), in, out, io.Discard)
		})
	}
	code, err := a.computer.Elevate(command(inTerminal), a.in, a.out, a.errOut)
	if err != nil {
		return err
	}
	if code != exitOK {
		return errReported
	}
	return nil
}

// runPrivileged is the other side of asAdministrator. The language is passed
// on, because the administrator can be another user.
func (a *app) runPrivileged(args []string) int {
	if len(args) < 3 {
		return exitUsage
	}
	run := privileged(args[2])
	if run == nil {
		return exitUsage
	}
	a.lang = i18n.Match(args[0])
	if args[1] == inWindows {
		a.view = newRemoteView(a.lang, a.in, a.out)
		a.windowed = true
	} else {
		a.useTerminal(a.in, a.out, a.errOut)
	}
	return a.finish(run(a, args[3:]))
}
