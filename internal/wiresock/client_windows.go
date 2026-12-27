package wiresock

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	packageID      = "NTKERNEL.WireSockVPNClientCLI"
	installTimeout = 10 * time.Minute
)

// Windows is the real system.
type Windows struct{}

// Find looks only in Program Files. wirecord runs the client as administrator,
// so a copy that a standard user could have placed elsewhere does not count.
func (Windows) Find() (Client, bool, error) {
	path, err := programFile(`sdk\wiresock-client.exe`)
	if err != nil {
		return Client{}, false, err
	}
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return Client{}, false, nil
	} else if err != nil {
		return Client{}, false, err
	}
	version, err := fileVersion(path)
	if err != nil {
		return Client{}, false, fmt.Errorf("read version of %s: %w", path, err)
	}
	return Client{Path: path, Version: version}, true, nil
}

func (Windows) Install(report func(Stage)) error {
	winget, err := wingetPath()
	if err != nil {
		return err
	}
	report(Searching)
	err = runInto(&wingetOutput{report: report}, installTimeout, winget, "install", "--id", packageID, "--exact", "--source", "winget",
		"--silent", "--accept-package-agreements", "--accept-source-agreements", "--disable-interactivity")
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return &InstallError{Code: uint32(exit.ExitCode())}
	}
	return err
}

// Uninstall removes only the client. The WireSock app has its own package.
func (Windows) Uninstall() error {
	winget, err := wingetPath()
	if err != nil {
		return err
	}
	_, err = run(installTimeout, winget, "uninstall", "--id", packageID, "--exact", "--source", "winget",
		"--silent", "--disable-interactivity")
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return &UninstallError{Code: uint32(exit.ExitCode())}
	}
	return err
}

const wingetFamily = "Microsoft.DesktopAppInstaller_8wekyb3d8bbwe"

var (
	kernel32                 = windows.NewLazySystemDLL("kernel32.dll")
	getPackagesByFamily      = kernel32.NewProc("GetPackagesByPackageFamily")
	getPackagePathByFullName = kernel32.NewProc("GetPackagePathByFullName")
)

// wingetPath finds winget through its Windows package. The winget.exe in PATH
// lies in a folder that standard users can change, and wirecord runs winget as
// administrator.
func wingetPath() (string, error) {
	family, err := windows.UTF16PtrFromString(wingetFamily)
	if err != nil {
		return "", err
	}
	var count, length uint32
	code, _, _ := getPackagesByFamily.Call(uintptr(unsafe.Pointer(family)),
		uintptr(unsafe.Pointer(&count)), 0, uintptr(unsafe.Pointer(&length)), 0)
	if windows.Errno(code) == windows.ERROR_SUCCESS && count == 0 {
		return "", ErrWingetMissing
	}
	if windows.Errno(code) != windows.ERROR_INSUFFICIENT_BUFFER {
		return "", fmt.Errorf("find winget: %w", windows.Errno(code))
	}
	names := make([]*uint16, count)
	buffer := make([]uint16, length)
	code, _, _ = getPackagesByFamily.Call(uintptr(unsafe.Pointer(family)),
		uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&names[0])),
		uintptr(unsafe.Pointer(&length)), uintptr(unsafe.Pointer(&buffer[0])))
	if windows.Errno(code) != windows.ERROR_SUCCESS {
		return "", fmt.Errorf("find winget: %w", windows.Errno(code))
	}
	folder := make([]uint16, windows.MAX_LONG_PATH)
	length = uint32(len(folder))
	code, _, _ = getPackagePathByFullName.Call(uintptr(unsafe.Pointer(names[0])),
		uintptr(unsafe.Pointer(&length)), uintptr(unsafe.Pointer(&folder[0])))
	if windows.Errno(code) != windows.ERROR_SUCCESS {
		return "", fmt.Errorf("find winget: %w", windows.Errno(code))
	}
	path := filepath.Join(windows.UTF16ToString(folder), "winget.exe")
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return "", ErrWingetMissing
	} else if err != nil {
		return "", err
	}
	return path, nil
}

func programFile(name string) (string, error) {
	programs, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFilesX64, 0)
	if err != nil {
		return "", err
	}
	return filepath.Join(programs, "WireSock Secure Connect", name), nil
}

// run returns the standard output. A failed command returns an exec.ExitError.
func run(timeout time.Duration, name string, args ...string) (string, error) {
	var out strings.Builder
	err := runInto(&out, timeout, name, args...)
	return out.String(), err
}

func runInto(out io.Writer, timeout time.Duration, name string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	command := exec.CommandContext(ctx, name, args...)
	command.SysProcAttr = &windows.SysProcAttr{HideWindow: true}
	command.WaitDelay = time.Second
	command.Stdout = out
	err := command.Run()
	if ctx.Err() != nil {
		return fmt.Errorf("%s took too long: %w", filepath.Base(name), ctx.Err())
	}
	return err
}

func fileVersion(path string) (string, error) {
	size, err := windows.GetFileVersionInfoSize(path, nil)
	if err != nil {
		return "", err
	}
	data := make([]byte, size)
	if err := windows.GetFileVersionInfo(path, 0, size, unsafe.Pointer(&data[0])); err != nil {
		return "", err
	}
	var info *windows.VS_FIXEDFILEINFO
	var length uint32
	if err := windows.VerQueryValue(unsafe.Pointer(&data[0]), `\`, unsafe.Pointer(&info), &length); err != nil {
		return "", err
	}
	return fmt.Sprintf("%d.%d.%d.%d", info.FileVersionMS>>16, info.FileVersionMS&0xffff,
		info.FileVersionLS>>16, info.FileVersionLS&0xffff), nil
}
