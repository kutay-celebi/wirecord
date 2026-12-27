package tray

import (
	"math"
	"slices"
	"testing"

	"wirecord/internal/i18n"
)

var (
	on       = Look{State: Connected, Status: "Connected", Autostart: true, Disconnect: true}
	off      = Look{State: Off, Status: "Off", Autostart: true, Reconnect: true}
	noAnswer = Look{State: NoConnection, Status: "No connection", Autostart: true, Reconnect: true, Disconnect: true}
	busy     = Look{State: Busy, Status: "Connecting", Autostart: true, Locked: true}
)

type testPanel struct {
	*panel
	t    *testing.T
	sent []Event
}

func openPanel(t *testing.T, look Look) *testPanel {
	p := &testPanel{t: t}
	p.panel = newPanel(Labels{Reconnect: "Reconnect", Disconnect: "Disconnect", Autostart: "Open at startup", Close: "Close"}, 1,
		func(event Event) { p.sent = append(p.sent, event) })
	p.setLook(look)
	p.open(windowWidth/2, false, false)
	p.wait()
	return p
}

func (p *testPanel) wait() {
	for range 2 * ticks {
		p.step(1.0 / ticks)
	}
}

// in turns a point of the panel into one of the window.
func (p *testPanel) in(at point) point { return at.add(p.corner()) }

func (p *testPanel) row(event Event) int {
	return slices.IndexFunc(p.rows, func(r row) bool { return r.event == event })
}

func (p *testPanel) middle(event Event) point {
	return point{panelWidth / 2, p.rowTop(p.row(event)) + rowHeight/2}
}

func (p *testPanel) click(at point) {
	p.move(p.in(at))
	p.press(p.in(at))
	p.release(p.in(at))
}

func (p *testPanel) choose(event Event) { p.click(p.middle(event)) }

func (p *testPanel) plugMiddle() point {
	return p.cable.last().at.add(point{plugLength / 2, 0})
}

// pull moves the plug, but does not let it go.
func (p *testPanel) pull(path ...point) {
	at := p.plugMiddle()
	p.move(p.in(at))
	p.press(p.in(at))
	for _, next := range path {
		for i := range 11 {
			p.move(p.in(at.to(next, float64(i)/10)))
			p.step(1.0 / ticks)
		}
		at = next
	}
}

func (p *testPanel) drop() { p.release(p.in(p.hand)) }

func (p *testPanel) expect(events ...Event) {
	p.t.Helper()
	if !slices.Equal(p.sent, events) {
		p.t.Errorf("the panel sent %v, want %v", p.sent, events)
	}
	p.sent = nil
}

var (
	away   = point{40, 100}
	socket = seat.add(point{plugLength / 2, 0})
)

func TestPanelRows(t *testing.T) {
	p := openPanel(t, off)
	p.choose(ToggleAutostart)
	p.expect(ToggleAutostart)
	if p.autostart() {
		t.Error("the switch does not show what was chosen")
	}
	p.choose(Close)
	p.expect() // The app has not reacted yet.
	p.setLook(busy)
	p.choose(Close)
	p.expect()
	p.setLook(off)
	if !p.autostart() {
		t.Error("the switch does not go back when nothing was saved")
	}
	p.choose(Close)
	p.expect(Close)

	p = openPanel(t, on)
	start := p.in(point{20, 20})
	p.press(start)
	p.release(p.in(p.middle(Close)))
	p.expect()

	p = openPanel(t, noAnswer)
	if p.height() > windowHeight-2*margin {
		t.Error("the panel is higher than its window")
	}
	p.choose(Reconnect)
	p.expect(Reconnect)
}

// The rows to connect and disconnect are at the same place, so the pointer can
// stay there.
func TestRowTurnsTheTunnelOffAndOn(t *testing.T) {
	p := openPanel(t, on)
	at := p.middle(Disconnect)
	for range 2 {
		height := p.height()
		p.click(at)
		p.expect(Disconnect)
		p.setLook(busy)
		p.wait()
		if p.height() != height {
			t.Error("the rows move while the app works")
		}
		p.setLook(off)
		p.wait()
		if p.seated || p.selected != p.row(Reconnect) {
			t.Error("the panel does not offer to connect")
		}
		p.click(at)
		p.expect(Reconnect)
		p.setLook(busy)
		p.setLook(on)
		p.wait()
		if p.flood != 1 || p.selected != p.row(Disconnect) {
			t.Error("the panel does not offer to disconnect")
		}
	}
}

func TestClickOnThePicture(t *testing.T) {
	for name, at := range map[string]func(p *testPanel) point{
		"plug": func(p *testPanel) point { return p.plugMiddle() },
		"disk": func(*testPanel) point { return disk },
	} {
		p := openPanel(t, on)
		p.click(at(p))
		p.expect(Disconnect)
		p.setLook(busy)
		p.setLook(off)
		p.wait()
		if p.seated {
			t.Errorf("%s: the plug is still in the disk", name)
		}
		p.click(at(p))
		p.expect(Reconnect)
		p.setLook(busy)
		p.click(at(p))
		p.expect() // The app is still busy.
		p.setLook(on)
		p.wait()
		if p.flood != 1 {
			t.Errorf("%s: the picture does not show the connection", name)
		}
	}
	p := openPanel(t, on)
	p.press(p.in(disk))
	p.release(p.in(point{20, 20}))
	p.expect()
}

func TestPanelKeys(t *testing.T) {
	p := openPanel(t, on)
	p.typed(keyChoose)
	p.expect()
	for range 4 {
		p.typed(keyDown) // The last one starts again at the top.
	}
	p.typed(keyUp)
	p.typed(keyChoose)
	p.expect(Close)
	p.typed(keyClose)
	p.wait()
	if !p.gone() {
		t.Error("escape does not close the panel")
	}
}

func TestPointer(t *testing.T) {
	p := openPanel(t, on)
	p.move(p.in(p.plugMiddle()))
	if !p.onSwitch() || p.selected != -1 {
		t.Error("the pointer is not on the plug")
	}
	p.move(p.in(p.middle(Close)))
	if p.onSwitch() || p.selected != p.row(Close) {
		t.Error("the pointer is not on the last row")
	}
	p.wait()
	if out := seat.x - p.cable.end.x; out < 5 || !p.seated {
		t.Errorf("the plug shows what Close does by %v", out)
	}
	p.leave()
	if p.selected != -1 || p.onSwitch() {
		t.Error("the row stays selected without the pointer")
	}
}

func TestPullingThePlugDisconnects(t *testing.T) {
	p := openPanel(t, on)
	p.pull(away)
	p.expect() // Not before the user lets it go.
	p.drop()
	p.expect(Disconnect)
	p.wait()
	if p.seated || p.flood > 0 {
		t.Error("the picture still shows a connection")
	}
	// The tunnel could not be stopped.
	p.setLook(on)
	p.wait()
	if !p.seated || p.flood != 1 {
		t.Error("the plug did not go back")
	}
}

func TestPuttingThePlugBack(t *testing.T) {
	p := openPanel(t, on)
	p.pull(away, socket)
	p.drop()
	p.expect()

	p.pull(socket.sub(point{10, 0}))
	p.drop()
	p.expect()

	p = openPanel(t, on)
	p.pull(away)
	p.letGo() // For example because another window came up.
	p.drop()
	p.expect()

	p = openPanel(t, noAnswer)
	p.pull(away, socket)
	p.expect(Reconnect)
}

func TestPluggingInConnects(t *testing.T) {
	p := openPanel(t, off)
	p.pull(away)
	p.drop()
	p.expect()
	p.setLook(off)
	p.wait()
	p.pull(away, socket)
	p.expect(Reconnect)
	p.setLook(busy)
	p.setLook(on)
	p.wait()
	if !p.seated || p.flood != 1 {
		t.Error("the picture does not show the connection")
	}

	p = openPanel(t, busy)
	p.pull(away)
	p.drop()
	p.expect()
}

func TestDroppedPlugLiesFlat(t *testing.T) {
	for _, path := range [][]point{
		{{20, 20}}, {{20, 110}}, {{95, 118}}, {{60, 40}, {30, 118}}, {{280, 20}, {15, 60}}, {{120, 118}, {20, 118}, {60, 118}},
	} {
		p := openPanel(t, on)
		p.pull(path...)
		p.drop()
		p.wait()
		end := p.cable.last().at
		if end.y < cableFloor-1 || math.Abs(end.x-cableRest.x) > 12 || math.Abs(p.plugAngle) > 0.1 {
			t.Errorf("after %v the plug is at %v and turned by %.2f", path, end, p.plugAngle)
		}
	}
}

func TestPanelWithoutAnimations(t *testing.T) {
	p := openPanel(t, off)
	p.close()
	p.open(windowWidth/2, true, true)
	if p.reveal != 1 {
		t.Error("the panel does not open at once")
	}
	p.setLook(on)
	if !p.seated || p.flood != 1 || p.rows[0].height != 0 {
		t.Error("the panel does not show the connection at once")
	}
	p.close()
	if !p.gone() {
		t.Error("the panel does not close at once")
	}
}

func TestTextsFit(t *testing.T) {
	statuses := []i18n.Key{
		i18n.TrayConnected, i18n.TrayNoConnection, i18n.TrayPaused, i18n.TrayOff,
		i18n.TrayChecking, i18n.TrayConnecting, i18n.TrayClosing, i18n.TrayStopping, i18n.TraySaving,
	}
	const room = panelWidth - 2*padding
	for _, lang := range []i18n.Lang{i18n.English, i18n.Turkish} {
		p := newPanel(Labels{}, 1, nil)
		for _, key := range statuses {
			p.look.Status = lang.Text(key)
			headline, details := p.status()
			smallest := textStyle{display, headlineSizes[len(headlineSizes)-1]}
			if p.canvas.width(smallest, headline) > room || len(details) > detailLines {
				t.Errorf("%q does not fit", p.look.Status)
			}
			for _, letter := range p.look.Status {
				if _, ok := p.canvas.face(detailStyle).GlyphAdvance(letter); !ok {
					t.Errorf("the font has no %q", letter)
				}
			}
		}
		for _, key := range []i18n.Key{i18n.TrayReconnect, i18n.TrayDisconnect, i18n.TrayAutostart, i18n.TrayClose} {
			if p.canvas.width(rowStyle, lang.Text(key)) > room-50 {
				t.Errorf("%q does not fit", lang.Text(key))
			}
		}
	}
}

func TestDrawing(t *testing.T) {
	p := openPanel(t, on)
	p.draw()
	pixel := func(at point) [4]uint8 {
		at = p.in(at)
		return [4]uint8(p.canvas.image.Pix[p.canvas.image.PixOffset(int(at.x), int(at.y)):])
	}
	for name, want := range map[string]struct {
		at    point
		color [4]uint8
	}{
		"the header is red":   {point{150, 10}, [4]uint8{red.R, red.G, red.B, 255}},
		"the rows are dark":   {point{200, p.header() + 5}, [4]uint8{ink.R, ink.G, ink.B, 255}},
		"the notch is shadow": {point{panelWidth - 1, p.height() - 2}, [4]uint8{}},
	} {
		got := pixel(want.at)
		if want.color[3] == 0 {
			got[3] = 0
		}
		if got != want.color {
			t.Errorf("%s: %v", name, got)
		}
	}
	p.close()
	p.wait()
	p.draw()
	for i := 3; i < len(p.canvas.image.Pix); i += 4 {
		if p.canvas.image.Pix[i] > 0 && i/4/p.canvas.image.Rect.Dx() < windowHeight-margin-4 {
			t.Fatal("a closed panel is still visible")
		}
	}
}
