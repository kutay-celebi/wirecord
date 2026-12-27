package tray

import (
	"image/color"
	"math"
)

// The colors of the logo and the website.
var (
	ink   = color.NRGBA{0x0B, 0x0B, 0x0F, 0xFF}
	paper = color.NRGBA{0xF7, 0xF7, 0xF5, 0xFF}
	red   = color.NRGBA{0xFF, 0x3B, 0x47, 0xFF}

	wall   = color.NRGBA{0x22, 0x22, 0x2A, 0xFF} // Behind the disk while there is no connection.
	groove = color.NRGBA{0x2B, 0x2B, 0x33, 0xFF}
	border = color.NRGBA{0x3A, 0x3A, 0x45, 0xFF}
	quiet  = color.NRGBA{0xB4, 0xB4, 0xBC, 0xFF}
)

var (
	brandStyle  = textStyle{display, 14}
	detailStyle = textStyle{body, 12.5}
	rowStyle    = textStyle{body, 14}
)

// headlineSizes are tried until the status fits.
var headlineSizes = []float64{27, 24, 21, 18, 15}

// channel is the wire inside the disk.
var channel = func() []point {
	path := []point{{56, 196}, {97.5, 196}}
	arc := func(center point, radius, from, to float64) {
		const pieces = 14
		for i := range pieces + 1 {
			sin, cos := math.Sincos((from + (to-from)*float64(i)/pieces) * math.Pi / 180)
			path = append(path, center.add(point{cos, sin}.times(radius)))
		}
	}
	arc(point{97.5, 232}, 36, -90, -12.2)
	arc(point{180, 310}, 28, 167.8, 12.2)
	arc(point{256, 224}, 28, 192.2, 347.8)
	arc(point{332, 310}, 28, 167.8, 12.2)
	arc(point{414.5, 232}, 36, 192.2, 270)
	path = append(path, point{456, 196})
	for i, p := range path {
		path[i] = disk.add(p.sub(point{256, 256}).times(logoScale))
	}
	return path
}()

func easeOut(t float64) float64 { return 1 - (1-t)*(1-t)*(1-t) }

func (p *panel) draw() {
	c := p.canvas
	c.clear()
	corner := p.corner()
	c.origin.X, c.origin.Y = int(math.Round(corner.x*c.scale)), int(math.Round(corner.y*c.scale))

	height := p.height()
	c.fill(box{0, 0, panelWidth, height}, ink)
	p.drawHeader()
	p.drawRows()

	// The panel grows out of a wire that starts at the icon.
	wide := easeOut(min(p.reveal/0.45, 1))
	high := easeOut(min(max((p.reveal-0.3)/0.7, 0), 1))
	visible := box{p.icon * (1 - wide), 0, p.icon + (panelWidth-p.icon)*wide, max(height*high, 3)}
	if !p.below {
		visible.top, visible.bottom = height-visible.bottom, height
	}
	if high < 1 {
		c.fill(visible, faded(red, 1-high))
	}
	size := min(notch, visible.bottom-visible.top)
	outline := notched(visible, size, size)
	c.fill(box{0, 0, panelWidth, height}, faded(border, high), func(at point) float64 { return -1/c.scale - outline(at) })
	c.keep(box{0, 0, panelWidth, height}, outline)
	middle := point{(visible.left + visible.right) / 2, (visible.top+visible.bottom)/2 + shadowDrop}
	c.shadow(visible.grow(margin), slab(middle, visible.right-visible.left, visible.bottom-visible.top, size, 0), margin-shadowDrop, 0.55*high)
}

func (p *panel) drawHeader() {
	c := p.canvas
	area := box{0, 0, panelWidth, p.header()}
	c.fill(area, wall)
	// Everything changes its color exactly where the red ends.
	flooded := circle(jack, easeOut(p.flood)*(panelWidth+30)-1)
	dry := outside(flooded)
	if p.flood > 0 {
		c.fill(area, red, flooded)
	}
	c.text(brandStyle, "wirecord", point{padding, 32}, paper, dry)
	c.text(brandStyle, "wirecord", point{padding, 32}, ink, flooded)
	c.text(detailStyle, p.version, point{p.versionLeft(), 32}, quiet, dry)
	c.text(detailStyle, p.version, point{p.versionLeft(), 32}, faded(ink, 0.7), flooded)

	p.drawScene(area, dry, flooded)

	headline, details := p.status()
	style := textStyle{typeface: display}
	for _, style.size = range headlineSizes {
		if c.width(style, headline) <= panelWidth-2*padding {
			break
		}
	}
	appear := easeOut(p.headline)
	left := padding - 10*(1-appear)
	c.text(style, headline, point{left, sceneHeight + 23}, faded(paper, appear), dry)
	c.text(style, headline, point{left, sceneHeight + 23}, faded(ink, appear), flooded)
	for i, line := range details {
		c.text(detailStyle, line, point{left, sceneHeight + 44 + float64(i)*detailLine}, faded(quiet, appear*p.details/float64(len(details))))
	}
}

// versionLeft is behind the name.
func (p *panel) versionLeft() float64 { return padding + p.canvas.width(brandStyle, "wirecord") + 7 }

func (p *panel) drawScene(area box, dry, flooded shape) {
	c := p.canvas
	const stub = 46 * logoScale
	out := p.exit.path()
	c.line([]point{{jack.x + stub/2, wireY}, disk}, stub, ink, area)
	c.line(out, wireWidth, border, area)
	c.line(out, wireWidth, paper, area, flooded)
	c.line([]point{disk, {exit.x - stub/2, wireY}}, stub, groove, area)
	c.fill(box{disk.x, disk.y, disk.x, disk.y}.grow(diskRadius+1), ink, circle(disk, diskRadius))
	c.line(channel, stub, groove, area)

	p.drawSignal(area, stub)
	if !p.seated {
		p.drawPulse(area)
	}

	c.line(p.cable.path(), wireWidth, red, area, dry)
	c.line(p.cable.path(), wireWidth, paper, area, flooded)
	if p.scene == connected && p.flood > 0.6 {
		p.drawPackets(p.cable.path(), red, area)
		p.drawPackets(channel, red, area)
		p.drawPackets(out, red, area)
	}
	p.drawPlug(dry, flooded)
}

// drawSignal shows how far the signal gets through the disk.
func (p *panel) drawSignal(area box, width float64) {
	c := p.canvas
	whole := length(channel)
	from, to, signal := 0.0, 0.0, paper
	switch p.scene {
	case connected:
		to = whole * easeOut(min(p.flood*1.6, 1))
	case trying:
		if !p.seated {
			return
		}
		head := whole * 1.5 * math.Mod(p.clock/1.1, 1)
		if p.still {
			head = whole * 0.7
		}
		from, to = max(head-whole*0.5, 0), min(head, whole)
	case broken:
		// The signal arrives, but gets lost on its way.
		to, signal = whole*0.46, red
		if !p.still && math.Sin(p.clock*23)+math.Sin(p.clock*7.3) > 0.9 {
			signal = faded(red, 0.35)
		}
	case waiting:
		// It sleeps in the middle of the disk.
		from, to = whole*0.36, whole*0.64
		signal = faded(paper, 0.45-0.3*math.Cos(p.clock*2.2))
	case unplugged:
		if p.flood == 0 {
			return
		}
		from, to = whole*(1-p.flood), whole
	}
	if to > from {
		c.line(cut(channel, from, to), width, signal, area)
	}
}

// drawPulse shows where the plug goes.
func (p *panel) drawPulse(area box) {
	c := p.canvas
	c.fill(box{jack.x, wireY, jack.x, wireY}.grow(8), red, circle(point{jack.x + 6, wireY}, 2.6))
	if p.still || p.scene.plugged() && !p.out {
		return
	}
	strength := 0.7
	if event, ok := p.previewed(); p.held || ok && event == Reconnect {
		strength = 1
	}
	for i := range 2 {
		age := math.Mod(p.clock/1.8+float64(i)/2, 1)
		radius := 5 + 22*easeOut(age)
		c.fill(box{jack.x, wireY, jack.x, wireY}.grow(35), faded(red, strength*(1-age)), ring(point{jack.x + 6, wireY}, radius, 1+strength))
	}
}

func (p *panel) drawPackets(path []point, packet color.NRGBA, area box) {
	const gap = 19
	whole := length(path)
	shift := math.Mod(p.clock*46, gap)
	for at := shift; at < whole; at += gap {
		if spot := cut(path, at, at+0.1); len(spot) > 1 {
			p.canvas.line(spot, 3, packet, area)
		}
	}
}

func (p *panel) drawPlug(dry, flooded shape) {
	c, end := p.canvas, p.cable.last().at
	sin, cos := math.Sincos(p.plugAngle)
	part := func(x, width, height, radius float64, ink color.NRGBA, shapes ...shape) {
		center := end.add(point{cos, sin}.times(x + width/2))
		c.fill(box{center.x, center.y, center.x, center.y}.grow(width+height), ink, append(shapes, slab(center, width, height, radius, p.plugAngle))...)
	}
	// Inside the disk the tip is not visible.
	if !p.seated {
		part(plugLength-3, 13, 6, 2, quiet)
	}
	part(-5, 28, 21, 6, ink)
	part(-3, 24, 17, 4.5, red, dry)
	part(-3, 24, 17, 4.5, paper, flooded)
	part(plugLength-7, 6, 14, 1.5, ink)
	for i := range 3 {
		part(3+float64(i)*4.5, 1.6, 9, 0.8, faded(ink, 0.55))
	}
}

func (p *panel) drawRows() {
	c := p.canvas
	const inset = 8
	marker := notched(box{inset, p.marker.y + 1, inset + (panelWidth-2*inset)*p.marker.width, p.marker.y + rowHeight - 1}, 0, 11)
	area := box{0, p.marker.y, panelWidth, p.marker.y + rowHeight}
	if p.marker.width > 0 {
		c.fill(area, paper, marker)
	}
	strength := 1.0
	if !p.ready() {
		strength = 0.45
	}
	for i, r := range p.rows {
		top := p.rowTop(i)
		alpha := strength * r.height * r.height
		middle := top + rowHeight*r.height/2
		left := float64(padding)
		if r.event == Update {
			p.drawDownload(point{left + downloadRadius, middle}, alpha)
			left += downloadRoom
		}
		// The text changes its color exactly where the marker is.
		c.text(rowStyle, r.label, point{left, middle + 5}, faded(paper, alpha), outside(marker))
		c.text(rowStyle, r.label, point{left, middle + 5}, faded(ink, alpha), marker)
		if r.event == ToggleAutostart {
			p.drawSwitch(point{panelWidth - padding - 17, middle}, alpha, marker)
		}
	}
}

// drawDownload makes the row of a new version look different from the others.
func (p *panel) drawDownload(center point, alpha float64) {
	c := p.canvas
	area := box{center.x, center.y, center.x, center.y}.grow(downloadRadius + 1)
	at := func(x, y float64) point { return center.add(point{x, y}) }
	c.fill(area, faded(red, alpha), circle(center, downloadRadius))
	// One shape, because lines on top of each other would be seen while the row
	// appears.
	arrow := either(slab(at(0, -1.2), 1.8, 7, 0.9, 0),
		slab(at(-1.7, 0.9), 1.8, 6, 0.9, -math.Pi/4), slab(at(1.7, 0.9), 1.8, 6, 0.9, math.Pi/4),
		slab(at(0, 5), 7.6, 1.8, 0.9, 0))
	c.fill(area, faded(paper, alpha), arrow)
}

func (p *panel) drawSwitch(center point, alpha float64, marker shape) {
	c := p.canvas
	area := box{center.x, center.y, center.x, center.y}.grow(20)
	track := slab(center, 34, 18, 9, 0)
	c.fill(area, faded(mixed(groove, red, p.switched), alpha), track)
	knob := circle(center.add(point{-8 + 16*p.switched, 0}), 6)
	c.fill(area, faded(mixed(quiet, paper, p.switched), alpha), knob, outside(marker))
	c.fill(area, faded(paper, alpha), knob, marker)
}
