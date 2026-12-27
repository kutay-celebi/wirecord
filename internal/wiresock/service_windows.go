package wiresock

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const (
	commandTimeout = 30 * time.Second
	serviceTimeout = 30 * time.Second
	// The process stays for about two seconds after the service reports that
	// it stopped, and a service started in that time fails.
	processTimeout = 15 * time.Second
	pollInterval   = 100 * time.Millisecond

	restartDelay       = 5 * time.Second
	restartResetPeriod = 24 * 60 * 60 // seconds
)

// Inspect works without administrator rights.
func Inspect() (ServiceInfo, error) {
	service, err := openService(windows.SC_MANAGER_CONNECT, windows.SERVICE_QUERY_CONFIG|windows.SERVICE_QUERY_STATUS)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return ServiceInfo{}, nil
	}
	if err != nil {
		return ServiceInfo{}, err
	}
	defer service.Close()
	config, err := service.Config()
	if err != nil {
		return ServiceInfo{}, err
	}
	status, err := service.Query()
	if err != nil {
		return ServiceInfo{}, err
	}
	return ServiceInfo{
		Exists:  true,
		Running: status.State != svc.Stopped,
		Command: config.BinaryPathName,
		PID:     status.ProcessId,
	}, nil
}

// InstallService replaces the service with one that runs config and, if
// automatic, starts with Windows. It does not start it. Call Claim first.
func InstallService(client Client, config string, automatic bool) error {
	if err := RemoveService(); err != nil {
		return err
	}
	// The network lock would block the internet of every program when the
	// tunnel drops.
	if _, err := run(commandTimeout, client.Path, "install", "-start-type", strconv.Itoa(int(startType(automatic))), "-config", config,
		"-log-level", "error", "-network-lock", "disabled"); err != nil {
		return fmt.Errorf("install the WireSock service: %w", err)
	}
	service, err := openService(windows.SC_MANAGER_CONNECT, windows.SERVICE_ALL_ACCESS)
	if err != nil {
		return err
	}
	defer service.Close()
	restart := mgr.RecoveryAction{Type: mgr.ServiceRestart, Delay: restartDelay}
	if err := service.SetRecoveryActions([]mgr.RecoveryAction{restart, restart, restart}, restartResetPeriod); err != nil {
		return fmt.Errorf("set service recovery: %w", err)
	}
	if err := service.SetRecoveryActionsOnNonCrashFailures(true); err != nil {
		return fmt.Errorf("set service recovery: %w", err)
	}
	return nil
}

// SetAutomaticStart changes whether the service starts with Windows. It neither
// starts nor stops it.
func SetAutomaticStart(on bool) error {
	service, err := openService(windows.SC_MANAGER_CONNECT, windows.SERVICE_CHANGE_CONFIG)
	if err != nil {
		return err
	}
	defer service.Close()
	if err := windows.ChangeServiceConfig(service.Handle, windows.SERVICE_NO_CHANGE, startType(on),
		windows.SERVICE_NO_CHANGE, nil, nil, nil, nil, nil, nil, nil); err != nil {
		return fmt.Errorf("change how the WireSock service starts: %w", err)
	}
	return nil
}

func startType(automatic bool) uint32 {
	if automatic {
		return windows.SERVICE_AUTO_START
	}
	return windows.SERVICE_DEMAND_START
}

// StartService returns once the service runs. That does not mean the tunnel is
// connected.
func StartService() error {
	service, err := openService(windows.SC_MANAGER_CONNECT, windows.SERVICE_START|windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return err
	}
	defer service.Close()
	status, err := service.Query()
	if err != nil {
		return err
	}
	if status.State == svc.Running {
		return nil
	}
	if status.State == svc.Stopped {
		if err := waitForClients(); err != nil {
			return err
		}
		if err := service.Start(); err != nil && !errors.Is(err, windows.ERROR_SERVICE_ALREADY_RUNNING) {
			return &StartError{Err: err}
		}
	}
	return waitForState(service, svc.Running)
}

// StopService returns once the service and its process are gone, so the service
// can be started again right away.
func StopService() error {
	service, err := openService(windows.SC_MANAGER_CONNECT, windows.SERVICE_STOP|windows.SERVICE_QUERY_STATUS)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return nil
	}
	if err != nil {
		return err
	}
	defer service.Close()
	return stop(service)
}

// RemoveService stops and deletes the service, whoever installed it.
func RemoveService() error {
	service, err := openService(windows.SC_MANAGER_CONNECT, windows.SERVICE_STOP|windows.SERVICE_QUERY_STATUS|windows.DELETE)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return nil
	}
	if err != nil {
		return err
	}
	err = stop(service)
	if err == nil {
		err = service.Delete()
	}
	if err = errors.Join(err, service.Close()); err != nil {
		return fmt.Errorf("remove the WireSock service: %w", err)
	}
	// Windows deletes the service only after every program has closed it.
	return poll(serviceTimeout, errors.New("Windows has not removed the WireSock service yet"), func() (bool, error) {
		info, err := Inspect()
		return !info.Exists, err
	})
}

func openService(managerAccess, serviceAccess uint32) (*mgr.Service, error) {
	manager, err := windows.OpenSCManager(nil, nil, managerAccess)
	if err != nil {
		return nil, fmt.Errorf("open the service manager: %w", err)
	}
	defer windows.CloseServiceHandle(manager)
	name, err := windows.UTF16PtrFromString(ServiceName)
	if err != nil {
		return nil, err
	}
	handle, err := windows.OpenService(manager, name, serviceAccess)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", ServiceName, err)
	}
	return &mgr.Service{Name: ServiceName, Handle: handle}, nil
}

func stop(service *mgr.Service) error {
	status, err := service.Query()
	if err != nil {
		return err
	}
	if status.State != svc.Stopped {
		if status.State != svc.StopPending {
			if _, err := service.Control(svc.Stop); err != nil && !errors.Is(err, windows.ERROR_SERVICE_NOT_ACTIVE) {
				return fmt.Errorf("stop the WireSock service: %w", err)
			}
		}
		if err := waitForState(service, svc.Stopped); err != nil {
			return err
		}
	}
	return waitForProcess(status.ProcessId)
}

func waitForState(service *mgr.Service, want svc.State) error {
	return poll(serviceTimeout, errors.New("the WireSock service did not answer in time"), func() (bool, error) {
		status, err := service.Query()
		if err == nil && want == svc.Running && status.State == svc.Stopped {
			return false, &StartError{Err: fmt.Errorf("it stopped with code %d", status.Win32ExitCode)}
		}
		return status.State == want, err
	})
}

func waitForProcess(pid uint32) error {
	if pid == 0 {
		return nil
	}
	process, err := windows.OpenProcess(windows.SYNCHRONIZE, false, pid)
	if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
		return nil // It has already ended.
	}
	if err != nil {
		return fmt.Errorf("watch the WireSock process: %w", err)
	}
	defer windows.CloseHandle(process)
	event, err := windows.WaitForSingleObject(process, uint32(processTimeout.Milliseconds()))
	if err != nil {
		return err
	}
	if event != windows.WAIT_OBJECT_0 {
		return ErrBusy
	}
	return nil
}

// waitForClients waits for any client process, because the service may have
// been stopped by something other than wirecord a moment ago.
func waitForClients() error {
	return poll(processTimeout, ErrBusy, func() (bool, error) {
		running, err := clientRunning()
		return !running, err
	})
}

func clientRunning() (bool, error) {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false, err
	}
	defer windows.CloseHandle(snapshot)
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		if strings.EqualFold(windows.UTF16ToString(entry.ExeFile[:]), "wiresock-client.exe") {
			return true, nil
		}
	}
	if errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return false, nil
	}
	return false, err
}

func poll(timeout time.Duration, late error, done func() (bool, error)) error {
	deadline := time.Now().Add(timeout)
	for {
		if ok, err := done(); ok || err != nil {
			return err
		}
		if time.Now().After(deadline) {
			return late
		}
		time.Sleep(pollInterval)
	}
}
