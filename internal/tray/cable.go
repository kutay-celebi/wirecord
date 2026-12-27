package tray

import "math"

const (
	damping = 0.975
	gravity = 0.32
	// stiffness is how far the parts next to a part must stay from each other.
	stiffness = 1.7
	// ticks is how often the cables move in a second.
	ticks = 60
)

type particle struct{ at, before point }

// cable hangs from its start. Its other end is loose, or at end when it is
// pinned. It works like the cables on the website.
type cable struct {
	parts  []particle
	link   float64 // Length between two parts.
	end    point
	pinned bool
	rest   point // Where a loose end comes to lie.
}

func newCable(start, end point, length float64, count int) *cable {
	c := &cable{parts: make([]particle, count), link: length / float64(count-1), end: end, pinned: true}
	for i := range c.parts {
		at := start.to(end, float64(i)/float64(count-1))
		c.parts[i] = particle{at, at}
	}
	return c
}

func (c *cable) last() *particle { return &c.parts[len(c.parts)-1] }

// step moves the cable by one tick. It cannot fall below floor.
func (c *cable) step(floor float64) {
	start := c.parts[0].at
	for i := range c.parts {
		p := &c.parts[i]
		speed := p.at.sub(p.before).times(damping)
		p.before = p.at
		p.at = p.at.add(speed).add(point{0, gravity})
	}
	if !c.pinned {
		// Without this, a loose end could stay rolled up.
		for i := range c.parts {
			p := &c.parts[i].at
			p.x += (c.rest.x - float64(len(c.parts)-1-i)*c.link - p.x) * 0.06
		}
	}
	for range 24 {
		for i := 1; i < len(c.parts); i++ {
			join(&c.parts[i-1].at, &c.parts[i].at, c.link)
			// A cable is too stiff for a sharp bend.
			if i > 1 && c.parts[i].at.sub(c.parts[i-2].at).length() < stiffness*c.link {
				join(&c.parts[i-2].at, &c.parts[i].at, stiffness*c.link)
			}
		}
		c.parts[0].at = start
		if c.pinned {
			c.last().at = c.end
		}
	}
	for i := range c.parts[1:] {
		if p := &c.parts[i+1]; p.at.y > floor {
			p.at.y = floor
			p.before.x = p.at.x - (p.at.x-p.before.x)*0.6
		}
	}
}

// join moves two points until they are length apart.
func join(a, b *point, length float64) {
	along := b.sub(*a)
	now := max(along.length(), 0.001)
	shift := along.times((now - length) / now / 2)
	*a, *b = a.add(shift), b.sub(shift)
}

// push moves the parts near p, as if something had brushed past them.
func (c *cable) push(p, speed point, reach float64) {
	for i := range c.parts {
		if near := 1 - c.parts[i].at.sub(p).length()/reach; near > 0 {
			c.parts[i].before = c.parts[i].before.sub(speed.times(near * 0.3))
		}
	}
}

// angle is the direction of the loose end.
func (c *cable) angle() float64 {
	d := c.last().at.sub(c.parts[len(c.parts)-3].at)
	return math.Atan2(d.y, d.x)
}

// path is the cable without visible corners.
func (c *cable) path() []point {
	const pieces = 4
	path := []point{c.parts[0].at}
	for i := 1; i < len(c.parts)-1; i++ {
		from, corner := path[len(path)-1], c.parts[i].at
		to := corner.to(c.parts[i+1].at, 0.5)
		for piece := 1; piece <= pieces; piece++ {
			t := float64(piece) / pieces
			path = append(path, from.to(corner, t).to(corner.to(to, t), t))
		}
	}
	return append(path, c.last().at)
}

func length(path []point) (sum float64) {
	for i := 1; i < len(path); i++ {
		sum += path[i].sub(path[i-1]).length()
	}
	return sum
}

// cut returns the part of a path between two distances from its start.
func cut(path []point, from, to float64) []point {
	var part []point
	walked := 0.0
	for i := 1; i < len(path); i++ {
		a, b := path[i-1], path[i]
		piece := b.sub(a).length()
		if piece == 0 {
			continue
		}
		if walked+piece >= from && walked <= to {
			if len(part) == 0 {
				part = append(part, a.to(b, max(from-walked, 0)/piece))
			}
			part = append(part, a.to(b, min(to-walked, piece)/piece))
		}
		walked += piece
	}
	return part
}
