package wiresock

import (
	"errors"
	"os"
	"testing"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc/mgr"
)

// These tests change the computer. They run only when WIRECORD_REAL_TEST is
// set, in an administrator terminal, on a computer without a WireSock service.
func requireRealTest(t *testing.T) {
	t.Helper()
	if os.Getenv("WIRECORD_REAL_TEST") == "" {
		t.Skip("set WIRECORD_REAL_TEST to change this computer")
	}
}

func TestWingetRunsFromItsPackage(t *testing.T) {
	path, err := wingetPath()
	if errors.Is(err, ErrWingetMissing) {
		t.Skip("winget is not installed")
	}
	if err != nil {
		t.Fatal(err)
	}
	version, err := run(commandTimeout, path, "--version")
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	t.Logf("%s %s", path, version)
}

func TestReal1Install(t *testing.T) {
	requireRealTest(t)
	client, installed, err := Ensure(Windows{}, func() (bool, error) { return true, nil }, func(stage Stage) { t.Logf("stage %d", stage) })
	t.Logf("client = %+v, installed now = %t", client, installed)
	if err != nil {
		t.Fatal(err)
	}
	if _, installed, err := Ensure(Windows{}, func() (bool, error) { t.Error("asked again"); return false, nil }, nil); installed || err != nil {
		t.Errorf("second call: installed = %t, err = %v", installed, err)
	}
}

func TestReal2App(t *testing.T) {
	requireRealTest(t)
	state := Windows{}.State()
	t.Logf("app state = %d", state)
	if state != AppConnected {
		t.Skip("the app is not connected")
	}
	if _, err := ReleaseApp(Windows{}, func(AppState) (bool, error) { return false, nil }); !errors.Is(err, ErrAppKept) {
		t.Errorf("declined: %v", err)
	}
	if state := (Windows{}).State(); state != AppConnected {
		t.Errorf("state after declining = %d, want connected", state)
	}
	if released, err := ReleaseApp(Windows{}, func(AppState) (bool, error) { return true, nil }); !released || err != nil {
		t.Errorf("accepted: released = %t, err = %v", released, err)
	}
	if state := (Windows{}).State(); state != AppDisconnected {
		t.Errorf("state after accepting = %d, want disconnected", state)
	}
}

func TestReal3Service(t *testing.T) {
	requireRealTest(t)
	config := os.Getenv("WIRECORD_REAL_TEST")
	client, found, err := Windows{}.Find()
	if err != nil || !found {
		t.Fatalf("client found = %t, %v", found, err)
	}
	if info, err := Inspect(); err != nil || info.Exists {
		t.Fatalf("a WireSock service already exists: %+v, %v", info, err)
	}
	defer func() {
		if err := errors.Join(RemoveService(), RemoveService()); err != nil {
			t.Errorf("remove: %v", err)
		}
		if info, err := Inspect(); err != nil || info.Exists {
			t.Errorf("after remove: %+v, %v", info, err)
		}
	}()

	for range 2 {
		if err := InstallService(client, config, true); err != nil {
			t.Fatal(err)
		}
		if err := StartService(); err != nil {
			t.Fatal(err)
		}
	}
	first := inspect(t)
	if !first.Running || !first.Uses(config) {
		t.Fatalf("service = %+v", first)
	}
	checkSettings(t)

	process, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, first.PID)
	if err != nil {
		t.Fatal(err)
	}
	killed := time.Now()
	if err := errors.Join(windows.TerminateProcess(process, 1), windows.CloseHandle(process)); err != nil {
		t.Fatal(err)
	}
	var second ServiceInfo
	for time.Since(killed) < 20*time.Second {
		if second = inspect(t); second.Running && second.PID != first.PID {
			break
		}
		time.Sleep(pollInterval)
	}
	if !second.Running || second.PID == first.PID {
		t.Fatalf("the service did not come back: %+v", second)
	}
	t.Logf("came back %.1fs after it was killed", time.Since(killed).Seconds())

	for range 2 {
		started := time.Now()
		if err := errors.Join(StopService(), StartService()); err != nil {
			t.Fatalf("restart: %v", err)
		}
		t.Logf("restarted in %.1fs", time.Since(started).Seconds())
	}
	if err := errors.Join(StartService(), StopService(), StopService()); err != nil {
		t.Fatalf("repeated start and stop: %v", err)
	}
	time.Sleep(restartDelay + 2*time.Second)
	if info := inspect(t); info.Running {
		t.Error("the service came back after a normal stop")
	}
}

func inspect(t *testing.T) ServiceInfo {
	t.Helper()
	info, err := Inspect()
	if err != nil {
		t.Fatal(err)
	}
	return info
}

func checkSettings(t *testing.T) {
	t.Helper()
	manager, err := mgr.Connect()
	if err != nil {
		t.Fatal(err)
	}
	defer manager.Disconnect()
	names, err := manager.ListServices()
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, name := range names {
		if name == ServiceName {
			count++
		}
	}
	service, err := manager.OpenService(ServiceName)
	if err != nil {
		t.Fatal(err)
	}
	defer service.Close()
	settings, err := service.Config()
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 || settings.StartType != mgr.StartAutomatic || settings.ServiceStartName != "LocalSystem" {
		t.Errorf("%d services, start type %d, account %s", count, settings.StartType, settings.ServiceStartName)
	}
}
