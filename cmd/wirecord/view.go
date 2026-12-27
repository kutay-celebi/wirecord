package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"wirecord/internal/i18n"
)

// message is a text that can be shown in any language.
type message func(i18n.Lang) string

// view shows what a command says and asks its questions.
type view interface {
	// step says which part of a longer work begins.
	step(number, total int, name i18n.Key)
	// show says what is being done, or what was done.
	show(message)
	// note is for something the user should not miss.
	note(message)
	// done is for the result that the user has waited for.
	done(message)
	fail(message)
	ask(question message) (bool, error)
	// close removes what is still on the screen.
	close()
}

func (a *app) print(key i18n.Key, args ...any) {
	a.view.show(func(lang i18n.Lang) string { return lang.Text(key, args...) })
}

func (a *app) note(key i18n.Key, args ...any) {
	a.view.note(func(lang i18n.Lang) string { return lang.Text(key, args...) })
}

// confirm asks a yes or no question and returns true only for a clear yes.
func (a *app) confirm(question i18n.Key, args ...any) (bool, error) {
	return a.view.ask(func(lang i18n.Lang) string { return lang.Text(question, args...) })
}

type terminal struct {
	lang   i18n.Lang
	in     *bufio.Reader
	out    io.Writer
	errOut io.Writer
}

func (t *terminal) step(number, total int, name i18n.Key) {
	fmt.Fprintln(t.out, t.lang.Text(i18n.SetupStep, number, total, name))
}

func (t *terminal) show(m message) { fmt.Fprintln(t.out, m(t.lang)) }

func (t *terminal) note(m message) { t.show(m) }

func (t *terminal) done(m message) { t.show(m) }

func (t *terminal) fail(m message) { fmt.Fprintln(t.errOut, t.lang.Text(i18n.ErrorPrefix, m(t.lang))) }

func (t *terminal) close() {}

func (t *terminal) ask(question message) (bool, error) {
	fmt.Fprintf(t.out, "%s %s ", question(t.lang), t.lang.Text(i18n.YesNo))
	line, err := t.in.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	return slices.Contains([]string{"y", "yes", "e", "evet"}, answer), nil
}
