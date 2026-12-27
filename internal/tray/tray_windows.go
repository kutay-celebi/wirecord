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
func Run(labels Labels, events chan<- Event, work func(show func(Look))) error {
	panel, err := openWindow(labels, events)
	if err != nil {
		return err
	}
	systray.SetOnTapped(panel.toggle)
	systray.SetOnSecondaryTapped(panel.toggle)
	systray.Run(func() {
		show := func(look Look) {
			systray.SetIcon(icons[look.State])
			systray.SetTooltip("wirecord: " + look.Status)
			panel.setLook(look)
		}
		go func() {
			work(show)
			panel.finish()
			systray.Quit()
		}()
	}, func() {})
	time.Sleep(removeTime)
	return nil
}
