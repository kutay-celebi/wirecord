package wintest

import (
	"runtime"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	advapi32                = windows.NewLazySystemDLL("advapi32.dll")
	createRestrictedToken   = advapi32.NewProc("CreateRestrictedToken")
	impersonateLoggedOnUser = advapi32.NewProc("ImpersonateLoggedOnUser")
)

// AsStandardUser runs f with the administrators group and all privileges
// removed from the current thread.
func AsStandardUser(t *testing.T, f func()) {
	t.Helper()
	var token windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(),
		windows.TOKEN_DUPLICATE|windows.TOKEN_QUERY|windows.TOKEN_ASSIGN_PRIMARY|windows.TOKEN_IMPERSONATE, &token); err != nil {
		t.Fatal(err)
	}
	defer token.Close()
	administrators, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		t.Fatal(err)
	}
	const disableMaxPrivilege = 1
	disabled := windows.SIDAndAttributes{Sid: administrators}
	var restricted windows.Token
	if ok, _, err := createRestrictedToken.Call(uintptr(token), disableMaxPrivilege, 1,
		uintptr(unsafe.Pointer(&disabled)), 0, 0, 0, 0, uintptr(unsafe.Pointer(&restricted))); ok == 0 {
		t.Fatal(err)
	}
	defer restricted.Close()

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if ok, _, err := impersonateLoggedOnUser.Call(uintptr(restricted)); ok == 0 {
		t.Fatal(err)
	}
	defer func() {
		if err := windows.RevertToSelf(); err != nil {
			panic(err)
		}
	}()
	f()
}
