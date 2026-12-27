package tray

import (
	"os"
	"testing"
	"time"
)

func TestIconData(t *testing.T) {
	for state, file := range icons {
		i := trayIcon{}
		if i.picture(state) == 0 || i.picture(state) != i.pictures[state] {
			t.Errorf("no picture for state %d out of %d bytes", state, len(file))
		}
	}
	var field [8]uint16
	fill(field[:], "Çok uzun bir yazı")
	if field[0] != 'Ç' || field[6] == 0 || field[7] != 0 {
		t.Errorf("the text became %v", field)
	}
}

// TestIcon shows the real icon for a few seconds.
func TestIcon(t *testing.T) {
	if os.Getenv("WIRECORD_SHOW_ICON") == "" {
		t.Skip("WIRECORD_SHOW_ICON is not set")
	}
	w, err := openWindow(Labels{Reconnect: "Reconnect", Disconnect: "Disconnect", Autostart: "Open at startup", Close: "Close"}, make(chan Event))
	if err != nil {
		t.Fatal(err)
	}
	shown := func() bool {
		const modify = 1
		data := w.icon.data
		return w.icon.call(modify, &data) // Only a shown icon can be modified.
	}
	for state := Busy; state <= Off; state++ {
		w.show(Look{State: state, Status: "Test", Update: "Get version 0.2.0"})
		time.Sleep(500 * time.Millisecond)
		if !shown() {
			t.Errorf("no icon for state %d", state)
		}
	}
	data := w.icon.data
	if !w.icon.call(2, &data) || shown() {
		t.Error("the icon is still there")
	}
	_, _, _ = sendMessage.Call(w.handle, uintptr(w.taskbarCreated), 0, 0)
	if !shown() {
		t.Error("the icon does not come back with the taskbar")
	}

	// Something outside asks the program to end.
	w.post(wmClose)
	<-w.done
	if shown() {
		t.Error("the icon stays after the program was asked to end")
	}
}
