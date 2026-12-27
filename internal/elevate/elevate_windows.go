package elevate

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	pipePrefix = `\\.\pipe\wirecord-`
	bufferSize = 4096

	seeMaskNoCloseProcess = 0x40
	seeMaskNoAsync        = 0x100
	seeMaskNoUI           = 0x400
)

var (
	shellExecuteEx = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")

	channelName = regexp.MustCompile(`^[A-Z0-9]+$`)
)

// Active reports whether this process already has administrator rights.
func Active() bool { return windows.GetCurrentProcessToken().IsElevated() }

// Run starts this program again with administrator rights and connects it to
// in, out and errOut, so the user keeps working in the same terminal. It
// returns the exit code of that process.
func Run(args []string, in io.Reader, out, errOut io.Writer) (int, error) {
	return serve(startElevated, args, in, out, errOut)
}

// Attach opens the other end of the channel in the started process.
func Attach(channel string) (in, out, errOut *os.File, err error) {
	// The name comes from a process without administrator rights. It must not
	// lead to a file.
	if !channelName.MatchString(channel) {
		return nil, nil, nil, errors.New("invalid channel name")
	}
	var files [3]*os.File
	for i, stream := range streams {
		access := uint32(windows.GENERIC_WRITE)
		if stream.toChild {
			access = windows.GENERIC_READ
		}
		name, err := windows.UTF16PtrFromString(pipePrefix + channel + stream.suffix)
		if err != nil {
			return nil, nil, nil, err
		}
		// Anonymous keeps the other side from acting as the administrator.
		handle, err := windows.CreateFile(name, access, 0, nil, windows.OPEN_EXISTING,
			windows.SECURITY_SQOS_PRESENT|windows.SECURITY_ANONYMOUS, 0)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("connect to the first terminal: %w", err)
		}
		files[i] = os.NewFile(uintptr(handle), stream.suffix)
	}
	return files[0], files[1], files[2], nil
}

var streams = [3]struct {
	suffix  string
	toChild bool
}{{"-in", true}, {"-out", false}, {"-err", false}}

type starter func(args []string) (process windows.Handle, err error)

func serve(start starter, args []string, in io.Reader, out, errOut io.Writer) (int, error) {
	channel := rand.Text()
	var pipes [3]windows.Handle
	var files [3]*os.File
	for i, stream := range streams {
		pipe, err := createPipe(channel+stream.suffix, stream.toChild)
		if err != nil {
			return 0, err
		}
		pipes[i], files[i] = pipe, os.NewFile(uintptr(pipe), stream.suffix)
		defer func() { _ = files[i].Close() }()
	}
	process, err := start(append([]string{Command, channel}, args...))
	if err != nil {
		return 0, err
	}
	defer windows.CloseHandle(process)
	for _, pipe := range pipes {
		if err := accept(pipe, process); err != nil {
			return 0, err
		}
	}

	go func() {
		_, _ = io.Copy(files[0], in)
		_ = files[0].Close() // The process sees the end of the input.
	}()
	var output sync.WaitGroup
	output.Go(func() { _, _ = io.Copy(out, files[1]) })
	output.Go(func() { _, _ = io.Copy(errOut, files[2]) })
	output.Wait()

	if _, err := windows.WaitForSingleObject(process, windows.INFINITE); err != nil {
		return 0, err
	}
	var code uint32
	if err := windows.GetExitCodeProcess(process, &code); err != nil {
		return 0, err
	}
	return int(code), nil
}

// createPipe lets only this user, administrators and SYSTEM connect. The
// administrator can be another account than this user.
func createPipe(name string, toChild bool) (windows.Handle, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return 0, err
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;GA;;;" + user.User.Sid.String() + ")")
	if err != nil {
		return 0, err
	}
	attributes := windows.SecurityAttributes{SecurityDescriptor: sd}
	attributes.Length = uint32(unsafe.Sizeof(attributes))
	path, err := windows.UTF16PtrFromString(pipePrefix + name)
	if err != nil {
		return 0, err
	}
	direction := uint32(windows.PIPE_ACCESS_INBOUND)
	if toChild {
		direction = windows.PIPE_ACCESS_OUTBOUND
	}
	pipe, err := windows.CreateNamedPipe(path, direction|windows.FILE_FLAG_OVERLAPPED|windows.FILE_FLAG_FIRST_PIPE_INSTANCE,
		windows.PIPE_TYPE_BYTE|windows.PIPE_REJECT_REMOTE_CLIENTS, 1, bufferSize, bufferSize, 0, &attributes)
	if err != nil {
		return 0, fmt.Errorf("create a channel: %w", err)
	}
	return pipe, nil
}

// accept waits until process, and nothing else, has connected to the pipe.
func accept(pipe, process windows.Handle) error {
	event, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(event)
	overlapped := windows.Overlapped{HEvent: event}
	err = windows.ConnectNamedPipe(pipe, &overlapped)
	if errors.Is(err, windows.ERROR_IO_PENDING) {
		signaled, waitErr := windows.WaitForMultipleObjects([]windows.Handle{event, process}, false, windows.INFINITE)
		if waitErr != nil || signaled != windows.WAIT_OBJECT_0 {
			var done uint32
			_ = windows.CancelIoEx(pipe, &overlapped)
			_ = windows.GetOverlappedResult(pipe, &overlapped, &done, true)
			return errors.Join(errors.New("the process with administrator rights ended early"), waitErr)
		}
	} else if err != nil && !errors.Is(err, windows.ERROR_PIPE_CONNECTED) {
		return fmt.Errorf("open the channel: %w", err)
	}
	var client uint32
	if err := windows.GetNamedPipeClientProcessId(pipe, &client); err != nil {
		return err
	}
	if want, err := windows.GetProcessId(process); err != nil || client != want {
		return errors.Join(errors.New("another program used the channel"), err)
	}
	return nil
}

type shellExecuteInfo struct {
	size       uint32
	mask       uint32
	window     windows.Handle
	verb       *uint16
	file       *uint16
	parameters *uint16
	directory  *uint16
	show       int32
	instance   windows.Handle
	idList     uintptr
	class      *uint16
	classKey   windows.Handle
	hotKey     uint32
	icon       windows.Handle
	process    windows.Handle
}

func startElevated(args []string) (windows.Handle, error) {
	program, err := os.Executable()
	if err != nil {
		return 0, err
	}
	info := shellExecuteInfo{mask: seeMaskNoCloseProcess | seeMaskNoAsync | seeMaskNoUI, show: windows.SW_HIDE}
	info.size = uint32(unsafe.Sizeof(info))
	for text, field := range map[string]**uint16{
		"runas":                          &info.verb,
		program:                          &info.file,
		windows.ComposeCommandLine(args): &info.parameters,
	} {
		if *field, err = windows.UTF16PtrFromString(text); err != nil {
			return 0, err
		}
	}
	if ok, _, err := shellExecuteEx.Call(uintptr(unsafe.Pointer(&info))); ok == 0 {
		if errors.Is(err, windows.ERROR_CANCELLED) {
			return 0, ErrDeclined
		}
		return 0, fmt.Errorf("ask for administrator rights: %w", err)
	}
	return info.process, nil
}
