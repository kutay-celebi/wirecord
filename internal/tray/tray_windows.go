package tray

import (
	_ "embed"
	"time"

	"fyne.io/systray"
)

var (
	//go:embed icons/busy.ico
	busyIcon []byte
	//go:embed icons/connected.ico
	connectedIcon []byte
	//go:embed icons/no-connection.ico
	noConnectionIcon []byte
	//go:embed icons/paused.ico
	pausedIcon []byte
	//go:embed icons/off.ico
	offIcon []byte

	icons = map[State][]byte{
		Busy: busyIcon, Connected: connectedIcon, NoConnection: noConnectionIcon, Paused: pausedIcon, Off: offIcon,
	}
)

// removeTime lets Windows remove the icon before the process ends.
const removeTime = 200 * time.Millisecond

// Run shows the icon until work returns. show may be called from work.
func Run(labels Labels, events chan<- Event, work func(show func(Look))) {
	systray.Run(func() {
		status := systray.AddMenuItem("", "")
		status.Disable()
		systray.AddSeparator()
		reconnect := systray.AddMenuItem(labels.Reconnect, "")
		reconnect.Hide()
		autostart := systray.AddMenuItemCheckbox(labels.Autostart, "", false)
		closing := systray.AddMenuItem(labels.Close, "")
		forward(reconnect, Reconnect, events)
		forward(autostart, ToggleAutostart, events)
		forward(closing, Close, events)

		show := func(look Look) {
			systray.SetIcon(icons[look.State])
			systray.SetTooltip("wirecord: " + look.Status)
			status.SetTitle(look.Status)
			if look.Reconnect {
				reconnect.Show()
			} else {
				reconnect.Hide()
			}
			if look.Autostart {
				autostart.Check()
			} else {
				autostart.Uncheck()
			}
			// Not reconnect: enabling a hidden item would show it, and it is hidden
			// while the menu is locked.
			for _, item := range []*systray.MenuItem{autostart, closing} {
				if look.Locked {
					item.Disable()
				} else {
					item.Enable()
				}
			}
		}
		go func() {
			work(show)
			systray.Quit()
		}()
	}, func() {})
	time.Sleep(removeTime)
}

func forward(item *systray.MenuItem, event Event, events chan<- Event) {
	go func() {
		for range item.ClickedCh {
			events <- event
		}
	}()
}
