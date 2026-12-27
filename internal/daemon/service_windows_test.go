package daemon

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"

	"wirecord/internal/wintest"
)

const otherUser = "S-1-5-21-1-2-3-1001"

// TestMain lets the test program stand in for the installed wirecord. The file
// next to it says who may send commands.
func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == Command {
		service := Service{
			User: func() (string, error) {
				program, err := os.Executable()
				if err != nil {
					return "", err
				}
				data, err := os.ReadFile(filepath.Join(filepath.Dir(program), "user"))
				return string(data), err
			},
			Handle: func(conn io.ReadWriteCloser) { Answer(conn, echo) },
			Watch:  func(ctx context.Context, _ <-chan struct{}) { <-ctx.Done() },
		}
		if service.Run() != nil {
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func echo(command, lang string, show Show) int {
	show(command+" "+lang+" ağ", false)
	return 5
}

func thisUser(t *testing.T) string {
	t.Helper()
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	return user.User.Sid.String()
}

func needsAdministrator(t *testing.T) {
	t.Helper()
	if !windows.GetCurrentProcessToken().IsElevated() {
		t.Skip("needs an administrator terminal")
	}
}

func testPipe(t *testing.T) string {
	return fmt.Sprintf(`\\.\pipe\wirecord-test-%d-%s`, os.Getpid(), t.Name())
}

// startServer answers on a pipe until the test ends.
func startServer(t *testing.T, path, user string) {
	t.Helper()
	l, err := listen(path, user)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan error, 1)
	go func() { stopped <- l.serve(ctx, func(conn io.ReadWriteCloser) { Answer(conn, echo) }) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-stopped:
			if !errors.Is(err, context.Canceled) {
				t.Error(err)
			}
		case <-time.After(5 * time.Second):
			t.Error("the server did not stop")
		}
	})
}

func ask(conn io.ReadWriteCloser) error {
	var said string
	code, err := Call(conn, 10*time.Second, "up", "tr", func(text string, _ bool) { said += text })
	if err == nil && (code != 5 || said != "up tr ağ") {
		err = fmt.Errorf("code %d, said %q", code, said)
	}
	return err
}

func TestPipe(t *testing.T) {
	needsAdministrator(t)
	path := testPipe(t)
	startServer(t, path, thisUser(t))
	idle, err := dial(path, uint32(os.Getpid())) // A client that sends nothing.
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = idle.Close() }()
	var clients sync.WaitGroup
	for range 3 * maxClients {
		clients.Go(func() {
			for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
				conn, err := dial(path, uint32(os.Getpid()))
				if err == nil {
					err = ask(conn)
				} else if errors.Is(err, windows.ERROR_PIPE_BUSY) && time.Now().Before(deadline) {
					continue
				}
				if err != nil {
					t.Error(err)
				}
				return
			}
		})
	}
	clients.Wait()
}

func TestPipeOfTheUser(t *testing.T) {
	needsAdministrator(t)
	path := testPipe(t)
	startServer(t, path, thisUser(t))
	wintest.AsStandardUser(t, func() {
		conn, err := dial(path, uint32(os.Getpid()))
		if err != nil {
			t.Fatal(err)
		}
		if err := ask(conn); err != nil {
			t.Error(err)
		}
		// The user must not be able to answer other clients of the service.
		l, err := listen(testPipe(t)+"-own", thisUser(t))
		if err != nil {
			t.Fatal(err)
		}
		_ = windows.CloseHandle(l.next)
		l.path = path
		if pipe, err := l.create(0); !errors.Is(err, windows.ERROR_ACCESS_DENIED) {
			t.Errorf("the user could add an instance: %d, %v", pipe, err)
		}
	})
}

func TestPipeOfAnotherUser(t *testing.T) {
	needsAdministrator(t)
	path := testPipe(t)
	startServer(t, path, otherUser)
	wintest.AsStandardUser(t, func() {
		if _, err := dial(path, uint32(os.Getpid())); !errors.Is(err, windows.ERROR_ACCESS_DENIED) {
			t.Errorf("err = %v", err)
		}
	})
}

func TestTakenName(t *testing.T) {
	path := testPipe(t)
	l, err := listen(path, thisUser(t))
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(l.next)
	if _, err := listen(path, thisUser(t)); err == nil {
		t.Error("the service would share the name with another program")
	}
	if _, err := dial(path, uint32(os.Getpid())+4); !errors.Is(err, errOtherServer) {
		t.Errorf("err = %v", err)
	}
}

func TestListenChecksTheUser(t *testing.T) {
	for _, user := range []string{"", "WD", "S-1-5-21-1)(A;;GA;;;WD"} {
		if l, err := listen(testPipe(t), user); err == nil {
			_ = windows.CloseHandle(l.next)
			t.Errorf("%q was accepted", user)
		}
	}
}

// TestService installs the real service for a moment.
func TestService(t *testing.T) {
	needsAdministrator(t)
	if _, found, err := query(); found || err != nil {
		t.Skipf("wirecord is installed (%v)", err)
	}
	dir := filepath.Join(os.Getenv("ProgramData"), "wirecord-service-test")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	write := func(name string, data []byte) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	write("user", []byte(thisUser(t)))
	t.Cleanup(func() {
		if err := Remove(); err != nil {
			t.Error(err)
		}
		if _, found, err := query(); found || err != nil {
			t.Errorf("the service is left, %v", err)
		}
	})

	for _, name := range []string{"first ü.exe", "second.exe"} { // The second one replaces the first.
		program := write(name, data)
		if _, err := Stop(); err != nil {
			t.Fatal(err)
		}
		if err := Install(program); err != nil {
			t.Fatal(err)
		}
		if err := Install(program); err != nil {
			t.Fatalf("install again while it runs: %v", err)
		}
		config := readConfig(t)
		if !strings.Contains(config.BinaryPathName, name) || config.StartType != mgr.StartAutomatic || config.Description != serviceDescription {
			t.Errorf("config %+v", config)
		}
		conn, err := Dial()
		if err != nil {
			t.Fatal(err)
		}
		if err := ask(conn); err != nil {
			t.Error(err)
		}
	}
	wintest.AsStandardUser(t, func() {
		if running, err := Running(); !running || err != nil {
			t.Errorf("running %t, %v", running, err)
		}
		conn, err := Dial()
		if err != nil {
			t.Fatal(err)
		}
		if err := ask(conn); err != nil {
			t.Error(err)
		}
		for name, access := range map[string]uint32{"change": windows.SERVICE_CHANGE_CONFIG, "stop": windows.SERVICE_STOP, "delete": windows.DELETE,
			"permissions": windows.WRITE_DAC} {
			if service, err := open(access); !errors.Is(err, windows.ERROR_ACCESS_DENIED) {
				t.Errorf("%s: %v, %v", name, service, err)
			}
		}
	})

	before, _, err := query()
	if err != nil {
		t.Fatal(err)
	}
	process, err := windows.OpenProcess(windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, before.ProcessId)
	if err != nil {
		t.Fatal(err)
	}
	if err = windows.TerminateProcess(process, 1); err == nil {
		_, err = windows.WaitForSingleObject(process, 5000)
	}
	_ = windows.CloseHandle(process)
	if err != nil {
		t.Fatal(err)
	}
	// Dial waits until Windows has started the service again.
	begin := time.Now()
	conn, err := Dial()
	if err != nil {
		t.Fatal(err)
	}
	if err := ask(conn); err != nil {
		t.Error(err)
	}
	if after, _, err := query(); err != nil || after.ProcessId == before.ProcessId {
		t.Errorf("process %d again, %v", after.ProcessId, err)
	}
	t.Logf("back after %s", time.Since(begin).Round(100*time.Millisecond))
	if wasRunning, err := Stop(); !wasRunning || err != nil {
		t.Errorf("was running %t, %v", wasRunning, err)
	}
	if err := os.Remove(filepath.Join(dir, "second.exe")); err != nil {
		t.Errorf("the program is still in use: %v", err)
	}
}

func readConfig(t *testing.T) mgr.Config {
	t.Helper()
	service, err := open(windows.SERVICE_QUERY_CONFIG)
	if err != nil {
		t.Fatal(err)
	}
	defer service.Close()
	config, err := service.Config()
	if err != nil {
		t.Fatal(err)
	}
	return config
}

func TestExecute(t *testing.T) {
	if _, found, err := query(); found || err != nil {
		t.Skipf("wirecord is installed (%v)", err)
	}
	start := func(user string) (chan svc.ChangeRequest, chan svc.Status, chan uint32, *atomic.Int32) {
		requests, status, exit := make(chan svc.ChangeRequest), make(chan svc.Status, 8), make(chan uint32, 1)
		var changes atomic.Int32
		service := Service{
			User:   func() (string, error) { return user, nil },
			Handle: func(conn io.ReadWriteCloser) { Answer(conn, echo) },
			Watch: func(ctx context.Context, changed <-chan struct{}) {
				for {
					select {
					case <-changed:
						changes.Add(1)
					case <-ctx.Done():
						return
					}
				}
			},
		}
		go func() {
			_, code := handler{service}.Execute(nil, requests, status)
			exit <- code
		}()
		return requests, status, exit, &changes
	}

	requests, status, exit, changes := start(thisUser(t))
	if got := []svc.State{(<-status).State, (<-status).State}; got[0] != svc.StartPending || got[1] != svc.Running {
		t.Fatalf("states %v", got)
	}
	// While the name is taken the service must not run.
	if _, _, second, _ := start(thisUser(t)); <-second != exitNoPipe {
		t.Error("the service shared its name")
	}
	const suspended = 4
	requests <- svc.ChangeRequest{Cmd: svc.PowerEvent, EventType: suspended}
	requests <- svc.ChangeRequest{Cmd: svc.PowerEvent, EventType: resumed}
	time.Sleep(100 * time.Millisecond)
	if got := changes.Load(); got != 1 {
		t.Errorf("%d checks after waking up", got)
	}
	requests <- svc.ChangeRequest{Cmd: svc.Stop}
	if code := <-exit; code != 0 {
		t.Errorf("code %d", code)
	}
	if _, _, unknown, _ := start("nobody"); <-unknown != exitNoPipe {
		t.Error("the service ran without a user")
	}
}
