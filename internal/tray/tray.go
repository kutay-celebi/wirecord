// Package tray shows wirecord's icon and menu in the notification area of
// Windows.
package tray

import "errors"

// Command is the hidden wirecord command that shows the icon.
const Command = "tray"

// ErrStillOpen means that the tray app did not close when it was asked to.
var ErrStillOpen = errors.New("the tray app did not close")

// State is what the icon shows.
type State int

const (
	Busy State = iota
	Connected
	NoConnection
	Paused
	Off
)

// Look is everything the user sees. Status is the first line of the menu and
// the text at the icon.
type Look struct {
	State     State
	Locked    bool // The menu cannot be used until the state changes.
	Status    string
	Reconnect bool // The menu offers to connect.
	Autostart bool // The mark at the menu item.
}

// Event is something the app has to react to.
type Event int

const (
	Reconnect Event = iota
	ToggleAutostart
	Close
	// Opened means that wirecord was opened again while its icon is shown.
	Opened
	// Quit means that another wirecord process needs the icon to go. The tunnel
	// stays as it is.
	Quit
)

// Labels are the texts of the menu items.
type Labels struct {
	Reconnect, Autostart, Close string
}
