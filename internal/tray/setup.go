package tray

import (
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	"wirecord/internal/dialog"
)

// StepState is how far a step of the setup is.
type StepState int

const (
	StepWaiting StepState = iota
	StepRunning
	StepDone
	StepFailed
)

// SetupStep is a line in the setup window. Detail says what the step is doing
// or what it has done.
type SetupStep struct {
	Name, Detail string
	State        StepState
}

// SetupLook is everything the setup window shows. The first choice is the
// prominent one, and the last one is what closing the window means.
type SetupLook struct {
	Title   string
	Steps   []SetupStep
	Text    string
	Choices []string
}

// Sizes of the setup window. Its height depends on the texts.
const (
	setupWidth     = 500
	setupMaxHeight = 690
	setupPadding   = 32
	setupBottom    = 26
	stepsTop       = 108
	stepHeight     = 36
	stepLine       = 17 // Of a detail.
	stepText       = setupPadding + 30
	timeWidth      = 44 // Of the time next to a step.
	sheetGap       = 18
	sheetLine      = 19
	buttonHeight   = 38
	buttonWidth    = 104
	buttonGap      = 10
	setupTextWidth = setupWidth - 2*setupPadding

	setupWindowWidth  = setupWidth + 2*margin
	setupWindowHeight = setupMaxHeight + 2*margin

	// showTimeAfter keeps the time away from steps that take only a moment.
	showTimeAfter = 3
)

var (
	setupTitleStyle = textStyle{display, 25}
	stepStyle       = textStyle{body, 14.5}
	sheetStyle      = textStyle{body, 13}
)

// setupPanel is the setup window without its window. Points are in units of the
// design, from the upper left corner of the window.
type setupPanel struct {
	canvas *canvas
	still  bool // The user does not want animations.
	choose func(int)
	follow func(link string)

	look    SetupLook
	text    paragraphs
	details []paragraphs // Of the steps.

	hand    point
	focus   int // The choice that the keyboard is on, or -1.
	pressed int
	link    string // The link that the mouse button went down on.
	decided bool   // The user has chosen and waits for the next look.

	clock   float64
	running int     // The step that runs, or -1.
	worked  float64 // Seconds of the running step, without the questions.
	reveal  float64
	title   float64 // 0 to 1 while the title appears.
	appear  float64 // 0 to 1 while the text appears.
	closed  bool
	sheet   float64   // Height of what is below the steps.
	done    []float64 // 0 to 1 for every step.
	heights []float64 // Of the details.
}

func newSetupPanel(scale float64, choose func(int), follow func(string)) *setupPanel {
	return &setupPanel{
		canvas:  newCanvas(setupWindowWidth, setupWindowHeight, scale),
		choose:  choose,
		follow:  follow,
		hand:    nowhere,
		focus:   -1,
		pressed: -1,
		running: -1,
	}
}

func (p *setupPanel) setLook(look SetupLook) {
	first := p.look.Title == ""
	if look.Title != p.look.Title {
		p.title = 0
	}
	if look.Text != p.look.Text {
		p.appear = 0
	}
	p.look, p.focus, p.pressed, p.link, p.decided = look, -1, -1, "", false
	p.text = p.canvas.layout(sheetStyle, look.Text, setupTextWidth, sheetLine)
	p.details = make([]paragraphs, len(look.Steps))
	for len(p.done) < len(look.Steps) {
		p.done, p.heights = append(p.done, 0), append(p.heights, 0)
	}
	running := -1
	for i, step := range look.Steps {
		p.details[i] = p.canvas.layout(detailStyle, step.Detail, setupWidth-setupPadding-stepText-timeWidth, stepLine)
		if step.State == StepRunning {
			running = i
		}
	}
	p.makeRoom()
	if running != p.running {
		p.running, p.worked = running, 0
	}
	if first || p.still {
		p.settle()
	}
}

// makeRoom leaves out what finished steps have done when the text below them is
// very long.
func (p *setupPanel) makeRoom() {
	height := stepsTop + p.sheetHeight() + setupBottom
	for _, detail := range p.details {
		height += stepHeight + detail.height
	}
	for i := range p.details {
		if height <= setupMaxHeight {
			return
		}
		if p.look.Steps[i].State == StepDone {
			height -= p.details[i].height
			p.details[i] = paragraphs{}
		}
	}
}

func (p *setupPanel) close() { p.closed = true }
func (p *setupPanel) gone() bool {
	return p.closed && (p.still || p.reveal <= 0)
}

// Layout

func (p *setupPanel) sheetHeight() float64 {
	height := 0.0
	if p.text.height > 0 {
		height += sheetGap + p.text.height
	}
	if len(p.look.Choices) > 0 {
		height += sheetGap + buttonHeight
	}
	return height
}

func (p *setupPanel) stepTop(i int) float64 {
	top := float64(stepsTop)
	for _, height := range p.heights[:i] {
		top += stepHeight + height
	}
	return top
}

func (p *setupPanel) stepsBottom() float64 { return p.stepTop(len(p.look.Steps)) }

func (p *setupPanel) height() float64 { return p.stepsBottom() + p.sheet + setupBottom }

func (p *setupPanel) corner() point {
	return point{margin, (setupWindowHeight - p.height()) / 2}
}

func (p *setupPanel) textTop() float64 { return p.stepsBottom() + sheetGap }

func (p *setupPanel) button(i int) box {
	top := p.stepsBottom() + p.sheetHeight() - buttonHeight
	width := func(i int) float64 {
		return max(p.canvas.width(rowStyle, p.look.Choices[i])+44, buttonWidth)
	}
	// The prominent choice is on the right.
	right := float64(setupWidth - setupPadding)
	for j := range i {
		right -= width(j) + buttonGap
	}
	return box{right - width(i), top, right, top + buttonHeight}
}

// asking reports whether the user has to choose something.
func (p *setupPanel) asking() bool { return len(p.look.Choices) > 0 && !p.decided }

func (p *setupPanel) buttonAt(at point) int {
	if !p.asking() {
		return -1
	}
	for i := range p.look.Choices {
		if p.button(i).contains(at) {
			return i
		}
	}
	return -1
}

func (p *setupPanel) linkAt(at point) string {
	for _, piece := range p.text.pieces {
		top := p.textTop() + piece.top
		if piece.link != "" && (box{setupPadding + piece.x, top, setupPadding + piece.x + piece.width, top + sheetLine}).contains(at) {
			return piece.link
		}
	}
	return ""
}

// Input

// active reports whether something can be clicked at a point of the window. The
// window can be moved with the rest.
func (p *setupPanel) active(at point) bool {
	at = at.sub(p.corner())
	return p.buttonAt(at) >= 0 || p.linkAt(at) != ""
}

func (p *setupPanel) move(at point) { p.hand = at.sub(p.corner()) }
func (p *setupPanel) leave()        { p.hand = nowhere }

func (p *setupPanel) press(at point) {
	p.move(at)
	p.pressed, p.link = p.buttonAt(p.hand), p.linkAt(p.hand)
}

func (p *setupPanel) release(at point) {
	p.move(at)
	pressed, link := p.pressed, p.link
	p.pressed, p.link = -1, ""
	if pressed >= 0 && pressed == p.buttonAt(p.hand) {
		p.decide(pressed)
	} else if link != "" && link == p.linkAt(p.hand) {
		p.follow(link)
	}
}

func (p *setupPanel) typed(k key) {
	if !p.asking() {
		return
	}
	count := len(p.look.Choices)
	switch k {
	case keyDown:
		p.focus = (p.focus + 1) % count
	case keyUp:
		p.focus = (max(p.focus, 0) + count - 1) % count
	case keyChoose:
		// Nothing is chosen in advance, so nobody accepts terms by accident.
		if p.focus >= 0 {
			p.decide(p.focus)
		}
	case keyClose:
		p.dismiss()
	}
}

// dismiss is what closing the window means. It does nothing while the setup
// works, because that cannot be stopped halfway.
func (p *setupPanel) dismiss() {
	if p.asking() {
		p.decide(len(p.look.Choices) - 1)
	}
}

func (p *setupPanel) decide(choice int) {
	p.decided, p.focus = true, -1
	p.choose(choice)
}

// Time

// moving reports whether the picture changes without any input.
func (p *setupPanel) moving() bool {
	if p.closed || p.reveal < 1 || p.title < 1 || p.appear < 1 || p.running >= 0 && !p.asking() {
		return true
	}
	if p.sheet != p.sheetHeight() {
		return true
	}
	for i, step := range p.look.Steps {
		if p.done[i] != share(step.State == StepDone) || p.heights[i] != p.details[i].height {
			return true
		}
	}
	return false
}

func (p *setupPanel) step(seconds float64) {
	if p.running >= 0 && !p.asking() {
		p.worked += seconds
	}
	if p.still {
		p.settle()
		return
	}
	seconds = min(seconds, 0.1)
	p.clock += seconds
	near := func(value *float64, target float64) {
		*value += (target - *value) * (1 - math.Exp(-14*seconds))
		if math.Abs(target-*value) < 0.01 {
			*value = target
		}
	}
	if p.closed {
		p.reveal = max(p.reveal-seconds/0.16, 0)
	} else {
		p.reveal = min(p.reveal+seconds/0.24, 1)
	}
	p.title = min(p.title+seconds/0.3, 1)
	p.appear = min(p.appear+seconds/0.3, 1)
	near(&p.sheet, p.sheetHeight())
	for i, step := range p.look.Steps {
		near(&p.done[i], share(step.State == StepDone))
		near(&p.heights[i], p.details[i].height)
	}
}

// settle skips all animations but the one that opens the window.
func (p *setupPanel) settle() {
	if p.still {
		p.reveal = share(!p.closed)
	}
	p.title, p.appear = 1, 1
	p.sheet = p.sheetHeight()
	for i, step := range p.look.Steps {
		p.done[i], p.heights[i] = share(step.State == StepDone), p.details[i].height
	}
}

// Drawing

func (p *setupPanel) draw() {
	c := p.canvas
	c.clear()
	corner := p.corner()
	// The window comes from a little below.
	corner.y += 10 * (1 - easeOut(p.reveal))
	c.origin.X, c.origin.Y = int(math.Round(corner.x*c.scale)), int(math.Round(corner.y*c.scale))

	whole := box{0, 0, setupWidth, p.height()}
	c.fill(whole, ink)
	c.text(brandStyle, "wirecord", point{setupPadding, 40}, quiet)
	c.text(p.titleStyle(), p.look.Title, point{setupPadding, 80}, faded(paper, easeOut(p.title)))
	p.drawWire()
	for i := range p.look.Steps {
		p.drawStep(i)
	}
	p.drawSheet()

	outline := notched(whole, notch, notch)
	c.fill(whole, border, func(at point) float64 { return -1/c.scale - outline(at) })
	c.keep(whole, outline)
	middle := point{setupWidth / 2, whole.bottom/2 + shadowDrop}
	c.shadow(whole.grow(margin), slab(middle, setupWidth, whole.bottom, notch, 0), margin-shadowDrop, 0.55)
}

func (p *setupPanel) titleStyle() textStyle {
	style := setupTitleStyle
	for style.size > 15 && p.canvas.width(style, p.look.Title) > setupTextWidth {
		style.size--
	}
	return style
}

func (p *setupPanel) marker(i int) point { return point{setupPadding + 9, p.stepTop(i) + 13} }

// drawWire connects the steps. It carries the signal as far as the setup is.
func (p *setupPanel) drawWire() {
	const width, distance = 2, 14
	whole := box{0, 0, setupWidth, p.height()}
	for i := 1; i < len(p.look.Steps); i++ {
		from, to := p.marker(i-1).add(point{0, distance}), p.marker(i).sub(point{0, distance})
		p.canvas.line([]point{from, to}, width, groove, whole)
		if done := p.done[i-1]; done > 0 {
			p.canvas.line([]point{from, from.to(to, done)}, width, paper, whole)
		}
	}
}

func (p *setupPanel) drawStep(i int) {
	c, step, at := p.canvas, p.look.Steps[i], p.marker(i)
	area := box{at.x, at.y, at.x, at.y}.grow(12)
	name := paper
	switch step.State {
	case StepWaiting:
		name = faded(quiet, 0.7)
		c.fill(area, border, ring(at, 6, 1.6))
	case StepRunning:
		p.drawSpinner(at, area)
	case StepDone:
		size := easeOut(p.done[i])
		c.fill(area, paper, circle(at, 9*size))
		c.line([]point{at.add(point{-3.6 * size, 0.2}), at.add(point{-1 * size, 2.8 * size}), at.add(point{3.8 * size, -2.8 * size})}, 1.9*size, ink, area)
	case StepFailed:
		c.fill(area, red, circle(at, 9))
		c.line([]point{at.add(point{-3, -3}), at.add(point{3, 3})}, 1.9, ink, area)
		c.line([]point{at.add(point{3, -3}), at.add(point{-3, 3})}, 1.9, ink, area)
	}
	c.text(stepStyle, step.Name, point{stepText, at.y + 5}, name)
	if i == p.running && p.worked >= showTimeAfter {
		text := fmt.Sprintf("%d:%02d", int(p.worked)/60, int(p.worked)%60)
		c.text(detailStyle, text, point{setupWidth - setupPadding - c.width(detailStyle, text), at.y + 5}, quiet)
	}
	// A line appears as soon as there is room for it.
	for _, piece := range p.details[i].pieces {
		room := min(max((p.heights[i]-piece.top)/stepLine, 0), 1)
		c.text(detailStyle, piece.text, point{stepText + piece.x, at.y + 22 + piece.top}, faded(quiet, room*room))
	}
}

func (p *setupPanel) drawSpinner(at point, area box) {
	const radius = 7.5
	c := p.canvas
	c.fill(area, groove, ring(at, radius, 2.4))
	if p.asking() {
		// The setup waits for the user.
		c.fill(area, red, circle(at, 4))
		return
	}
	const pieces = 16
	arc := make([]point, 0, pieces+1)
	for i := range pieces + 1 {
		sin, cos := math.Sincos(p.clock*5.5 + 1.7*float64(i)/pieces)
		arc = append(arc, at.add(point{cos, sin}.times(radius)))
	}
	c.line(arc, 2.4, red, area)
}

func (p *setupPanel) drawSheet() {
	c := p.canvas
	alpha := easeOut(p.appear)
	hovered := p.linkAt(p.hand)
	for _, piece := range p.text.pieces {
		at := point{setupPadding + piece.x, p.textTop() + piece.top + 13}
		tone := quiet
		if piece.link != "" {
			tone = paper
			line := faded(quiet, alpha)
			if piece.link == hovered {
				tone, line = red, faded(red, alpha)
			}
			c.fill(box{at.x, at.y + 3, at.x + piece.width, at.y + 4}, line)
		}
		c.text(sheetStyle, piece.text, at, faded(tone, alpha))
	}
	for i, label := range p.look.Choices {
		p.drawButton(i, label)
	}
}

func (p *setupPanel) drawButton(i int, label string) {
	c, b := p.canvas, p.button(i)
	shape, area := notched(b, 0, 10), b.grow(5)
	back, front, frame := ink, paper, border
	hovered := p.buttonAt(p.hand) == i
	switch {
	case i == 0 && hovered:
		back, front, frame = red, ink, red
	case i == 0:
		back, front, frame = paper, ink, paper
	case hovered:
		back, frame = groove, quiet
	}
	if p.focus == i {
		c.fill(area, red, notched(b.grow(4), 0, 12))
		c.fill(area, ink, notched(b.grow(2), 0, 11))
	}
	c.fill(area, frame, shape)
	c.fill(area, back, func(at point) float64 { return shape(at) + 1 })
	c.text(rowStyle, label, point{(b.left + b.right - c.width(rowStyle, label)) / 2, b.top + buttonHeight/2 + 5}, front)
}

// piece is a word or a part of one in a text of several lines.
type piece struct {
	x, top, width float64
	text          string
	link          string // The whole address when this is a part of one.
}

type paragraphs struct {
	pieces []piece
	height float64
}

// layout breaks a text into lines. Words that are too long, such as paths, are
// broken too. An empty line has half the height.
func (c *canvas) layout(style textStyle, text string, width, line float64) (p paragraphs) {
	if text == "" {
		return p
	}
	space := c.width(style, " ")
	top := 0.0
	add := func(x float64, text, link string) float64 {
		for text != "" {
			part := text
			for c.width(style, part) > width-x && part != "" {
				_, size := utf8.DecodeLastRuneInString(part)
				part = part[:len(part)-size]
			}
			if part == "" {
				if x == 0 {
					break // Not even a letter fits.
				}
				top, x = top+line, 0
				continue
			}
			long := c.width(style, part)
			p.pieces = append(p.pieces, piece{x, top, long, part, link})
			x, text = x+long, text[len(part):]
		}
		return x
	}
	for paragraph := range strings.SplitSeq(text, "\n") {
		if strings.TrimSpace(paragraph) == "" {
			top += line / 2
			continue
		}
		x := 0.0
		for word := range strings.FieldsSeq(paragraph) {
			if x > 0 {
				x += space
				if x+c.width(style, word) > width {
					top, x = top+line, 0
				}
			}
			if at := dialog.Link.FindStringIndex(word); at != nil {
				link := word[at[0]:at[1]]
				x = add(x, word[:at[0]], "")
				x = add(x, link, link)
				x = add(x, word[at[1]:], "")
			} else {
				x = add(x, word, "")
			}
		}
		top += line
	}
	p.height = top
	return p
}
