package main

import (
	"errors"
	"slices"
	"time"

	"wirecord/internal/i18n"
	"wirecord/internal/schedule"
	"wirecord/internal/store"
)

const (
	// taskLimit is as long as Windows lets a task run.
	taskLimit    = 5 * time.Minute
	taskInterval = 100 * time.Millisecond
)

var errTaskSilent = errors.New("the task did not answer")

// asTask runs a privileged action in its scheduled task, which needs no
// administrator rights. started is false when this user has no such task.
func (a *app) asTask(name string) (started bool, err error) {
	if !slices.Contains(schedule.Actions, name) {
		return false, nil
	}
	last := a.computer.ReadResult(name).Run
	if a.computer.StartTask(name) != nil {
		return false, nil
	}
	shown := 0
	for deadline := time.Now().Add(taskLimit); time.Now().Before(deadline); time.Sleep(taskInterval) {
		result := a.computer.ReadResult(name)
		if result.Run <= last {
			continue
		}
		for ; shown < len(result.Messages); shown++ {
			saved := result.Messages[shown]
			text := func(lang i18n.Lang) string { return saved.Texts[lang] }
			if saved.Error {
				a.view.fail(text)
			} else {
				a.view.show(text)
			}
		}
		if !result.Done {
			continue
		}
		if result.ExitCode != exitOK {
			return true, errReported
		}
		return true, nil
	}
	return true, errTaskSilent
}

// inTask is the other side of asTask.
func inTask(name string) func(*app) error {
	return func(a *app) error {
		r := &recorder{computer: a.computer, task: name}
		r.result.Run = a.computer.ReadResult(name).Run + 1
		r.save()
		task := *a
		task.view = r
		r.result.ExitCode = task.finish(privileged(name)(&task, nil))
		r.result.Done = true
		r.save()
		return r.err
	}
}

// recorder is the view of a task. Nobody can answer its questions.
type recorder struct {
	computer computer
	task     string
	result   store.Result
	err      error
}

func (r *recorder) show(m message) { r.add(m, false) }
func (r *recorder) note(m message) { r.add(m, false) }
func (r *recorder) fail(m message) { r.add(m, true) }

func (r *recorder) close() {}

func (r *recorder) ask(message) (bool, error) {
	return false, errors.New("a scheduled task cannot ask questions")
}

func (r *recorder) add(m message, isError bool) {
	texts := map[i18n.Lang]string{}
	for _, lang := range i18n.Languages {
		texts[lang] = m(lang)
	}
	r.result.Messages = append(r.result.Messages, store.Message{Error: isError, Texts: texts})
	r.save()
}

func (r *recorder) save() { r.err = errors.Join(r.err, r.computer.WriteResult(r.task, r.result)) }
