package wiresock

import (
	"errors"
	"os"
	"os/exec"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const (
	appServiceName    = "WireSockConnectService"
	disconnectTimeout = 15 * time.Second
)

// State works without administrator rights.
func (Windows) State() AppState {
	path, err := programFile(`command-line\wiresock-connect-cli.exe`)
	if err != nil {
		return AppUnknown
	}
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return AppAbsent
	}
	if running, err := appServiceRunning(); err != nil {
		return AppUnknown
	} else if !running {
		return AppDisconnected
	}
	list, err := run(commandTimeout, path, "list")
	if err != nil {
		return AppUnknown
	}
	status, err := run(commandTimeout, path, "status")
	if err != nil {
		return AppUnknown
	}
	return readAppState(list, status)
}

func (w Windows) Disconnect() error {
	path, err := programFile(`command-line\wiresock-connect-cli.exe`)
	if err != nil {
		return err
	}
	// The command returns 2 even when it succeeds.
	var exit *exec.ExitError
	if _, err := run(commandTimeout, path, "disconnect"); err != nil && !errors.As(err, &exit) {
		return err
	}
	return poll(disconnectTimeout, ErrAppConnected, func() (bool, error) {
		return w.State() != AppConnected, nil
	})
}

func appServiceRunning() (bool, error) {
	manager, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return false, err
	}
	defer windows.CloseServiceHandle(manager)
	name, err := windows.UTF16PtrFromString(appServiceName)
	if err != nil {
		return false, err
	}
	handle, err := windows.OpenService(manager, name, windows.SERVICE_QUERY_STATUS)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	service := mgr.Service{Name: appServiceName, Handle: handle}
	defer service.Close()
	status, err := service.Query()
	return status.State != svc.Stopped, err
}
