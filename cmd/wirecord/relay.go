package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"wirecord/internal/i18n"
)

// endedError means that the process with administrator rights failed without
// saying why.
type endedError struct{ code int }

func (e *endedError) Error() string {
	return fmt.Sprintf("the elevated process ended with code %d", e.code)
}

// report is what the process with administrator rights sends for every call of
// its view, one JSON object per line.
type report struct {
	Kind   string   `json:"kind"`
	Text   string   `json:"text,omitempty"`
	Step   i18n.Key `json:"step,omitempty"`
	Number int      `json:"number,omitempty"`
	Total  int      `json:"total,omitempty"`
}

const (
	reportStep = "step"
	reportShow = "show"
	reportNote = "note"
	reportDone = "done"
	reportFail = "fail"
	reportAsk  = "ask"
)

// remoteView lets another process show everything.
type remoteView struct {
	lang i18n.Lang
	in   *bufio.Reader
	out  *json.Encoder
}

func newRemoteView(lang i18n.Lang, in *bufio.Reader, out io.Writer) *remoteView {
	return &remoteView{lang, in, json.NewEncoder(out)}
}

func (r *remoteView) step(number, total int, name i18n.Key) {
	_ = r.out.Encode(report{Kind: reportStep, Step: name, Number: number, Total: total})
}

// send ignores errors: without the other process there is nobody to tell.
func (r *remoteView) send(kind string, m message) {
	_ = r.out.Encode(report{Kind: kind, Text: m(r.lang)})
}

func (r *remoteView) show(m message) { r.send(reportShow, m) }
func (r *remoteView) fail(m message) { r.send(reportFail, m) }
func (r *remoteView) close()         {}

func (r *remoteView) note(m message) {
	r.send(reportNote, m)
	_, _ = r.answer()
}

func (r *remoteView) done(m message) {
	r.send(reportDone, m)
	_, _ = r.answer()
}

func (r *remoteView) ask(question message) (bool, error) {
	r.send(reportAsk, question)
	return r.answer()
}

// answer waits until the user has seen a message. No answer is a no.
func (r *remoteView) answer() (yes bool, err error) {
	line, err := r.in.ReadBytes('\n')
	if errors.Is(err, io.EOF) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	err = json.Unmarshal(line, &yes)
	return yes, err
}

// relayTo runs a process that uses remoteView and shows what it sends in v.
func relayTo(v view, run func(in io.Reader, out io.Writer) (exitCode int, err error)) error {
	answers, answer := io.Pipe()
	reports, out := io.Pipe()
	failed := make(chan bool)
	go func() {
		// Without the answers the process would wait forever.
		defer func() { _ = answer.Close() }()
		failed <- showReports(v, reports, answer)
	}()
	code, err := run(answers, out)
	_ = answers.Close() // Nobody reads another answer.
	_ = out.Close()
	reported := <-failed
	switch {
	case err != nil:
		return err
	case code == exitOK:
		return nil
	case reported:
		return errReported
	}
	return &endedError{code}
}

func showReports(v view, reports *io.PipeReader, answer io.Writer) (failed bool) {
	decoder := json.NewDecoder(reports)
	for {
		var r report
		if err := decoder.Decode(&r); err != nil {
			// The process must not get stuck on a report that nobody reads.
			_ = reports.Close()
			return failed
		}
		said := func(i18n.Lang) string { return r.Text }
		yes, reply := true, true
		switch r.Kind {
		case reportStep:
			v.step(r.Number, r.Total, r.Step)
			reply = false
		case reportShow:
			v.show(said)
			reply = false
		case reportFail:
			v.fail(said)
			failed, reply = true, false
		case reportNote:
			v.note(said)
		case reportDone:
			v.done(said)
		case reportAsk:
			var err error
			yes, err = v.ask(said)
			yes = yes && err == nil
		}
		if reply {
			_, _ = fmt.Fprintln(answer, yes)
		}
	}
}
