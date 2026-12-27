package tray

import (
	"os"
	"os/exec"
	"testing"
	"time"
)

const helper = "WIRECORD_TEST_TRAY"

// TestMain is also the program of the other processes in the test.
func TestMain(m *testing.M) {
	if os.Getenv(helper) == "" {
		os.Exit(m.Run())
	}
	events := make(chan Event, 1)
	first, err := Claim(events)
	if err != nil {
		os.Exit(3)
	}
	if !first {
		os.Exit(2)
	}
	for event := range events {
		if event == Opened {
			_ = os.WriteFile(os.Getenv(helper), nil, 0o600)
		}
		if event == Quit {
			os.Exit(0)
		}
	}
}

func startHelper(t *testing.T, opened string) *exec.Cmd {
	t.Helper()
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	command := exec.Command(program)
	command.Env = append(os.Environ(), helper+"="+opened)
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = command.Process.Kill() })
	return command
}

func waitFor(t *testing.T, what string, done func() bool) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); !done(); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal(what)
		}
	}
}

func TestOnlyOneTray(t *testing.T) {
	if running() {
		t.Skip("wirecord's icon is shown on this computer")
	}
	if wasOpen, err := CloseRunning(); wasOpen || err != nil {
		t.Fatalf("without an app: %t, %v", wasOpen, err)
	}
	opened := t.TempDir() + `\opened`
	first := startHelper(t, opened)
	waitFor(t, "the first process did not start", running)

	second := startHelper(t, opened)
	if err := second.Wait(); second.ProcessState.ExitCode() != 2 {
		t.Errorf("the second process: %v", err)
	}
	waitFor(t, "the first process was not told", func() bool { _, err := os.Stat(opened); return err == nil })

	if wasOpen, err := CloseRunning(); !wasOpen || err != nil {
		t.Errorf("close: %t, %v", wasOpen, err)
	}
	if err := first.Wait(); err != nil {
		t.Errorf("the first process: %v", err)
	}

	killed := startHelper(t, opened)
	waitFor(t, "the third process did not start", running)
	_ = killed.Process.Kill()
	_ = killed.Wait()
	if running() {
		t.Error("a killed process still counts")
	}
}
