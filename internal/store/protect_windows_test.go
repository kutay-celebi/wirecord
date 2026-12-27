package store

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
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

func newLayout(t *testing.T) Layout {
	t.Helper()
	if !windows.GetCurrentProcessToken().IsElevated() {
		t.Skip("needs an administrator terminal")
	}
	return Layout{Root: filepath.Join(t.TempDir(), "wirecord")}
}

// asStandardUser runs f with the administrators group and all privileges
// removed from the current thread.
func asStandardUser(t *testing.T, f func()) {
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

func TestStandardUserAccess(t *testing.T) {
	l := newLayout(t)
	if err := errors.Join(l.WriteAccount([]byte("secret")), l.WriteConfig([]byte("secret")), l.WriteState(State{Masking: "plain"})); err != nil {
		t.Fatal(err)
	}
	if _, err := l.ReadAccount(); err != nil {
		t.Errorf("administrator cannot read the account: %v", err)
	}
	asStandardUser(t, func() {
		for _, path := range []string{l.AccountPath(), l.ConfigPath()} {
			if _, err := os.ReadFile(path); !errors.Is(err, fs.ErrPermission) {
				t.Errorf("read %s: %v, want permission denied", path, err)
			}
		}
		if _, err := os.ReadDir(l.PrivateDir()); !errors.Is(err, fs.ErrPermission) {
			t.Errorf("list private folder: %v, want permission denied", err)
		}
		if found, err := l.HasConfig(); err != nil || !found {
			t.Errorf("the configuration is not seen: %t, %v", found, err)
		}
		if state, err := l.ReadState(); err != nil || state.Masking != "plain" {
			t.Errorf("read state: %+v, %v", state, err)
		}
		if err := os.WriteFile(l.StatePath(), nil, 0o600); !errors.Is(err, fs.ErrPermission) {
			t.Errorf("change state: %v, want permission denied", err)
		}
		if err := os.Remove(l.StatePath()); !errors.Is(err, fs.ErrPermission) {
			t.Errorf("delete state: %v, want permission denied", err)
		}
		if err := os.WriteFile(filepath.Join(l.Root, "new"), nil, 0o600); !errors.Is(err, fs.ErrPermission) {
			t.Errorf("add a file: %v, want permission denied", err)
		}
	})
}

func TestFolderCreatedByStandardUserIsRejected(t *testing.T) {
	l := newLayout(t)
	asStandardUser(t, func() {
		if err := os.MkdirAll(l.PrivateDir(), 0o700); err != nil {
			t.Error(err)
		}
	})
	wantUntouched(t, l)
}

func TestFolderOwnedByCurrentUserIsRejected(t *testing.T) {
	if windows.GetCurrentProcessToken().IsElevated() {
		t.Skip("an administrator terminal creates trusted owners")
	}
	l := Layout{Root: filepath.Join(t.TempDir(), "wirecord")}
	if err := os.Mkdir(l.Root, 0o700); err != nil {
		t.Fatal(err)
	}
	wantUntouched(t, l)
}

func TestJunctionIsRejected(t *testing.T) {
	l := Layout{Root: filepath.Join(t.TempDir(), "wirecord")}
	target := t.TempDir()
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", l.Root, target).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	wantUntouched(t, l)
}

func TestFolderWritableByUsersIsRejected(t *testing.T) {
	l := newLayout(t)
	if err := ensureFolder(l.Root, "O:BAD:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;0x1301bf;;;BU)", 0); err != nil {
		t.Fatal(err)
	}
	wantUntouched(t, l)
}

func TestPrivateFolderReadableByUsersIsRejected(t *testing.T) {
	l := newLayout(t)
	if err := errors.Join(ensureFolder(l.Root, rootSDDL, 0), ensureFolder(l.PrivateDir(), rootSDDL, 0)); err != nil {
		t.Fatal(err)
	}
	wantUntouched(t, l)
}

func TestPrepareAcceptsItsOwnFolders(t *testing.T) {
	l := newLayout(t)
	if err := errors.Join(l.Prepare(), l.Prepare()); err != nil {
		t.Error(err)
	}
}

func wantUntouched(t *testing.T, l Layout) {
	t.Helper()
	var untrusted *UntrustedFolderError
	for _, err := range []error{l.WriteAccount([]byte("secret")), l.WriteConfig([]byte("secret")), l.WriteState(State{})} {
		if !errors.As(err, &untrusted) {
			t.Errorf("write = %v, want UntrustedFolderError", err)
		}
	}
	err := filepath.WalkDir(l.Root, func(path string, d fs.DirEntry, err error) error {
		if err == nil && path != l.Root && !d.IsDir() {
			t.Errorf("%s was written", path)
		}
		return err
	})
	if err != nil {
		t.Error(err)
	}
}
