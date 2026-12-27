package elevate

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// TestMain lets the test program stand in for the elevated wirecord.
func TestMain(m *testing.M) {
	if len(os.Args) > 2 && os.Args[1] == Command {
		os.Exit(child(os.Args[2], os.Args[3:]))
	}
	os.Exit(m.Run())
}

func child(channel string, args []string) int {
	if args[0] == "crash" {
		return 9
	}
	in, out, errOut, err := Attach(channel)
	if err != nil {
		return 8
	}
	if args[0] == "no input" {
		return 4
	}
	if args[0] == "dialogue" {
		lines := bufio.NewReader(in)
		for i := range 3 {
			fmt.Fprintf(out, "question %d\n", i)
			if answer, _ := lines.ReadString('\n'); answer != fmt.Sprintf("answer %d\n", i) {
				return 7
			}
		}
		return 0
	}
	fmt.Fprintf(out, "Çağrı %q? ", args)
	lines := bufio.NewReader(in)
	answer, _ := lines.ReadString('\n')
	rest, _ := io.ReadAll(lines)
	fmt.Fprintf(errOut, "answer %q, then %q", answer, rest)
	fmt.Fprint(out, strings.Repeat("x", 3*bufferSize))
	return 3
}

// start runs the child with the rights of the test.
func start(t *testing.T) starter {
	return func(args []string) (windows.Handle, error) {
		program, err := os.Executable()
		if err != nil {
			return 0, err
		}
		command := exec.Command(program, args...)
		if err := command.Start(); err != nil {
			return 0, err
		}
		t.Cleanup(func() { _ = command.Wait() })
		return windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(command.Process.Pid))
	}
}

func TestServeKeepsTheTerminal(t *testing.T) {
	var out, errOut bytes.Buffer
	code, err := serve(start(t), []string{"a b", `"`}, strings.NewReader("evet\nmore"), &out, &errOut)
	if code != 3 || err != nil {
		t.Errorf("code %d, %v", code, err)
	}
	if want := `Çağrı ["a b" "\""]? ` + strings.Repeat("x", 3*bufferSize); out.String() != want {
		t.Errorf("out = %.60q (%d bytes)", &out, out.Len())
	}
	if want := `answer "evet\n", then "more"`; errOut.String() != want {
		t.Errorf("errOut = %q", &errOut)
	}
}

// The windows of the setup answer a question only after it has arrived.
func TestServeCarriesADialogue(t *testing.T) {
	in, answers := io.Pipe()
	questions, out := io.Pipe()
	go func() {
		lines := bufio.NewReader(questions)
		for i := range 3 {
			if question, _ := lines.ReadString('\n'); question != fmt.Sprintf("question %d\n", i) {
				t.Errorf("question %q", question)
			}
			fmt.Fprintf(answers, "answer %d\n", i)
		}
	}()
	if code, err := serve(start(t), []string{"dialogue"}, in, out, io.Discard); code != 0 || err != nil {
		t.Errorf("code %d, %v", code, err)
	}
}

func TestServeDoesNotWaitForUnusedInput(t *testing.T) {
	in, typing := io.Pipe() // Like a terminal, it has no end.
	defer func() { _ = typing.Close() }()
	if code, err := serve(start(t), []string{"no input"}, in, io.Discard, io.Discard); code != 4 || err != nil {
		t.Errorf("code %d, %v", code, err)
	}
}

func TestServeFailures(t *testing.T) {
	if _, err := serve(start(t), []string{"crash"}, strings.NewReader(""), io.Discard, io.Discard); err == nil {
		t.Error("a process that never connected was accepted")
	}
	declined := func([]string) (windows.Handle, error) { return 0, ErrDeclined }
	if _, err := serve(declined, nil, strings.NewReader(""), io.Discard, io.Discard); !errors.Is(err, ErrDeclined) {
		t.Errorf("err = %v, want ErrDeclined", err)
	}
	other := func(args []string) (windows.Handle, error) {
		if _, err := start(t)(args); err != nil {
			return 0, err
		}
		return windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, windows.GetCurrentProcessId())
	}
	if _, err := serve(other, []string{"x"}, strings.NewReader(""), io.Discard, io.Discard); err == nil {
		t.Error("another process was accepted")
	}
}

func TestAttachRejectsPaths(t *testing.T) {
	for _, name := range []string{"", `..\x`, `X\..\..\C:\x`, "a b"} {
		if _, _, _, err := Attach(name); err == nil {
			t.Errorf("%q was accepted", name)
		}
	}
}
