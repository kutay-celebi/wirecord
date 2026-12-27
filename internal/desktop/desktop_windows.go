package desktop

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	uninstallKey = `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\wirecord`
	runKey       = `SOFTWARE\Microsoft\Windows\CurrentVersion\Run`
	// Windows remembers here that the user turned off a startup app.
	startupChoiceKey = `SOFTWARE\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`
	runName          = "wirecord"
)

var (
	kernel32              = windows.NewLazySystemDLL("kernel32.dll")
	getConsoleProcessList = kernel32.NewProc("GetConsoleProcessList")
	freeConsole           = kernel32.NewProc("FreeConsole")

	coCreateInstance = windows.NewLazySystemDLL("ole32.dll").NewProc("CoCreateInstance")
)

// OpenedOutsideTerminal reports whether wirecord was double-clicked.
func OpenedOutsideTerminal() bool {
	redirected := false
	if out, err := windows.GetStdHandle(windows.STD_OUTPUT_HANDLE); err == nil && out != 0 {
		kind, err := windows.GetFileType(out)
		redirected = err == nil && (kind == windows.FILE_TYPE_DISK || kind == windows.FILE_TYPE_PIPE)
	}
	return openedOutsideTerminal(consoleProcesses(), redirected, windows.RtlGetVersion().BuildNumber)
}

func consoleProcesses() int {
	var ids [4]uint32
	count, _, _ := getConsoleProcessList.Call(uintptr(unsafe.Pointer(&ids[0])), uintptr(len(ids)))
	return int(count)
}

// LeaveConsole closes the console window that older versions of Windows open
// for a double click.
func LeaveConsole() {
	if consoleProcesses() == 1 {
		_, _, _ = freeConsole.Call()
	}
}

// Install adds program to the Start menu, to the list of installed apps and to
// the startup apps of every user.
func Install(program string) error {
	shortcut, err := shortcutPath()
	if err != nil {
		return err
	}
	if err := createShortcut(shortcut, program); err != nil {
		return fmt.Errorf("create %s: %w", shortcut, err)
	}
	key, _, err := registry.CreateKey(registry.LOCAL_MACHINE, uninstallKey, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("add wirecord to the installed apps: %w", err)
	}
	defer key.Close()
	run, err := registry.OpenKey(registry.LOCAL_MACHINE, runKey, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("add wirecord to the startup apps: %w", err)
	}
	defer run.Close()
	return errors.Join(
		run.SetStringValue(runName, windows.ComposeCommandLine([]string{program, LogonCommand})),
		key.SetStringValue("DisplayName", "wirecord"),
		key.SetStringValue("DisplayIcon", program),
		key.SetStringValue("InstallLocation", filepath.Dir(program)),
		key.SetStringValue("UninstallString", windows.ComposeCommandLine([]string{program, RemoveCommand})),
		key.SetDWordValue("NoModify", 1),
		key.SetDWordValue("NoRepair", 1),
	)
}

// Remove also succeeds when there is nothing to remove.
func Remove() error {
	shortcut, err := shortcutPath()
	if err != nil {
		return err
	}
	if err := os.Remove(shortcut); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := registry.DeleteKey(registry.LOCAL_MACHINE, uninstallKey); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return fmt.Errorf("remove wirecord from the installed apps: %w", err)
	}
	if err := errors.Join(deleteValue(runKey), deleteValue(startupChoiceKey)); err != nil {
		return fmt.Errorf("remove wirecord from the startup apps: %w", err)
	}
	return nil
}

func deleteValue(path string) error {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.SET_VALUE)
	if err == nil {
		err = key.DeleteValue(runName)
		_ = key.Close()
	}
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	return err
}

// OpenShortcut opens wirecord without administrator rights from a process that
// has them. The desktop of the signed-in user starts it, not this process.
func OpenShortcut() error {
	shortcut, err := shortcutPath()
	if err != nil {
		return err
	}
	folder, err := windows.GetSystemWindowsDirectory()
	if err != nil {
		return err
	}
	command := exec.Command(filepath.Join(folder, "explorer.exe"), shortcut)
	if err := command.Start(); err != nil {
		return err
	}
	return command.Process.Release()
}

// Installed reports whether wirecord is in the list of installed apps.
func Installed() bool {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, uninstallKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	return key.Close() == nil
}

func shortcutPath() (string, error) {
	programs, err := windows.KnownFolderPath(windows.FOLDERID_CommonPrograms, 0)
	if err != nil {
		return "", err
	}
	return filepath.Join(programs, "wirecord.lnk"), nil
}

var (
	shellLinkClass = windows.GUID{Data1: 0x00021401, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	shellLinkID    = windows.GUID{Data1: 0x000214F9, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	persistFileID  = windows.GUID{Data1: 0x0000010B, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}

	propertyStoreID = windows.GUID{Data1: 0x886D8EEB, Data2: 0x8CF2, Data3: 0x4446, Data4: [8]byte{0x8D, 0x02, 0xCD, 0xBA, 0x1D, 0xBD, 0xCF, 0x99}}
	// appIDProperty is System.AppUserModel.ID.
	appIDProperty = struct {
		set windows.GUID
		id  uint32
	}{windows.GUID{Data1: 0x9F4C2855, Data2: 0x9F79, Data3: 0x4B39, Data4: [8]byte{0xA8, 0xD0, 0xE1, 0xD4, 0x2D, 0xE1, 0xD5, 0xF3}}, 5}
)

// object is a COM object. Its methods are known by their position.
type object struct {
	methods *[32]uintptr
}

const (
	queryInterface = 0
	releaseObject  = 2
	setValue       = 6 // IPropertyStore
	saveFile       = 6 // IPersistFile
	setPath        = 20
)

//go:uintptrescapes
func (o *object) call(method int, args ...uintptr) error {
	result, _, _ := syscall.SyscallN(o.methods[method], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	if int32(result) < 0 {
		return windows.Errno(uint32(result))
	}
	return nil
}

func (o *object) release() { _ = o.call(releaseObject) }

// withCOM runs do on a thread that can use COM objects.
func withCOM(do func() error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err != nil && !errors.Is(err, windows.Errno(windows.S_FALSE)) {
		return err
	}
	defer windows.CoUninitialize()
	return do()
}

// createShortcut also makes target the program that appID belongs to.
func createShortcut(path, target string) error {
	targetText, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	pathText, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	idText, err := windows.UTF16PtrFromString(appID)
	if err != nil {
		return err
	}
	return withCOM(func() error {
		var link, properties, file *object
		const inProcess = 1
		if result, _, _ := coCreateInstance.Call(uintptr(unsafe.Pointer(&shellLinkClass)), 0, inProcess,
			uintptr(unsafe.Pointer(&shellLinkID)), uintptr(unsafe.Pointer(&link))); int32(result) < 0 {
			return windows.Errno(uint32(result))
		}
		defer link.release()
		if err := link.call(setPath, uintptr(unsafe.Pointer(targetText))); err != nil {
			return err
		}
		if err := link.call(queryInterface, uintptr(unsafe.Pointer(&propertyStoreID)), uintptr(unsafe.Pointer(&properties))); err != nil {
			return err
		}
		defer properties.release()
		const wideString = 31
		id := struct {
			kind uint16
			text *uint16
			rest uintptr
		}{kind: wideString, text: idText}
		if err := properties.call(setValue, uintptr(unsafe.Pointer(&appIDProperty)), uintptr(unsafe.Pointer(&id))); err != nil {
			return err
		}
		if err := link.call(queryInterface, uintptr(unsafe.Pointer(&persistFileID)), uintptr(unsafe.Pointer(&file))); err != nil {
			return err
		}
		defer file.release()
		return file.call(saveFile, uintptr(unsafe.Pointer(pathText)), 1)
	})
}
