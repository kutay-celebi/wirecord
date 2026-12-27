package store

import (
	"errors"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ProgramVersion returns the product version that the properties of the
// program at path show. It does not run the program.
func ProgramVersion(path string) (string, error) {
	size, err := windows.GetFileVersionInfoSize(path, nil)
	if err != nil {
		return "", fmt.Errorf("read the version of %s: %w", path, err)
	}
	info := make([]byte, size)
	if err := windows.GetFileVersionInfo(path, 0, size, unsafe.Pointer(&info[0])); err != nil {
		return "", fmt.Errorf("read the version of %s: %w", path, err)
	}
	// The text is stored under the language and the code page.
	var languages *[2]uint16
	var length uint32
	if err := windows.VerQueryValue(unsafe.Pointer(&info[0]), `\VarFileInfo\Translation`, unsafe.Pointer(&languages), &length); err != nil {
		return "", fmt.Errorf("read the version of %s: %w", path, err)
	}
	if uintptr(length) < unsafe.Sizeof(*languages) {
		return "", errors.New("the properties of " + path + " have no language")
	}
	name := fmt.Sprintf(`\StringFileInfo\%04x%04x\ProductVersion`, languages[0], languages[1])
	var text *uint16
	if err := windows.VerQueryValue(unsafe.Pointer(&info[0]), name, unsafe.Pointer(&text), &length); err != nil {
		return "", fmt.Errorf("read the version of %s: %w", path, err)
	}
	return windows.UTF16PtrToString(text), nil
}
