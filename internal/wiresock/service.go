package wiresock

import (
	"errors"
	"regexp"
	"strings"
)

// ServiceName is fixed by WireSock, so other tools can own the service too.
const ServiceName = "wiresock-client-service"

var (
	ErrServiceKept = errors.New("another program's WireSock service was not replaced")
	// ErrBusy means another WireSock client still holds the connection.
	ErrBusy = errors.New("another WireSock client is running")
)

// StartError means Windows could not start the service. The usual reason is
// that the WireSock app is connected.
type StartError struct {
	Err error
}

func (e *StartError) Error() string { return "the WireSock service did not start: " + e.Err.Error() }
func (e *StartError) Unwrap() error { return e.Err }

// ServiceInfo describes the service as Windows sees it.
type ServiceInfo struct {
	Exists bool
	// Running is also set while the service starts or stops.
	Running bool
	// Command is the command line Windows starts.
	Command string
	PID     uint32
}

// The name must stand alone, because -fallback-config ends the same way.
var configArgument = regexp.MustCompile(`(?i)(?:^|\s)-config\s+(?:"([^"]*)"|(\S+))`)

// Config is the configuration file the service uses, or its whole command line
// when there is no such file.
func (s ServiceInfo) Config() string {
	match := configArgument.FindStringSubmatch(s.Command)
	if match == nil {
		return s.Command
	}
	return match[1] + match[2]
}

// Uses reports whether the service runs the given configuration file, which is
// how wirecord recognizes its own service.
func (s ServiceInfo) Uses(config string) bool {
	return s.Exists && strings.EqualFold(s.Config(), config)
}

// Claim returns nil when wirecord may install its service. If the service
// belongs to another program, it asks first and shows that program's file.
func Claim(found ServiceInfo, config string, acceptReplace func(otherConfig string) (bool, error)) error {
	if !found.Exists || found.Uses(config) {
		return nil
	}
	accepted, err := acceptReplace(found.Config())
	if err != nil {
		return err
	}
	if !accepted {
		return ErrServiceKept
	}
	return nil
}
