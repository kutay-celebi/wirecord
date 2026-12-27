package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"

	"wirecord/internal/desktop"
	"wirecord/internal/i18n"
	"wirecord/internal/probe"
	"wirecord/internal/schedule"
	"wirecord/internal/tray"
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

func newApp(lang i18n.Lang, in io.Reader, out, errOut io.Writer, computer computer) *app {
	a := &app{lang: lang, commands: defaultCommands(), computer: computer}
	a.useTerminal(in, out, errOut)
	return a
}

func (a *app) useTerminal(in io.Reader, out, errOut io.Writer) {
	a.in, a.out, a.errOut = bufio.NewReader(in), out, errOut
	a.view = &terminal{a.lang, a.in, out, errOut}
}

type app struct {
	lang     i18n.Lang
	view     view
	in       *bufio.Reader
	out      io.Writer
	errOut   io.Writer
	commands []command
	computer computer

	windowed bool // There is no terminal.
	dialogs  dialogs
	runTray  func(labels tray.Labels, events chan tray.Event, work func(show func(tray.Look))) error
}

// errReported means the output already says what is wrong.
var errReported = errors.New("the command failed")

func defaultCommands() []command {
	commands := []command{
		{"setup", i18n.CommandSetup, setup},
		{"up", i18n.CommandUp, up},
		{"down", i18n.CommandDown, down},
		{"status", i18n.CommandStatus, status},
		{"doctor", i18n.CommandDoctor, doctor},
		{"remove", i18n.CommandRemove, remove},
		{"version", i18n.CommandVersion, printVersion},
		{probe.Command, "", probeTunnel},
		{schedule.Command, "", guard(false)},
		{schedule.NetworkCommand, "", guard(true)},
		{schedule.Tray, "", openTray(false)},
		{schedule.TrayLogon, "", openTray(true)},
		{desktop.RemoveCommand, "", removeInWindows},
	}
	for _, action := range schedule.Actions {
		commands = append(commands, command{schedule.CommandPrefix + action, "", inTask(action)})
	}
	return commands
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
	defer a.view.close()
	if err == nil {
		return exitOK
	}
	if !errors.Is(err, errReported) {
		a.view.fail(func(lang i18n.Lang) string { return explain(lang, err) })
	}
	return exitFailure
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
