package tray

import (
	_ "embed"
	"image"
	"image/color"
	"math"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

type point struct{ x, y float64 }

func (p point) add(q point) point           { return point{p.x + q.x, p.y + q.y} }
func (p point) sub(q point) point           { return point{p.x - q.x, p.y - q.y} }
func (p point) times(f float64) point       { return point{p.x * f, p.y * f} }
func (p point) length() float64             { return math.Hypot(p.x, p.y) }
func (p point) to(q point, t float64) point { return p.add(q.sub(p).times(t)) }

type box struct{ left, top, right, bottom float64 }

func (b box) contains(p point) bool {
	return p.x >= b.left && p.x < b.right && p.y >= b.top && p.y < b.bottom
}

func (b box) grow(by float64) box {
	return box{b.left - by, b.top - by, b.right + by, b.bottom + by}
}

// shape is the distance of a point to an edge, negative inside.
type shape func(p point) float64

func circle(center point, radius float64) shape {
	return func(p point) float64 { return p.sub(center).length() - radius }
}

func ring(center point, radius, width float64) shape {
	return func(p point) float64 { return math.Abs(p.sub(center).length()-radius) - width/2 }
}

// slab is a rectangle with round corners that is turned around its center.
func slab(center point, width, height, radius, angle float64) shape {
	sin, cos := math.Sincos(angle)
	return func(p point) float64 {
		d := p.sub(center)
		x := math.Abs(d.x*cos+d.y*sin) - width/2 + radius
		y := math.Abs(d.y*cos-d.x*sin) - height/2 + radius
		return math.Hypot(max(x, 0), max(y, 0)) + min(max(x, y), 0) - radius
	}
}

func either(shapes ...shape) shape {
	return func(p point) float64 {
		distance := math.Inf(1)
		for _, inside := range shapes {
			distance = min(distance, inside(p))
		}
		return distance
	}
}

func outside(inside shape) shape { return func(p point) float64 { return -inside(p) } }

// notched is a rectangle without its upper left and lower right corners.
func notched(b box, upper, lower float64) shape {
	return func(p point) float64 {
		d := max(b.left-p.x, p.x-b.right, b.top-p.y, p.y-b.bottom)
		return max(d,
			(b.left+upper-p.x+b.top-p.y)/math.Sqrt2,
			(p.x-b.right+lower+p.y-b.bottom)/math.Sqrt2)
	}
}

// canvas draws in units of the design. One unit is scale pixels.
type canvas struct {
	image  *image.RGBA
	scale  float64
	origin image.Point // The pixel at which the point 0, 0 is.
	mask   []uint8
	faces  map[textStyle]font.Face
}

func newCanvas(width, height, scale float64) *canvas {
	size := image.Rect(0, 0, int(math.Ceil(width*scale)), int(math.Ceil(height*scale)))
	return &canvas{
		image: image.NewRGBA(size),
		scale: scale,
		mask:  make([]uint8, size.Dx()*size.Dy()),
		faces: map[textStyle]font.Face{},
	}
}

func (c *canvas) clear() { clear(c.image.Pix) }

// pixels are the pixels that b touches.
func (c *canvas) pixels(b box) image.Rectangle {
	return image.Rect(
		int(math.Floor(b.left*c.scale)), int(math.Floor(b.top*c.scale)),
		int(math.Ceil(b.right*c.scale)), int(math.Ceil(b.bottom*c.scale)),
	).Add(c.origin).Intersect(c.image.Rect)
}

func (c *canvas) center(x, y int) point {
	return point{(float64(x-c.origin.X) + 0.5) / c.scale, (float64(y-c.origin.Y) + 0.5) / c.scale}
}

// coverage is how much of a pixel is inside a shape at this distance.
func (c *canvas) coverage(distance float64) float64 {
	return min(max(0.5-distance*c.scale, 0), 1)
}

// inside is how much of a pixel is in every shape.
func (c *canvas) inside(x, y int, shapes []shape) float64 {
	alpha := 1.0
	for _, inside := range shapes {
		alpha = min(alpha, c.coverage(inside(c.center(x, y))))
	}
	return alpha
}

func (c *canvas) blend(x, y int, ink color.NRGBA, alpha float64) {
	share := uint32(alpha * float64(ink.A) * 257)
	if share == 0 {
		return
	}
	i := c.image.PixOffset(x, y)
	pix := c.image.Pix[i : i+4 : i+4]
	rest := 65535 - share
	pix[0] = uint8((uint32(ink.R)*share + uint32(pix[0])*rest + 32767) / 65535)
	pix[1] = uint8((uint32(ink.G)*share + uint32(pix[1])*rest + 32767) / 65535)
	pix[2] = uint8((uint32(ink.B)*share + uint32(pix[2])*rest + 32767) / 65535)
	pix[3] = uint8((255*share + uint32(pix[3])*rest + 32767) / 65535)
}

// scan calls do for every run of pixels in area that are inside of the shapes
// to the same extent. How far away the edge is tells how long a run is at least.
func (c *canvas) scan(area box, shapes []shape, do func(y, from, to int, alpha float64)) {
	r := c.pixels(area)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; {
			distance := math.Inf(-1)
			for _, inside := range shapes {
				distance = max(distance, inside(c.center(x, y)))
			}
			alpha := c.coverage(distance)
			length := 1
			if alpha == 0 || alpha == 1 {
				length += int(min(max(math.Abs(distance)*c.scale-0.5, 0), float64(r.Max.X-x-1)))
			}
			if alpha > 0 {
				do(y, x, x+length, alpha)
			}
			x += length
		}
	}
}

// fill colors the part of area that is inside every shape.
func (c *canvas) fill(area box, ink color.NRGBA, shapes ...shape) {
	c.scan(area, shapes, func(y, from, to int, alpha float64) {
		if alpha < 1 || ink.A < 255 {
			for x := from; x < to; x++ {
				c.blend(x, y, ink, alpha)
			}
			return
		}
		pix := c.image.Pix[c.image.PixOffset(from, y):c.image.PixOffset(to, y)]
		for i := 0; i < len(pix); i += 4 {
			pix[i], pix[i+1], pix[i+2], pix[i+3] = ink.R, ink.G, ink.B, 255
		}
	})
}

// line draws a cable with round ends through all points. Only the part inside
// every shape is visible.
func (c *canvas) line(points []point, width float64, ink color.NRGBA, clip box, shapes ...shape) {
	limit := c.pixels(clip)
	var touched image.Rectangle
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		r := c.pixels(box{min(a.x, b.x), min(a.y, b.y), max(a.x, b.x), max(a.y, b.y)}.grow(width/2 + 1)).Intersect(limit)
		touched = touched.Union(r)
		along := b.sub(a)
		square := max(along.x*along.x+along.y*along.y, 1e-9)
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				d := c.center(x, y).sub(a)
				t := min(max((d.x*along.x+d.y*along.y)/square, 0), 1)
				alpha := uint8(255 * c.coverage(d.sub(along.times(t)).length()-width/2))
				if at := y*c.image.Rect.Dx() + x; alpha > c.mask[at] {
					c.mask[at] = alpha
				}
			}
		}
	}
	for y := touched.Min.Y; y < touched.Max.Y; y++ {
		for x := touched.Min.X; x < touched.Max.X; x++ {
			at := y*c.image.Rect.Dx() + x
			if c.mask[at] != 0 {
				c.blend(x, y, ink, float64(c.mask[at])/255*c.inside(x, y, shapes))
				c.mask[at] = 0
			}
		}
	}
}

// keep removes the part of area outside of a shape.
func (c *canvas) keep(area box, inside shape) {
	c.scan(area, []shape{outside(inside)}, func(y, from, to int, alpha float64) {
		pix := c.image.Pix[c.image.PixOffset(from, y):c.image.PixOffset(to, y)]
		for i := range pix {
			pix[i] = uint8(float64(pix[i])*(1-alpha) + 0.5)
		}
	})
}

// shadow darkens the part of area around a shape, below everything drawn so
// far.
func (c *canvas) shadow(area box, inside shape, size, strength float64) {
	r := c.pixels(area)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			alpha := &c.image.Pix[c.image.PixOffset(x, y)+3]
			if *alpha == 255 {
				continue
			}
			far := min(max(inside(c.center(x, y))/size, 0), 1)
			dark := strength * (1 - far) * (1 - far)
			*alpha += uint8(float64(255-*alpha) * dark)
		}
	}
}

type typeface int

const (
	display typeface = iota // The font of the logo on the website.
	body
)

type textStyle struct {
	typeface typeface
	size     float64
}

var (
	//go:embed fonts/TiltWarp-Regular.ttf
	displayFont []byte
	//go:embed fonts/Rubik-Medium.ttf
	bodyFont []byte

	fonts = sync.OnceValue(func() map[typeface]*opentype.Font {
		parsed := map[typeface]*opentype.Font{}
		for name, data := range map[typeface][]byte{display: displayFont, body: bodyFont} {
			f, err := opentype.Parse(data)
			if err != nil {
				panic(err) // The file is part of the program.
			}
			parsed[name] = f
		}
		return parsed
	})
)

func (c *canvas) face(style textStyle) font.Face {
	if face, ok := c.faces[style]; ok {
		return face
	}
	face, err := opentype.NewFace(fonts()[style.typeface], &opentype.FaceOptions{Size: style.size * c.scale, DPI: 72})
	if err != nil {
		panic(err) // The options are valid for every font.
	}
	c.faces[style] = face
	return face
}

func (c *canvas) width(style textStyle, text string) float64 {
	return float64(font.MeasureString(c.face(style), text)) / 64 / c.scale
}

// text writes one line that starts at p, which is on the baseline. Only the
// part inside every shape is visible.
func (c *canvas) text(style textStyle, text string, p point, ink color.NRGBA, shapes ...shape) {
	face := c.face(style)
	dot := fixed.P(c.origin.X, c.origin.Y+int(math.Round(p.y*c.scale)))
	dot.X += fixed.Int26_6(p.x * c.scale * 64)
	last := rune(-1)
	for _, letter := range text {
		if last >= 0 {
			dot.X += face.Kern(last, letter)
		}
		last = letter
		target, mask, from, advance, _ := face.Glyph(dot, letter)
		dot.X += advance
		letters, ok := mask.(*image.Alpha)
		if !ok {
			continue
		}
		visible := target.Intersect(c.image.Rect)
		for y := visible.Min.Y; y < visible.Max.Y; y++ {
			for x := visible.Min.X; x < visible.Max.X; x++ {
				alpha := float64(letters.AlphaAt(from.X+x-target.Min.X, from.Y+y-target.Min.Y).A) / 255
				if alpha == 0 {
					continue
				}
				c.blend(x, y, ink, alpha*c.inside(x, y, shapes))
			}
		}
	}
}

func faded(ink color.NRGBA, alpha float64) color.NRGBA {
	ink.A = uint8(float64(ink.A)*min(max(alpha, 0), 1) + 0.5)
	return ink
}

func mixed(a, b color.NRGBA, t float64) color.NRGBA {
	part := func(a, b uint8) uint8 { return uint8(float64(a) + (float64(b)-float64(a))*t + 0.5) }
	return color.NRGBA{part(a.R, b.R), part(a.G, b.G), part(a.B, b.B), part(a.A, b.A)}
}
