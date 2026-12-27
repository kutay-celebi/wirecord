package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"slices"
	"testing"

	"wirecord/internal/i18n"
)

// listView writes down what it is told.
type listView struct {
	said   []string
	answer bool
}

func (v *listView) add(kind, text string) { v.said = append(v.said, kind+" "+text) }

func (v *listView) step(number, total int, name i18n.Key) {
	v.add("step", fmt.Sprintf("%d/%d %s", number, total, name))
}
func (v *listView) show(m message) { v.add("show", m("")) }
func (v *listView) note(m message) { v.add("note", m("")) }
func (v *listView) done(m message) { v.add("done", m("")) }
func (v *listView) fail(m message) { v.add("fail", m("")) }
func (v *listView) close()         {}
func (v *listView) ask(m message) (bool, error) {
	v.add("ask", m(""))
	return v.answer, nil
}

func TestRelay(t *testing.T) {
	said := func(text string) message { return func(i18n.Lang) string { return text } }
	for _, answer := range []bool{true, false} {
		v := &listView{answer: answer}
		err := relayTo(v, func(in io.Reader, out io.Writer) (int, error) {
			r := newRemoteView(i18n.Turkish, bufio.NewReader(in), out)
			r.step(1, 5, i18n.StepFiles)
			r.show(said("Çok\nsatırlı"))
			r.note(said("note"))
			if got, err := r.ask(said("question")); got != answer || err != nil {
				t.Errorf("answer %t, %v", got, err)
			}
			r.done(said("done"))
			return exitOK, nil
		})
		want := []string{"step 1/5 " + string(i18n.StepFiles), "show Çok\nsatırlı", "note note", "ask question", "done done"}
		if err != nil || !slices.Equal(v.said, want) {
			t.Errorf("%v, said %q", err, v.said)
		}
	}
}

func TestRelayEnds(t *testing.T) {
	broken := errors.New("broken")
	fail := func(out io.Writer) {
		newRemoteView(i18n.English, nil, out).fail(func(i18n.Lang) string { return "why" })
	}
	var ended *endedError
	if err := relayTo(&listView{}, func(io.Reader, io.Writer) (int, error) { return 0, broken }); !errors.Is(err, broken) {
		t.Errorf("not started: %v", err)
	}
	if err := relayTo(&listView{}, func(io.Reader, io.Writer) (int, error) { return 3, nil }); !errors.As(err, &ended) || ended.code != 3 {
		t.Errorf("without a reason: %v", err)
	}
	v := &listView{}
	if err := relayTo(v, func(_ io.Reader, out io.Writer) (int, error) { fail(out); return exitFailure, nil }); !errors.Is(err, errReported) || len(v.said) != 1 {
		t.Errorf("with a reason: %v, said %q", err, v.said)
	}
	// Output that is no report must not block the process.
	if err := relayTo(&listView{}, func(_ io.Reader, out io.Writer) (int, error) {
		for range 10 {
			fmt.Fprintln(out, "panic: something")
		}
		return 2, nil
	}); !errors.As(err, &ended) {
		t.Errorf("wrong output: %v", err)
	}
	// Without the first process every question is a no.
	r := newRemoteView(i18n.English, input(""), io.Discard)
	if yes, err := r.ask(func(i18n.Lang) string { return "?" }); yes || err != nil {
		t.Errorf("answer %t, %v", yes, err)
	}
}
