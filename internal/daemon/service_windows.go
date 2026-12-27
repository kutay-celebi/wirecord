package daemon

import (
	"context"
	"errors"
	"fmt"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const (
	serviceName        = "wirecord"
	serviceDescription = "Keeps other programs online while Cloudflare WARP cannot be reached, and starts or stops the Discord tunnel for its user."

	serviceTimeout     = 30 * time.Second
	pollInterval       = 100 * time.Millisecond
	restartDelay       = 5 * time.Second
	restartResetPeriod = 24 * 60 * 60 // seconds

	// Windows sends this when the computer has woken up.
	resumed = 0x12

	// Windows shows these codes when the service stops by itself.
	exitNoUser = 1
	exitNoPipe = 2
)

// Run is the main function of the service process.
func (s Service) Run() error { return svc.Run(serviceName, handler{s}) }

type handler struct{ Service }

// Execute does not wait for a running command when the service stops. setup and
// remove hold wirecord's lock then, so no command is changing anything.
func (h handler) Execute(_ []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (specific bool, exitCode uint32) {
	status <- svc.Status{State: svc.StartPending}
	user, err := h.User()
	if err != nil {
		return true, exitNoUser
	}
	pipe, err := listen(pipePath, user)
	if err != nil {
		return true, exitNoPipe
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	failed := make(chan struct{})
	go func() {
		defer close(failed)
		_ = pipe.serve(ctx, h.Handle)
	}()
	changed := make(chan struct{}, 1)
	notify := func() {
		select {
		case changed <- struct{}{}:
		default:
		}
	}
	// Without the notification the check every two minutes is still there.
	stopNotifying, _ := onNetworkConnected(notify)
	defer stopNotifying()
	go h.Watch(ctx, changed)

	status <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown | svc.AcceptPowerEvent}
	for {
		select {
		case <-failed:
			return true, exitNoPipe
		case request := <-requests:
			switch request.Cmd {
			case svc.Interrogate:
				status <- request.CurrentStatus
			case svc.PowerEvent:
				if request.EventType == resumed {
					notify()
				}
			case svc.Stop, svc.Shutdown:
				status <- svc.Status{State: svc.StopPending}
				return false, 0
			}
		}
	}
}

// Install registers program as the service, or updates it, and starts it.
func Install(program string) error {
	manager, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("open the service manager: %w", err)
	}
	defer manager.Disconnect()
	config := mgr.Config{
		ServiceType:  windows.SERVICE_WIN32_OWN_PROCESS,
		StartType:    mgr.StartAutomatic,
		ErrorControl: mgr.ErrorNormal,
		DisplayName:  serviceName,
		Description:  serviceDescription,
	}
	service, err := manager.OpenService(serviceName)
	if err == nil {
		config.BinaryPathName = windows.ComposeCommandLine([]string{program, Command})
		err = service.UpdateConfig(config)
	} else if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		service, err = manager.CreateService(serviceName, program, config, Command)
	}
	if err != nil {
		return fmt.Errorf("install the wirecord service: %w", err)
	}
	defer service.Close()
	restart := mgr.RecoveryAction{Type: mgr.ServiceRestart, Delay: restartDelay}
	if err := errors.Join(
		service.SetRecoveryActions([]mgr.RecoveryAction{restart, restart, restart}, restartResetPeriod),
		service.SetRecoveryActionsOnNonCrashFailures(true),
	); err != nil {
		return fmt.Errorf("set the recovery of the wirecord service: %w", err)
	}
	return start(service)
}

// Start starts the installed service.
func Start() error {
	service, err := open(windows.SERVICE_START | windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return err
	}
	defer service.Close()
	return start(service)
}

func start(service *mgr.Service) error {
	if err := service.Start(); err != nil && !errors.Is(err, windows.ERROR_SERVICE_ALREADY_RUNNING) {
		return fmt.Errorf("start the wirecord service: %w", err)
	}
	return poll(func() (bool, error) {
		status, err := service.Query()
		if err == nil && status.State == svc.Stopped {
			err = fmt.Errorf("the wirecord service stopped with code %d", status.ServiceSpecificExitCode)
		}
		return status.State == svc.Running, err
	})
}

// Stop returns once the process has ended, so its program can be replaced.
func Stop() (wasRunning bool, err error) {
	service, err := open(windows.SERVICE_STOP | windows.SERVICE_QUERY_STATUS)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer service.Close()
	return stop(service)
}

func stop(service *mgr.Service) (wasRunning bool, err error) {
	status, err := service.Query()
	if err != nil || status.State == svc.Stopped {
		return false, err
	}
	process, err := windows.OpenProcess(windows.SYNCHRONIZE, false, status.ProcessId)
	if err != nil && !errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
		return true, fmt.Errorf("watch the wirecord service: %w", err)
	}
	if err == nil {
		defer windows.CloseHandle(process)
	}
	if _, err := service.Control(svc.Stop); err != nil && !errors.Is(err, windows.ERROR_SERVICE_NOT_ACTIVE) {
		return true, fmt.Errorf("stop the wirecord service: %w", err)
	}
	if process != 0 {
		event, err := windows.WaitForSingleObject(process, uint32(serviceTimeout.Milliseconds()))
		if err != nil {
			return true, err
		}
		if event != windows.WAIT_OBJECT_0 {
			return true, errLate
		}
	}
	return true, poll(func() (bool, error) {
		status, err := service.Query()
		return status.State == svc.Stopped, err
	})
}

// Remove also succeeds when there is no service.
func Remove() error {
	service, err := open(windows.SERVICE_STOP | windows.SERVICE_QUERY_STATUS | windows.DELETE)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err = stop(service); err == nil {
		err = service.Delete()
	}
	if err = errors.Join(err, service.Close()); err != nil {
		return fmt.Errorf("remove the wirecord service: %w", err)
	}
	// Windows deletes the service only after every program has closed it.
	return poll(func() (bool, error) {
		_, found, err := query()
		return !found, err
	})
}

// Running works without administrator rights.
func Running() (bool, error) {
	status, found, err := query()
	return found && status.State == svc.Running, err
}

func query() (status svc.Status, found bool, err error) {
	service, err := open(windows.SERVICE_QUERY_STATUS)
	if errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
		return status, false, nil
	}
	if err != nil {
		return status, false, err
	}
	defer service.Close()
	status, err = service.Query()
	return status, true, err
}

func open(access uint32) (*mgr.Service, error) {
	manager, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return nil, fmt.Errorf("open the service manager: %w", err)
	}
	defer windows.CloseServiceHandle(manager)
	name, err := windows.UTF16PtrFromString(serviceName)
	if err != nil {
		return nil, err
	}
	handle, err := windows.OpenService(manager, name, access)
	if err != nil {
		return nil, fmt.Errorf("open the wirecord service: %w", err)
	}
	return &mgr.Service{Name: serviceName, Handle: handle}, nil
}

var errLate = errors.New("the wirecord service did not react in time")

func poll(done func() (bool, error)) error {
	for deadline := time.Now().Add(serviceTimeout); ; time.Sleep(pollInterval) {
		if ok, err := done(); ok || err != nil {
			return err
		}
		if time.Now().After(deadline) {
			return errLate
		}
	}
}

var (
	wevtapi      = windows.NewLazySystemDLL("wevtapi.dll")
	evtSubscribe = wevtapi.NewProc("EvtSubscribe")
	evtClose     = wevtapi.NewProc("EvtClose")
)

// onNetworkConnected calls notify whenever Windows logs that a network was
// connected. That happens once for each connection, unlike changes of addresses.
func onNetworkConnected(notify func()) (stop func(), err error) {
	stop = func() {}
	if err := evtSubscribe.Find(); err != nil {
		return stop, err
	}
	channel, err := windows.UTF16PtrFromString("Microsoft-Windows-NetworkProfile/Operational")
	if err != nil {
		return stop, err
	}
	query, err := windows.UTF16PtrFromString("*[System[EventID=10000]]")
	if err != nil {
		return stop, err
	}
	const futureEvents, deliver = 1, 1
	callback := windows.NewCallback(func(action, _, _ uintptr) uintptr {
		if action == deliver {
			notify()
		}
		return 0
	})
	subscription, _, err := evtSubscribe.Call(0, 0, uintptr(unsafe.Pointer(channel)), uintptr(unsafe.Pointer(query)), 0, 0, callback, futureEvents)
	if subscription == 0 {
		return stop, fmt.Errorf("watch for new networks: %w", err)
	}
	return func() { _, _, _ = evtClose.Call(subscription) }, nil
}
