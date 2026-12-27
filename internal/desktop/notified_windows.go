package desktop

import (
	"errors"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// The user's own part of the registry keeps the version that a notification
// was shown for, because the tray app cannot change wirecord's other files.
var (
	notifiedKey  = `SOFTWARE\wirecord`
	notifiedName = "NotifiedVersion"
)

// NotifiedVersion is empty when there was no notification yet.
func NotifiedVersion() string {
	key, err := registry.OpenKey(registry.CURRENT_USER, notifiedKey, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer key.Close()
	version, _, err := key.GetStringValue(notifiedName)
	if err != nil {
		return ""
	}
	return version
}

func SetNotifiedVersion(version string) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, notifiedKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	return key.SetStringValue(notifiedName, version)
}

// ForgetNotifiedVersion also succeeds when there is nothing to forget.
func ForgetNotifiedVersion() error {
	err := registry.DeleteKey(registry.CURRENT_USER, notifiedKey)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	return err
}

// OpenPage opens a website in the user's browser.
func OpenPage(url string) error {
	address, err := windows.UTF16PtrFromString(url)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, nil, address, nil, nil, windows.SW_SHOWNORMAL)
}
