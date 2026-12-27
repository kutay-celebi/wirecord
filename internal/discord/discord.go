package discord

import (
	"fmt"
	"strings"
)

// User is a Windows account.
type User struct {
	SID  string
	Name string
}

// Target is the user whose Discord is tunneled.
type Target struct {
	User
	// NeedsConfirmation is set when the command does not run as the user who
	// is signed in, so the choice could surprise them.
	NeedsConfirmation bool
}

// SelectTarget picks the signed-in user, never the administrator who only
// approved the command.
func SelectTarget(running, signedIn User) Target {
	return Target{User: signedIn, NeedsConfirmation: running.SID != signedIn.SID}
}

// PathError means a folder cannot be written to WireSock's comma separated
// application list.
type PathError struct {
	Path string
}

func (e *PathError) Error() string {
	return fmt.Sprintf("%s contains a comma", e.Path)
}

// Folders are the install folders of Discord Stable, PTB and Canary. All are
// returned whether they exist or not, so a version installed later is tunneled
// without another setup. They include every app version and the updaters.
func Folders(profileDir string) ([]string, error) {
	if strings.Contains(profileDir, ",") {
		return nil, &PathError{Path: profileDir}
	}
	local := strings.TrimRight(profileDir, `\`) + `\AppData\Local\`
	return []string{local + "Discord", local + "DiscordPTB", local + "DiscordCanary"}, nil
}

// Installed returns the folders that hold an installed Discord. hasMatch
// reports whether a file pattern matches anything.
func Installed(folders []string, hasMatch func(pattern string) bool) []string {
	var installed []string
	for _, folder := range folders {
		if hasMatch(folder + `\app-*`) {
			installed = append(installed, folder)
		}
	}
	return installed
}
