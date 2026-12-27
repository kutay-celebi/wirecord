package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"wirecord/internal/i18n"
	"wirecord/internal/probe"
	"wirecord/internal/profile"
)

// connectLimit is how long one masking may take to connect. A working tunnel
// needed three to four seconds in tests.
const connectLimit = 15 * time.Second

// Windows needs a moment to use the DNS rule for Discord, and a program may
// cache the wrong address again just before the tunnel takes over the queries.
const (
	dnsTries    = 5
	dnsInterval = time.Second
)

// tunnel is the part of the computer that connect changes.
type tunnel interface {
	// Configure writes the configuration that the next start uses.
	Configure(profile.Masking) error
	Restart() error
	Stop() error
	FlushDNS() error
	Check() (probe.Result, error)
	SaveMasking(profile.Masking) error
}

// connectError means that WARP did not answer with any masking.
type connectError struct {
	tried []profile.Masking
}

func (e *connectError) Error() string { return fmt.Sprintf("no connection with %v", e.tried) }

// connect starts the tunnel with the first masking that reaches WARP and saves
// it. saved is the masking from the last time, if any. When connect fails, it
// stops the tunnel and leaves saved in place for the next start.
func (a *app) connect(t tunnel, saved profile.Masking) (result probe.Result, err error) {
	defer func() {
		if err != nil {
			err = errors.Join(err, t.Stop(), t.Configure(cmp.Or(saved, profile.Plain)))
		}
	}()
	for i, masking := range profile.Steps {
		if i > 0 {
			a.print(i18n.MaskingTry, maskingName(profile.Steps[i-1]), maskingName(masking))
		}
		if err := t.Configure(masking); err != nil {
			return probe.Result{}, err
		}
		result, err := attempt(t)
		if err != nil {
			return probe.Result{}, err
		}
		if result.Warp != probe.WarpOn {
			continue
		}
		if err := t.SaveMasking(masking); err != nil {
			return probe.Result{}, err
		}
		if masking != profile.Plain {
			a.print(i18n.MaskingUsed, maskingName(masking))
		}
		return result, nil
	}
	return probe.Result{}, &connectError{tried: profile.Steps}
}

// attempt starts the tunnel with the configuration that is in place.
func attempt(t tunnel) (probe.Result, error) {
	if err := t.Restart(); err != nil {
		return probe.Result{}, err
	}
	return waitForDiscord(t)
}

// waitForDiscord clears old DNS answers until this computer finds Discord.
func waitForDiscord(t interface {
	FlushDNS() error
	Check() (probe.Result, error)
}) (probe.Result, error) {
	if err := t.FlushDNS(); err != nil {
		return probe.Result{}, err
	}
	result, err := probe.Wait(connectLimit, t.Check)
	for try := 1; try < dnsTries && err == nil && result.Discord == probe.DiscordDNS; try++ {
		time.Sleep(dnsInterval)
		if err := t.FlushDNS(); err != nil {
			return probe.Result{}, err
		}
		result, err = t.Check()
	}
	return result, err
}

func maskingName(masking profile.Masking) i18n.Key {
	return map[profile.Masking]i18n.Key{
		profile.Plain: i18n.MaskingPlain,
		profile.Junk:  i18n.MaskingJunk,
		profile.QUIC:  i18n.MaskingQUIC,
	}[masking]
}

// probeTunnel is the hidden command that the copy in Program Files runs.
func probeTunnel(a *app) error {
	return json.NewEncoder(a.out).Encode(probe.Tunnel(context.Background()))
}
