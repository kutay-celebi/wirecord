package tray

import (
	"errors"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The names are local to the session of the signed-in user.
const (
	instanceName = `Local\wirecord-tray`
	openedName   = `Local\wirecord-tray-opened`
	quitName     = `Local\wirecord-tray-quit`

	// quitLimit is longer than the app needs to connect with every setting.
	quitLimit = time.Minute
)

// Claim makes this process the only tray app of the session and sends Opened
// and Quit to events. first is false when there already is one, which then gets
// Opened.
func Claim(events chan<- Event) (first bool, err error) {
	name, err := windows.UTF16PtrFromString(instanceName)
	if err != nil {
		return false, err
	}
	attributes, err := sharedWithAdministrators()
	if err != nil {
		return false, err
	}
	// The handle stays open until the process ends.
	_, err = windows.CreateMutex(attributes, false, name)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) || errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		return false, signal(openedName)
	}
	if err != nil {
		return false, err
	}
	for name, event := range map[string]Event{openedName: Opened, quitName: Quit} {
		handle, err := createEvent(name, attributes)
		if err != nil {
			return false, err
		}
		go func() {
			for {
				if result, err := windows.WaitForSingleObject(handle, windows.INFINITE); err != nil || result != windows.WAIT_OBJECT_0 {
					return
				}
				events <- event
			}
		}()
	}
	return true, nil
}

// CloseRunning closes the tray app of this session and waits until its process has
// ended. It reports whether there was one.
func CloseRunning() (wasOpen bool, err error) {
	if !running() {
		return false, nil
	}
	for deadline := time.Now().Add(quitLimit); ; time.Sleep(100 * time.Millisecond) {
		// The app may be just starting and have no event yet.
		if err := signal(quitName); err != nil && !errors.Is(err, windows.ERROR_FILE_NOT_FOUND) {
			return true, err
		}
		if !running() {
			return true, nil
		}
		if time.Now().After(deadline) {
			return true, ErrStillOpen
		}
	}
}

func running() bool {
	name, err := windows.UTF16PtrFromString(instanceName)
	if err != nil {
		return false
	}
	handle, err := windows.OpenMutex(windows.SYNCHRONIZE, false, name)
	if err != nil {
		return errors.Is(err, windows.ERROR_ACCESS_DENIED)
	}
	windows.CloseHandle(handle)
	return true
}

func createEvent(name string, attributes *windows.SecurityAttributes) (windows.Handle, error) {
	text, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return 0, err
	}
	handle, err := windows.CreateEvent(attributes, 0, 0, text)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		err = nil
	}
	return handle, err
}

func signal(name string) error {
	text, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	handle, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, text)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(handle)
	return windows.SetEvent(handle)
}

// sharedWithAdministrators also lets an administrator with another account
// close the app, for example during setup.
func sharedWithAdministrators() (*windows.SecurityAttributes, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;;GA;;;SY)(A;;GA;;;BA)(A;;GA;;;" + user.User.Sid.String() + ")")
	if err != nil {
		return nil, err
	}
	attributes := &windows.SecurityAttributes{SecurityDescriptor: sd}
	attributes.Length = uint32(unsafe.Sizeof(*attributes))
	return attributes, nil
}
