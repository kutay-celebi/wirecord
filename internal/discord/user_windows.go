package discord

import (
	"fmt"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	profileList = `SOFTWARE\Microsoft\Windows NT\CurrentVersion\ProfileList\`

	wtsUserName   = 5
	wtsDomainName = 7
)

var querySessionInformation = windows.NewLazySystemDLL("wtsapi32.dll").NewProc("WTSQuerySessionInformationW")

// RunningUser is the account this process runs as.
func RunningUser() (User, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return User{}, err
	}
	return userFromSID(user.User.Sid)
}

// SignedInUser is the account signed in to the desktop this process runs on.
func SignedInUser() (User, error) {
	var session uint32
	if err := windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &session); err != nil {
		return User{}, err
	}
	name, err := sessionText(session, wtsUserName)
	if err != nil {
		return User{}, err
	}
	if name == "" {
		return User{}, fmt.Errorf("nobody is signed in to session %d", session)
	}
	domain, err := sessionText(session, wtsDomainName)
	if err != nil {
		return User{}, err
	}
	sid, _, _, err := windows.LookupSID("", domain+`\`+name)
	if err != nil {
		return User{}, fmt.Errorf("find account %s: %w", name, err)
	}
	return userFromSID(sid)
}

// ProfileDir finds the profile folder of a user from Windows' own list, so a
// caller cannot choose the folder.
func ProfileDir(sid string) (string, error) {
	parsed, err := windows.StringToSid(sid)
	if err != nil {
		return "", fmt.Errorf("invalid user ID %q: %w", sid, err)
	}
	// Local and domain accounts, then Microsoft Entra accounts. This leaves out
	// SYSTEM and the service accounts.
	id := parsed.String()
	if !strings.HasPrefix(id, "S-1-5-21-") && !strings.HasPrefix(id, "S-1-12-1-") {
		return "", fmt.Errorf("%s is not a personal account", id)
	}
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, profileList+id, registry.QUERY_VALUE)
	if err != nil {
		return "", fmt.Errorf("find profile of %s: %w", id, err)
	}
	defer key.Close()
	path, _, err := key.GetStringValue("ProfileImagePath")
	if err != nil {
		return "", fmt.Errorf("find profile of %s: %w", id, err)
	}
	return registry.ExpandString(path)
}

// HasMatch reports whether a file pattern matches anything.
func HasMatch(pattern string) bool {
	matches, err := filepath.Glob(pattern)
	return err == nil && len(matches) > 0
}

func userFromSID(sid *windows.SID) (User, error) {
	name, domain, _, err := sid.LookupAccount("")
	if err != nil {
		return User{}, fmt.Errorf("find account %s: %w", sid, err)
	}
	return User{SID: sid.String(), Name: domain + `\` + name}, nil
}

func sessionText(session uint32, class uintptr) (string, error) {
	var text *uint16
	var size uint32
	if ok, _, err := querySessionInformation.Call(0, uintptr(session), class,
		uintptr(unsafe.Pointer(&text)), uintptr(unsafe.Pointer(&size))); ok == 0 {
		return "", fmt.Errorf("read session %d: %w", session, err)
	}
	defer windows.WTSFreeMemory(uintptr(unsafe.Pointer(text)))
	return windows.UTF16PtrToString(text), nil
}
