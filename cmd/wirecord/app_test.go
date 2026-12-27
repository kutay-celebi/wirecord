package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"wirecord/internal/i18n"
)

func runApp(lang i18n.Lang, commands []command, args ...string) (code int, out, errOut string) {
	var stdout, stderr bytes.Buffer
	a := newApp(lang, input(""), &stdout, &stderr, nil)
	a.commands = commands
	return a.run(args), stdout.String(), stderr.String()
}

func TestHelpListsEveryCommand(t *testing.T) {
	for _, args := range [][]string{nil, {"help"}, {"-h"}, {"--help"}} {
		code, out, errOut := runApp(i18n.English, defaultCommands(), args...)
		if code != exitOK || errOut != "" {
			t.Errorf("%v: code %d, stderr %q", args, code, errOut)
		}
		for _, c := range defaultCommands() {
			if c.summary == "" {
				if strings.Contains(out, c.name) {
					t.Errorf("%v: the internal command %s is listed", args, c.name)
				}
				continue
			}
			if !strings.Contains(out, c.name) || !strings.Contains(out, i18n.English.Text(c.summary)) {
				t.Errorf("%v: %s or its description is missing", args, c.name)
			}
		}
	}
}

func TestNoArgumentsRunsNoCommand(t *testing.T) {
	commands := []command{{"up", i18n.CommandUp, func(*app) error {
		t.Error("a command ran")
		return nil
	}}}
	runApp(i18n.English, commands)
}

func TestUnknownCommandListsCommands(t *testing.T) {
	code, out, errOut := runApp(i18n.Turkish, defaultCommands(), "baslat")
	if code != exitUsage || out != "" {
		t.Errorf("code %d, stdout %q", code, out)
	}
	for _, want := range []string{"baslat", "setup", "remove"} {
		if !strings.Contains(errOut, want) {
			t.Errorf("stderr does not mention %q: %s", want, errOut)
		}
	}
}

func TestExitCodesDoNotDependOnLanguage(t *testing.T) {
	commands := []command{
		{"good", i18n.CommandUp, func(*app) error { return nil }},
		{"bad", i18n.CommandUp, func(*app) error { return errors.New("no tunnel") }},
	}
	tests := []struct {
		args []string
		want int
	}{
		{nil, exitOK},
		{[]string{"good"}, exitOK},
		{[]string{"bad"}, exitFailure},
		{[]string{"good", "extra"}, exitUsage},
		{[]string{"missing"}, exitUsage},
	}
	for _, lang := range []i18n.Lang{i18n.English, i18n.Turkish} {
		for _, test := range tests {
			if code, _, _ := runApp(lang, commands, test.args...); code != test.want {
				t.Errorf("%s %v: code %d, want %d", lang, test.args, code, test.want)
			}
		}
	}
}

func TestFailureIsPrintedToStderr(t *testing.T) {
	commands := []command{{"bad", i18n.CommandUp, func(*app) error { return errors.New("no tunnel") }}}
	_, out, errOut := runApp(i18n.English, commands, "bad")
	if out != "" || !strings.Contains(errOut, "no tunnel") {
		t.Errorf("stdout %q, stderr %q", out, errOut)
	}
}
