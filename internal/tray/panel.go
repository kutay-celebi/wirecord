package tray

import (
	"math"
	"slices"
	"strings"
)

// Sizes of the panel. Its height depends on the state.
const (
	panelWidth = 300
	margin     = 26 // Room for the shadow.
	shadowDrop = 5
	notch      = 16
	padding    = 20

	sceneHeight  = 132
	headerHeight = 170 // The scene and the status.
	detailLine   = 17
	detailLines  = 3
	rowHeight    = 40
	rowsMargin   = 9

	downloadRadius = 9.0
	downloadRoom   = 2*downloadRadius + 9

	windowWidth = panelWidth + 2*margin
	// The fifth row is never there together with details.
	windowHeight = headerHeight + detailLines*detailLine + 2*rowsMargin + 4*rowHeight + 2*margin
)

// The disk and the wire of the logo, whose drawing is 512 units wide.
const (
	logoScale  = 0.25
	diskRadius = 200 * logoScale
	wireWidth  = 7

	plugLength = 27 // From the end of the cable to the collar that stops at the disk.
	pullOut    = 26
	plugIn     = 20
	grip       = 20
	clickRange = 5 // The pointer moves no further than this during a click.
)

var (
	disk  = point{184, 78}
	wireY = disk.y + (196-256)*logoScale
	jack  = point{disk.x - 227*logoScale, wireY}
	exit  = point{disk.x + 227*logoScale, wireY}
	seat  = point{jack.x - plugLength, wireY}

	// Discord's cable comes from the left. There is enough of it to lie on the
	// floor when it is unplugged.
	cableStart = point{-70, 112}
	cableFloor = 119.0
	cableRest  = point{70, 119}
)

// scene is what the picture shows.
type scene int

const (
	unplugged scene = iota
	waiting         // Unplugged, but wirecord tries again by itself.
	trying
	broken
	connected
)

func (s scene) plugged() bool { return s >= trying }

type row struct {
	event  Event
	label  string
	shown  bool
	height float64 // 0 to 1
}

// panel is the menu without its window. Times are in seconds and points are in
// units of the design, from the upper left corner of the window.
type panel struct {
	send    func(Event)
	version string
	canvas  *canvas
	still   bool // The user does not want animations.
	below   bool // The icon is above the panel.
	icon    float64

	look   Look
	scene  scene
	acting bool // The app works on what the user chose last.
	action Event
	sent   bool // The app has not reacted yet.

	rows     []row
	selected int  // -1 when nothing is.
	pressed  int  // The row that the mouse button went down on, or -1.
	onDisk   bool // The mouse button went down on the disk.
	settled  bool // The pointer is still on what was chosen last, so it previews nothing.
	marker   struct{ y, width float64 }
	details  float64 // Lines, while the header changes its height.
	switched float64
	headline float64 // 0 to 1 while the status appears.

	cable, exit *cable
	plugAngle   float64
	seated      bool
	held, out   bool // out is a plug that the user holds outside of the disk.
	dragged     bool // The user has moved the plug and not just clicked it.
	grabbed     point
	hand        point
	flood       float64

	clock  float64
	behind float64 // Time for which the cables have not moved yet.
	reveal float64
	closed bool
}

func newPanel(labels Labels, scale float64, send func(Event)) *panel {
	p := &panel{
		send:    send,
		version: labels.Version,
		canvas:  newCanvas(windowWidth, windowHeight, scale),
		rows: []row{
			{event: Reconnect, label: labels.Reconnect},
			{event: Disconnect, label: labels.Disconnect},
			{event: Update},
			{event: ToggleAutostart, label: labels.Autostart, shown: true, height: 1},
			{event: Close, label: labels.Close, shown: true, height: 1},
		},
		selected: -1,
		pressed:  -1,
	}
	p.hangCables()
	return p
}

func (p *panel) hangCables() {
	const slack = 1.12
	reach := seat.sub(cableStart).length() * slack
	p.cable = newCable(cableStart, cableRest, reach, 20)
	p.cable.rest = cableRest
	p.exit = newCable(exit.sub(point{4, 0}), point{panelWidth + 16, exit.y + 26}, 82, 9)
	if p.scene.plugged() {
		p.cable.end = seat
	}
	p.cable.pinned = p.scene.plugged()
	p.seated = p.cable.pinned
	for range 4 * ticks {
		p.stepCables()
	}
}

// open starts the panel at the icon, which is at x.
func (p *panel) open(x float64, below, still bool) {
	p.icon, p.below, p.still = min(max(x-margin, 0), panelWidth), below, still
	p.closed, p.held, p.out = false, false, false
	p.selected, p.pressed, p.marker.width = -1, -1, 0
	p.onDisk, p.settled, p.hand = false, false, nowhere
	p.reveal, p.flood = 0, 0
	p.headline = 0
	p.settleSizes()
	p.hangCables()
	if still {
		p.finish()
	}
}

func (p *panel) close() {
	p.closed = true
	p.letGo()
	if p.still {
		p.reveal = 0
	}
}

// gone reports whether nothing is visible any more.
func (p *panel) gone() bool { return p.closed && p.reveal <= 0 }

func (p *panel) setLook(look Look) {
	if look.Status != p.look.Status {
		p.headline = 0
	}
	p.look, p.sent = look, false
	if look.State != Busy {
		p.acting = false
	}
	if look.Locked {
		p.letGo()
	}
	p.offerUpdate(look.Update)
	if !look.Locked {
		p.offer(look)
	}
	p.setScene()
	if p.still {
		p.finish()
	}
}

// offerUpdate keeps the text of a row that is going away.
func (p *panel) offerUpdate(label string) {
	i := slices.IndexFunc(p.rows, func(r row) bool { return r.event == Update })
	p.rows[i].shown = label != ""
	if label != "" {
		p.rows[i].label = label
	} else if p.selected == i {
		p.selected = -1
	}
}

// offer shows the rows that fit the state. While the app works, the rows stay
// as they are.
func (p *panel) offer(look Look) {
	connect, disconnect := 0, 1
	p.rows[connect].shown, p.rows[disconnect].shown = look.Reconnect, look.Disconnect
	if p.selected < 0 || p.rows[p.selected].shown {
		return
	}
	// The other row takes the place of the hidden one.
	p.selected = connect + disconnect - p.selected
	if !p.rows[p.selected].shown {
		p.selected = -1
	}
}

func (p *panel) setScene() {
	switch {
	case p.acting && (p.action == Close || p.action == Disconnect):
		p.scene = unplugged
	case p.acting && p.action == ToggleAutostart:
		// Saving does not touch the tunnel.
	case p.acting || p.look.State == Busy:
		p.scene = trying
	default:
		p.scene = map[State]scene{Connected: connected, NoConnection: broken, Paused: waiting, Off: unplugged}[p.look.State]
	}
}

func (p *panel) ready() bool { return !p.closed && !p.sent && !p.look.Locked }

func (p *panel) choose(event Event) {
	if !p.ready() {
		return
	}
	if event == Update {
		// The browser opens, and nothing changes here.
		p.send(event)
		p.close()
		return
	}
	p.acting, p.action, p.sent, p.settled = true, event, true, true
	p.setScene()
	p.send(event)
	if p.still {
		p.finish()
	}
}

// toggle is what a click on the plug or the disk does.
func (p *panel) toggle() Event {
	if p.scene.plugged() {
		return Disconnect
	}
	return Reconnect
}

// previewed is what the pointer is on, if the picture should show what it does.
func (p *panel) previewed() (event Event, ok bool) {
	switch {
	case !p.ready() || p.settled || p.held:
		return 0, false
	case p.selected >= 0:
		return p.rows[p.selected].event, true
	default:
		return p.toggle(), overDisk(p.hand)
	}
}

// Input

// nowhere is where the pointer is when it is not on the panel.
var nowhere = point{-1000, -1000}

func overDisk(at point) bool { return at.sub(disk).length() < diskRadius }

func (p *panel) move(at point) {
	at = at.sub(p.corner())
	if p.held {
		p.drag(at)
		return
	}
	if speed := at.sub(p.hand); speed.length() < 40 && !p.still {
		p.exit.push(at, speed, 24)
	}
	p.point(at, p.rowAt(at))
}

func (p *panel) point(at point, row int) {
	if row != p.selected || overDisk(at) != overDisk(p.hand) {
		p.settled = false
	}
	p.hand, p.selected = at, row
}

func (p *panel) leave() {
	if !p.held {
		p.point(nowhere, -1)
	}
}

func (p *panel) press(at point) {
	at = at.sub(p.corner())
	p.hand, p.pressed = at, p.rowAt(at)
	p.held, p.dragged, p.grabbed = p.ready() && p.overPlug(at), false, at
	p.onDisk = !p.held && overDisk(at)
}

func (p *panel) release(at point) {
	at = at.sub(p.corner())
	if p.held {
		chosen := p.out || !p.dragged
		p.held = false
		if chosen {
			p.choose(p.toggle())
		}
		p.out = false
		return
	}
	if p.onDisk && overDisk(at) {
		p.choose(p.toggle())
		return
	}
	if i := p.rowAt(at); i >= 0 && i == p.pressed {
		p.choose(p.rows[i].event)
	}
}

// letGo puts a plug back that the user has pulled out but not dropped.
func (p *panel) letGo() { p.held, p.out = false, false }

func (p *panel) drag(at point) {
	p.hand = at
	p.dragged = p.dragged || at.sub(p.grabbed).length() > clickRange
	distance := p.heldAt().sub(seat).length()
	switch {
	case p.scene.plugged() && !p.out:
		p.out = distance > pullOut
	case distance < plugIn:
		p.held, p.out = false, false
		if !p.scene.plugged() || p.scene == broken {
			p.choose(Reconnect)
		}
	}
}

// heldAt is where the end of the cable goes while the user holds the plug.
func (p *panel) heldAt() point {
	at := p.hand.sub(point{plugLength / 2, 0})
	return point{min(max(at.x, 8), panelWidth-plugLength), min(max(at.y, 12), cableFloor)}
}

func (p *panel) overPlug(at point) bool {
	middle := p.cable.last().at.add(point{math.Cos(p.plugAngle), math.Sin(p.plugAngle)}.times(plugLength / 2))
	return at.sub(middle).length() < grip
}

// onSwitch reports whether the pointer is on the plug or the disk.
func (p *panel) onSwitch() bool {
	return p.held || p.ready() && (p.overPlug(p.hand) || overDisk(p.hand))
}

type key int

const (
	keyUp key = iota
	keyDown
	keyChoose
	keyClose
)

func (p *panel) typed(k key) {
	switch k {
	case keyUp, keyDown:
		p.settled = false
		step := 1
		if k == keyUp {
			step = len(p.rows) - 1
			p.selected = max(p.selected, 0)
		}
		for range p.rows {
			p.selected = (p.selected + step) % len(p.rows)
			if p.rows[p.selected].shown {
				return
			}
		}
	case keyChoose:
		if p.selected >= 0 {
			p.choose(p.rows[p.selected].event)
		}
	case keyClose:
		p.close()
	}
}

// Layout

func (p *panel) status() (headline string, details []string) {
	headline, detail, _ := strings.Cut(p.look.Status, ": ")
	return headline, p.wrap(detail)
}

func (p *panel) wrap(text string) (lines []string) {
	for word := range strings.FieldsSeq(text) {
		if last := len(lines) - 1; last >= 0 && p.canvas.width(detailStyle, lines[last]+" "+word) <= panelWidth-2*padding {
			lines[last] += " " + word
		} else {
			lines = append(lines, word)
		}
	}
	return lines
}

func (p *panel) header() float64 { return headerHeight + p.details*detailLine }

func (p *panel) height() float64 {
	height := p.header() + 2*rowsMargin
	for _, r := range p.rows {
		height += r.height * rowHeight
	}
	return height
}

// corner is the upper left corner of the panel in the window.
func (p *panel) corner() point {
	if p.below {
		return point{margin, margin}
	}
	return point{margin, windowHeight - margin - p.height()}
}

func (p *panel) rowTop(i int) float64 {
	top := p.header() + rowsMargin
	for _, r := range p.rows[:i] {
		top += r.height * rowHeight
	}
	return top
}

func (p *panel) rowAt(at point) int {
	for i, r := range p.rows {
		top := p.rowTop(i)
		if r.shown && (box{0, top, panelWidth, top + rowHeight*r.height}).contains(at) {
			return i
		}
	}
	return -1
}

// Time

func (p *panel) step(seconds float64) {
	seconds = min(seconds, 0.1)
	if p.still {
		p.finish()
		return
	}
	p.clock += seconds
	near := func(value *float64, target, speed float64) {
		*value += (target - *value) * (1 - math.Exp(-speed*seconds))
		if math.Abs(target-*value) < 0.001 {
			*value = target
		}
	}
	if p.closed {
		p.reveal = max(p.reveal-seconds/0.16, 0)
	} else {
		p.reveal = min(p.reveal+seconds/0.34, 1)
	}
	if p.reveal > 0.5 {
		p.headline = min(p.headline+seconds/0.3, 1)
	}
	if p.scene == connected && p.seated && !p.out {
		p.flood = min(p.flood+seconds/0.8, 1)
	} else {
		p.flood = max(p.flood-seconds/0.3, 0)
	}
	_, details := p.status()
	near(&p.details, float64(len(details)), 18)
	for i := range p.rows {
		near(&p.rows[i].height, share(p.rows[i].shown), 18)
	}
	near(&p.switched, share(p.autostart()), 20)
	if p.selected >= 0 {
		if p.marker.width < 0.05 {
			p.marker.y = p.rowTop(p.selected)
		}
		near(&p.marker.y, p.rowTop(p.selected), 28)
	}
	near(&p.marker.width, share(p.selected >= 0 && p.ready()), 22)

	for p.behind += seconds; p.behind >= 1.0/ticks; p.behind -= 1.0 / ticks {
		p.stepCables()
	}
}

func (p *panel) stepCables() {
	target, pinned := seat, p.scene.plugged()
	preview, previewed := p.previewed()
	switch {
	case p.held && (p.out || !p.scene.plugged()):
		target, pinned = p.heldAt(), true
	case p.held:
		// The disk holds on to the plug until it is pulled hard enough.
		target = seat.to(p.heldAt(), 0.35)
	case !previewed:
	case p.seated && (preview == Disconnect || preview == Close):
		target.x -= 9
	case !pinned && preview == Reconnect:
		target, pinned = seat.add(point{-22, 9 + 2*math.Sin(p.clock*5)}), true
	}
	if pinned && !p.cable.pinned {
		p.cable.end = p.cable.last().at
	}
	p.cable.pinned = pinned
	p.cable.end = p.cable.end.to(target, 0.24)
	p.cable.step(cableFloor)

	seated := p.scene.plugged() && !p.out && p.cable.end.sub(seat).length() < 1.5
	if seated && !p.seated {
		// The disk takes the hit, so the cable behind it jumps.
		for i := range p.exit.parts {
			p.exit.parts[i].before.y += 3
		}
	}
	// A plug that is only loose keeps the connection.
	p.seated = seated || p.seated && p.scene.plugged() && !p.out
	p.exit.step(math.Inf(1))

	// The plug turns towards the disk as it gets close, and a hand holds it
	// steady.
	angle := p.cable.angle() * min(p.cable.last().at.sub(seat).length()/50, 1)
	if p.held {
		angle /= 2
	}
	p.plugAngle += math.Remainder(angle-p.plugAngle, 2*math.Pi) * 0.3
}

// finish skips all animations.
func (p *panel) finish() {
	p.reveal = share(!p.closed)
	p.headline = 1
	p.settleSizes()
	for range 2 * ticks {
		p.stepCables()
	}
	p.flood = share(p.scene == connected && !p.out)
}

func (p *panel) settleSizes() {
	_, details := p.status()
	p.details = float64(len(details))
	for i := range p.rows {
		p.rows[i].height = share(p.rows[i].shown)
	}
	p.switched = share(p.autostart())
	p.marker.width = share(p.selected >= 0)
	if p.selected >= 0 {
		p.marker.y = p.rowTop(p.selected)
	}
}

// autostart already shows the choice that the app is saving.
func (p *panel) autostart() bool {
	saving := p.acting && p.action == ToggleAutostart && (p.sent || p.look.Locked)
	return p.look.Autostart != saving
}

func share(on bool) float64 {
	if on {
		return 1
	}
	return 0
}
