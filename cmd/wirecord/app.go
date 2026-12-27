package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"

	"wirecord/internal/i18n"
	"wirecord/internal/probe"
	"wirecord/internal/schedule"
)

const (
	exitOK      = 0
	exitFailure = 1
	exitUsage   = 2
)

type command struct {
	name    string
	summary i18n.Key // Empty for commands that only wirecord itself runs.
	run     func(*app) error
}

type app struct {
	lang     i18n.Lang
	in       *bufio.Reader
	out      io.Writer
	errOut   io.Writer
	commands []command
	computer computer
}

// errReported means the output already says what is wrong.
var errReported = errors.New("the command failed")

func defaultCommands() []command {
	return []command{
		{"setup", i18n.CommandSetup, setup},
		{"up", i18n.CommandUp, up},
		{"down", i18n.CommandDown, down},
		{"status", i18n.CommandStatus, status},
		{"doctor", i18n.CommandDoctor, doctor},
		{"remove", i18n.CommandRemove, remove},
		{probe.Command, "", probeTunnel},
		{schedule.Command, "", guard(false)},
		{schedule.NetworkCommand, "", guard(true)},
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
		return a.finish(c.run(a))
	}
	a.printError(a.lang.Text(i18n.UnknownCommand, name))
	fmt.Fprintln(a.errOut)
	a.printCommands(a.errOut)
	return exitUsage
}

func (a *app) finish(err error) int {
	if err == nil {
		return exitOK
	}
	if !errors.Is(err, errReported) {
		a.printError(a.explain(err))
	}
	return exitFailure
}

func (a *app) print(key i18n.Key, args ...any) {
	fmt.Fprintln(a.out, a.lang.Text(key, args...))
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
		if c.summary != "" {
			fmt.Fprintf(w, "  %-8s %s\n", c.name, a.lang.Text(c.summary))
		}
	}
	fmt.Fprintf(w, "  %-8s %s\n", "help", a.lang.Text(i18n.CommandHelp))
}
