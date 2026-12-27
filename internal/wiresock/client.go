package wiresock

import (
	"errors"
	"fmt"
)

const (
	DownloadURL = "https://wiresock.net/wiresock-secure-connect/download"
	LicenseURL  = "https://wiresock.net/license/wiresock_eula"
)

var (
	ErrLicenseDeclined = errors.New("WireSock's license was not accepted")
	ErrWingetMissing   = errors.New("winget is not available")
)

// InstallError means winget ran but WireSock is still not usable.
type InstallError struct {
	Code uint32
}

func (e *InstallError) Error() string {
	return fmt.Sprintf("WireSock could not be installed (winget code 0x%X)", e.Code)
}

// UninstallError means winget could not remove WireSock.
type UninstallError struct {
	Code uint32
}

func (e *UninstallError) Error() string {
	return fmt.Sprintf("WireSock could not be removed (winget code 0x%X)", e.Code)
}

// Client is the installed wiresock-client.exe.
type Client struct {
	Path    string
	Version string
}

// Installer finds and installs the client. Find returns false when it is not
// installed. Install returns ErrWingetMissing or an InstallError. It reports
// every stage that it reaches.
type Installer interface {
	Find() (Client, bool, error)
	Install(report func(Stage)) error
}

// Stage is how far an installation is.
type Stage int

const (
	Searching Stage = iota
	Downloading
	Installing
)

// Ensure returns the client and whether this call installed it. It installs
// only after acceptLicense returns true.
func Ensure(system Installer, acceptLicense func() (bool, error), report func(Stage)) (client Client, installed bool, err error) {
	client, found, err := system.Find()
	if err != nil || found {
		return client, false, err
	}
	accepted, err := acceptLicense()
	if err != nil {
		return Client{}, false, err
	}
	if !accepted {
		return Client{}, false, ErrLicenseDeclined
	}
	if err := system.Install(report); err != nil {
		return Client{}, false, err
	}
	client, found, err = system.Find()
	if err != nil {
		return Client{}, false, err
	}
	if !found {
		return Client{}, false, &InstallError{}
	}
	return client, true, nil
}
