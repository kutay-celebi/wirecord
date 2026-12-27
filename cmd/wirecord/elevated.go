package main

import (
	"wirecord/internal/i18n"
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
	case "remove":
		return removePrivileged
	}
	return nil
}

// asAdministrator runs the privileged part of a command, in this process if it
// has the rights and otherwise in a new one that uses the same terminal.
func (a *app) asAdministrator(name string, args ...string) error {
	if a.computer.Elevated() {
		return privileged(name)(a, args)
	}
	a.print(i18n.AdminNotice)
	code, err := a.computer.Elevate(append([]string{string(a.lang), name}, args...), a.in, a.out, a.errOut)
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
	if len(args) < 2 {
		return exitUsage
	}
	run := privileged(args[1])
	if run == nil {
		return exitUsage
	}
	a.lang = i18n.Match(args[0])
	return a.finish(run(a, args[2:]))
}
