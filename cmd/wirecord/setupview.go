package main

import (
	"slices"
	"strings"

	"wirecord/internal/i18n"
	"wirecord/internal/tray"
)

// setupWindow shows the whole setup in one place. Ask waits for one of the
// choices of the look.
type setupWindow interface {
	Show(tray.SetupLook)
	Ask(tray.SetupLook) (choice int)
	Close()
}

// setupView is the view of a setup that was started with a double click. All
// steps are visible from the first question to the result.
type setupView struct {
	lang   i18n.Lang
	window setupWindow
	steps  []tray.SetupStep // The first one ends when the process with administrator rights starts.
	names  []i18n.Key
	notes  []string
	begun  bool
}

// useSetupWindow keeps the dialogs when Windows cannot show the window.
func (a *app) useSetupWindow() {
	if a.openSetup == nil {
		return
	}
	v := &setupView{lang: a.lang, names: append([]i18n.Key{i18n.StepAdmin}, setupSteps...)}
	for _, name := range v.names {
		v.steps = append(v.steps, tray.SetupStep{Name: a.lang.Text(name)})
	}
	if window := a.openSetup(v.look(i18n.SetupRunning, "")); window != nil {
		v.window = window
		a.view = v
	}
}

func (v *setupView) look(title i18n.Key, text string, choices ...i18n.Key) tray.SetupLook {
	look := tray.SetupLook{Title: v.lang.Text(title), Text: text, Steps: slices.Clone(v.steps)}
	for _, choice := range choices {
		look.Choices = append(look.Choices, v.lang.Text(choice))
	}
	return look
}

// refresh shows the steps, and the notes until there is a result.
func (v *setupView) refresh() {
	v.window.Show(v.look(i18n.SetupRunning, strings.Join(v.notes, "\n\n")))
}

// begin starts the step at i, which ends the ones before it.
func (v *setupView) begin(i int) {
	v.begun = true
	for j := range v.steps {
		switch {
		case j < i:
			v.steps[j].State = tray.StepDone
		case j == i:
			v.steps[j].State, v.steps[j].Detail = tray.StepRunning, ""
		}
	}
	v.refresh()
}

func (v *setupView) step(_, _ int, name i18n.Key) {
	if i := slices.Index(v.names, name); i >= 0 {
		v.steps[0].Detail = ""
		v.begin(i)
	}
}

// show is about the step that runs.
func (v *setupView) show(m message) {
	if i := v.running(); i >= 0 {
		v.steps[i].Detail = m(v.lang)
		v.refresh()
	}
}

func (v *setupView) running() int {
	return slices.IndexFunc(v.steps, func(s tray.SetupStep) bool { return s.State == tray.StepRunning })
}

func (v *setupView) note(m message) {
	v.notes = append(v.notes, m(v.lang))
	v.refresh()
}

func (v *setupView) ask(question message) (bool, error) {
	text := question(v.lang)
	look := v.look(i18n.SetupWaiting, text, i18n.ChoiceYes, i18n.ChoiceNo)
	if !v.begun {
		// The first question is what the window was opened for.
		look.Title, look.Text, _ = strings.Cut(text, "\n")
	}
	accepted := v.window.Ask(look) == 0
	if accepted && !v.begun {
		v.begin(0)
	} else {
		v.refresh()
	}
	return accepted, nil
}

func (v *setupView) done(m message) {
	for i := range v.steps {
		v.steps[i].State = tray.StepDone
	}
	v.steps[len(v.steps)-1].Detail = "" // The text says the same.
	title, text, _ := strings.Cut(m(v.lang), "\n")
	text = strings.Join(append([]string{text}, v.notes...), "\n\n")
	look := v.look(i18n.SetupRunning, text, i18n.ChoiceOK)
	look.Title = title
	v.window.Ask(look)
}

// fail leaves out the notes, which are about a tunnel that works.
func (v *setupView) fail(m message) {
	if i := v.running(); i >= 0 {
		// The detail says what is being done, which is over.
		v.steps[i].State, v.steps[i].Detail = tray.StepFailed, ""
	}
	text := m(v.lang) + "\n\n" + v.lang.Text(i18n.SetupRetry)
	v.window.Ask(v.look(i18n.SetupFailed, text, i18n.ChoiceOK))
}

func (v *setupView) close() { v.window.Close() }
