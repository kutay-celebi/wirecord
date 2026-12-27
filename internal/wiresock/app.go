package wiresock

import (
	"errors"
	"strings"
)

var (
	ErrAppKept      = errors.New("the WireSock app was left connected")
	ErrAppConnected = errors.New("the WireSock app did not disconnect")
)

// AppState tells whether the WireSock app holds the connection that wirecord's
// service needs.
type AppState int

const (
	AppUnknown AppState = iota
	AppAbsent
	AppDisconnected
	AppConnected
)

// App is the WireSock desktop app. Disconnect waits until the app has let go
// of the connection or a time limit passes.
type App interface {
	State() AppState
	Disconnect() error
}

// ReleaseApp makes the connection available to wirecord's service. It asks
// before disconnecting the app, also when it cannot tell whether the app is
// connected. It returns true when it disconnected the app.
func ReleaseApp(app App, acceptDisconnect func(AppState) (bool, error)) (bool, error) {
	state := app.State()
	if state == AppAbsent || state == AppDisconnected {
		return false, nil
	}
	accepted, err := acceptDisconnect(state)
	if err != nil {
		return false, err
	}
	if !accepted {
		return false, ErrAppKept
	}
	if err := app.Disconnect(); err != nil {
		return false, err
	}
	// An unknown state is not an error: starting the service will show it.
	if app.State() == AppConnected {
		return false, ErrAppConnected
	}
	return true, nil
}

// readAppState compares the output of the app's list and status commands. The
// text depends on the Windows language, but every state in which the app holds
// or changes a connection names the profile, and "not connected" does not.
// Without a readable profile list the state stays unknown.
func readAppState(list, status string) AppState {
	if strings.TrimSpace(status) == "" {
		return AppUnknown
	}
	state := AppUnknown
	for line := range strings.Lines(list) {
		profile, ok := strings.CutPrefix(line, " - ")
		if profile = strings.TrimSpace(profile); !ok || profile == "" {
			continue
		}
		if strings.Contains(status, profile) {
			return AppConnected
		}
		state = AppDisconnected
	}
	return state
}
