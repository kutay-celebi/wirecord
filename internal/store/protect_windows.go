package store

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	// Protected from inheritance. SYSTEM and Administrators have full access;
	// Users can only read the root folder and cannot open the private one.
	rootSDDL    = "O:BAD:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;0x1200a9;;;BU)"
	privateSDDL = "O:BAD:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)"

	writeAccess = windows.FILE_WRITE_DATA | windows.FILE_APPEND_DATA | windows.FILE_WRITE_EA |
		windows.FILE_WRITE_ATTRIBUTES | fileDeleteChild | windows.DELETE | windows.WRITE_DAC |
		windows.WRITE_OWNER | windows.GENERIC_WRITE | windows.GENERIC_ALL

	fileDeleteChild = 0x40
)

// Default is wirecord's folder in ProgramData.
func Default() (Layout, error) {
	programData, err := windows.KnownFolderPath(windows.FOLDERID_ProgramData, 0)
	if err != nil {
		return Layout{}, err
	}
	return Layout{Root: filepath.Join(programData, "wirecord")}, nil
}

// ProgramPath is where wirecord keeps the copy of itself that the tunnel covers.
func ProgramPath() (string, error) {
	programs, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFilesX64, 0)
	if err != nil {
		return "", err
	}
	return filepath.Join(programs, "wirecord", "wirecord.exe"), nil
}

// GuardPath is a second copy, for the program that runs while the tunnel is
// broken. The tunnel's list must not contain it.
func GuardPath() (string, error) {
	program, err := ProgramPath()
	return filepath.Join(filepath.Dir(program), "wirecord-guard.exe"), err
}

// RemoveProgram deletes the copy and its folder. Windows cannot delete a
// program while it runs, so remove, when started from the copy, moves it away
// and Windows deletes it at the next restart.
func RemoveProgram(path string) error {
	err := os.Remove(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		if err := deleteLater(path); err != nil {
			return fmt.Errorf("delete %s: %w", path, err)
		}
	}
	// A terminal that is still in the folder keeps it, empty and harmless.
	_ = os.Remove(filepath.Dir(path))
	return nil
}

func deleteLater(path string) error {
	system, err := windows.GetSystemWindowsDirectory()
	if err != nil {
		return err
	}
	// The moved file keeps its access rules, so only administrators can
	// replace it before the restart.
	moved := filepath.Join(system, "Temp", "wirecord-"+rand.Text()+".exe")
	if err := os.Rename(path, moved); err != nil {
		return err
	}
	name, err := windows.UTF16PtrFromString(moved)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(name, nil, windows.MOVEFILE_DELAY_UNTIL_REBOOT)
}

// Prepare creates the folders, or checks the ones that exist. Any user can
// create folders in ProgramData, and WireSock runs the configuration as
// SYSTEM, so an existing folder is never trusted without this check.
func (l Layout) Prepare() error {
	if err := ensureFolder(l.Root, rootSDDL, writeAccess); err != nil {
		return err
	}
	return ensureFolder(l.PrivateDir(), privateSDDL, ^windows.ACCESS_MASK(0))
}

// ensureFolder rejects an existing folder that gives anyone but SYSTEM and
// Administrators one of the forbidden rights.
func ensureFolder(path, sddl string, forbidden windows.ACCESS_MASK) error {
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return err
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	attributes := windows.SecurityAttributes{SecurityDescriptor: sd}
	attributes.Length = uint32(unsafe.Sizeof(attributes))
	err = windows.CreateDirectory(name, &attributes)
	if err == nil {
		return nil
	}
	if !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return fmt.Errorf("create %s: %w", path, err)
	}
	return checkFolder(path, name, forbidden)
}

func checkFolder(path string, name *uint16, forbidden windows.ACCESS_MASK) error {
	untrusted := func(reason string) error { return &UntrustedFolderError{Path: path, Reason: reason} }

	kind, err := windows.GetFileAttributes(name)
	if err != nil {
		return fmt.Errorf("check %s: %w", path, err)
	}
	if kind&windows.FILE_ATTRIBUTE_DIRECTORY == 0 || kind&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		return untrusted("it is not a regular folder")
	}
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return fmt.Errorf("check %s: %w", path, err)
	}
	owner, _, err := sd.Owner()
	if err != nil {
		return fmt.Errorf("check %s: %w", path, err)
	}
	if !isAdministrative(owner) {
		return untrusted("it does not belong to the administrators")
	}
	acl, _, err := sd.DACL()
	if err != nil || acl == nil {
		return untrusted("it has no access rules")
	}
	for i := range uint32(acl.AceCount) {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(acl, i, &ace); err != nil {
			return fmt.Errorf("check %s: %w", path, err)
		}
		switch ace.Header.AceType {
		case windows.ACCESS_DENIED_ACE_TYPE:
		case windows.ACCESS_ALLOWED_ACE_TYPE:
			sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
			if ace.Mask&forbidden != 0 && !isAdministrative(sid) {
				return untrusted("other users have too much access to it")
			}
		default:
			return untrusted("it has access rules wirecord does not know")
		}
	}
	return nil
}

func isAdministrative(sid *windows.SID) bool {
	return sid.IsWellKnown(windows.WinLocalSystemSid) || sid.IsWellKnown(windows.WinBuiltinAdministratorsSid)
}
