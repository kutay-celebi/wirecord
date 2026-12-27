package daemon

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
)

const (
	pipePath   = `\\.\pipe\wirecord`
	bufferSize = 4096
	maxClients = 8

	// The user may read and write, but not FILE_APPEND_DATA: on a pipe that is
	// the right to add an instance and answer other clients.
	clientAccess = windows.FILE_GENERIC_READ | windows.FILE_WRITE_DATA

	// dialLimit is longer than Windows waits before it restarts the service.
	dialLimit = 10 * time.Second
)

var (
	errNotInstalled = errors.New("the wirecord service is not installed")
	errOtherServer  = errors.New("another program answers in place of the wirecord service")
)

type listener struct {
	path     string
	security *windows.SECURITY_DESCRIPTOR
	next     windows.Handle
}

// listen fails when any program already has the name.
func listen(path, user string) (*listener, error) {
	// Windows also takes short names such as WD, which means everyone.
	sid, err := windows.StringToSid(user)
	if err != nil || sid.String() != user {
		return nil, errors.Join(fmt.Errorf("invalid user ID %q", user), err)
	}
	security, err := windows.SecurityDescriptorFromString(
		fmt.Sprintf("D:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;%#x;;;%s)", uint32(clientAccess), sid))
	if err != nil {
		return nil, err
	}
	l := &listener{path: path, security: security}
	l.next, err = l.create(windows.FILE_FLAG_FIRST_PIPE_INSTANCE)
	return l, err
}

func (l *listener) create(flags uint32) (windows.Handle, error) {
	name, err := windows.UTF16PtrFromString(l.path)
	if err != nil {
		return 0, err
	}
	attributes := windows.SecurityAttributes{SecurityDescriptor: l.security}
	attributes.Length = uint32(unsafe.Sizeof(attributes))
	pipe, err := windows.CreateNamedPipe(name, windows.PIPE_ACCESS_DUPLEX|windows.FILE_FLAG_OVERLAPPED|flags,
		windows.PIPE_TYPE_BYTE|windows.PIPE_REJECT_REMOTE_CLIENTS, maxClients+1, bufferSize, bufferSize, 0, &attributes)
	if err != nil {
		return 0, fmt.Errorf("create the channel of the wirecord service: %w", err)
	}
	return pipe, nil
}

// serve runs handle for each client until ctx ends. At least one instance of
// the pipe is open all the time, so no other program can take the name.
func (l *listener) serve(ctx context.Context, handle func(io.ReadWriteCloser)) error {
	stop, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(stop)
	defer context.AfterFunc(ctx, func() { _ = windows.SetEvent(stop) })()
	slots := make(chan struct{}, maxClients)
	for {
		connected, err := accept(l.next, stop)
		if ctx.Err() != nil {
			return errors.Join(ctx.Err(), windows.CloseHandle(l.next))
		}
		pipe := l.next
		if connected {
			select {
			case slots <- struct{}{}:
			case <-ctx.Done():
				return errors.Join(ctx.Err(), windows.CloseHandle(pipe))
			}
		}
		var createErr error
		if l.next, createErr = l.create(0); createErr != nil {
			return errors.Join(err, createErr, windows.CloseHandle(pipe))
		}
		if !connected {
			_ = windows.CloseHandle(pipe) // The client was gone at once.
			continue
		}
		go func() {
			defer func() { <-slots }()
			handle(os.NewFile(uintptr(pipe), l.path))
		}()
	}
}

func accept(pipe, stop windows.Handle) (connected bool, err error) {
	event, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return false, err
	}
	defer windows.CloseHandle(event)
	overlapped := windows.Overlapped{HEvent: event}
	err = windows.ConnectNamedPipe(pipe, &overlapped)
	if errors.Is(err, windows.ERROR_PIPE_CONNECTED) {
		return true, nil
	}
	if !errors.Is(err, windows.ERROR_IO_PENDING) {
		return err == nil, err
	}
	signaled, err := windows.WaitForMultipleObjects([]windows.Handle{event, stop}, false, windows.INFINITE)
	if err != nil || signaled != windows.WAIT_OBJECT_0 {
		_ = windows.CancelIoEx(pipe, &overlapped)
	}
	var done uint32
	// This also waits until Windows no longer uses overlapped.
	err = windows.GetOverlappedResult(pipe, &overlapped, &done, true)
	return err == nil, err
}

// Dial connects to the service. It fails at once for a user whom the service
// does not know, and waits a moment for a service that is just starting.
func Dial() (io.ReadWriteCloser, error) {
	for deadline := time.Now().Add(dialLimit); ; time.Sleep(pollInterval) {
		status, found, err := query()
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, errNotInstalled
		}
		if status.State == svc.Running {
			conn, err := dial(pipePath, status.ProcessId)
			if err == nil || !errors.Is(err, windows.ERROR_FILE_NOT_FOUND) && !errors.Is(err, windows.ERROR_PIPE_BUSY) {
				return conn, err
			}
		}
		if time.Now().After(deadline) {
			return nil, errLate
		}
	}
}

// dial connects only to a pipe of the process server, because any program can
// create a pipe with this name while the service does not run.
func dial(path string, server uint32) (io.ReadWriteCloser, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	// Anonymous keeps the other side from acting as this user.
	pipe, err := windows.CreateFile(name, clientAccess, 0, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_OVERLAPPED|windows.SECURITY_SQOS_PRESENT|windows.SECURITY_ANONYMOUS, 0)
	if err != nil {
		return nil, fmt.Errorf("connect to the wirecord service: %w", err)
	}
	var process uint32
	err = windows.GetNamedPipeServerProcessId(pipe, &process)
	if err == nil && process != server {
		err = errOtherServer
	}
	if err != nil {
		return nil, errors.Join(err, windows.CloseHandle(pipe))
	}
	return os.NewFile(uintptr(pipe), path), nil
}
