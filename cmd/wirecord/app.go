package main

import (
	"errors"
	"fmt"
	"io"

	"wirecord/internal/i18n"
)

const (
	exitOK      = 0
	exitFailure = 1
	exitUsage   = 2
)

type command struct {
	name    string
	summary i18n.Key
	run     func(*app) error
}

type app struct {
	lang     i18n.Lang
	in       io.Reader
	out      io.Writer
	errOut   io.Writer
	commands []command
}

func defaultCommands() []command {
	return []command{
		{"setup", i18n.CommandSetup, notAvailable("setup")},
		{"up", i18n.CommandUp, notAvailable("up")},
		{"down", i18n.CommandDown, notAvailable("down")},
		{"status", i18n.CommandStatus, notAvailable("status")},
		{"doctor", i18n.CommandDoctor, notAvailable("doctor")},
		{"remove", i18n.CommandRemove, notAvailable("remove")},
	}
}

func notAvailable(name string) func(*app) error {
	return func(a *app) error {
		return errors.New(a.lang.Text(i18n.NotAvailable, name))
	}
}

func (a *app) run(args []string) int {
	if len(args) == 0 || isHelp(args[0]) {
		a.printHelp(a.out)
		return exitOK
	}
	name := args[0]
	for _, c := range a.commands {
		if c.name != name {
			continue
		}
		if len(args) > 1 {
			a.printError(a.lang.Text(i18n.ExtraArguments, name))
			return exitUsage
		}
		if err := c.run(a); err != nil {
			a.printError(a.explain(err))
			return exitFailure
		}
		return exitOK
	}
	a.printError(a.lang.Text(i18n.UnknownCommand, name))
	fmt.Fprintln(a.errOut)
	a.printCommands(a.errOut)
	return exitUsage
}

func isHelp(arg string) bool {
	return arg == "help" || arg == "-h" || arg == "--help"
}

func (a *app) printError(message string) {
	fmt.Fprintln(a.errOut, a.lang.Text(i18n.ErrorPrefix, message))
}

func (a *app) printHelp(w io.Writer) {
	fmt.Fprintf(w, "%s\n\n%s\n\n", a.lang.Text(i18n.HelpIntro), a.lang.Text(i18n.HelpUsage))
	a.printCommands(w)
}

func (a *app) printCommands(w io.Writer) {
	fmt.Fprintln(w, a.lang.Text(i18n.HelpCommands))
	for _, c := range a.commands {
		fmt.Fprintf(w, "  %-8s %s\n", c.name, a.lang.Text(c.summary))
	}
	fmt.Fprintf(w, "  %-8s %s\n", "help", a.lang.Text(i18n.CommandHelp))
}
