package main

import "wirecord/internal/tray"

// showTray returns at once when wirecord already has an icon.
func showTray(labels tray.Labels, events chan tray.Event, work func(show func(tray.Look))) error {
	first, err := tray.Claim(events)
	if err != nil || !first {
		return err
	}
	tray.Run(labels, events, work)
	return nil
}
