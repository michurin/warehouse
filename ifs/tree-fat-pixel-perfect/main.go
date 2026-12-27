package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"
)

func main() {
	base := 128 * 64
	width := 1366 // image size
	height := 768 //

	white := gray(255)
	black := gray(0)

	img := newImg(base, width, height)

	f := noerr2(os.Create("image.png"))
	fill(img, width, height, white)

	vv := ln(vec(base*4, 0), vec(0, base))
	v := vv
	for v.size() > 0 {
		drawLeaf(img, v, black)
		v = v.step().l().step()
	}
	v = vv.step().r().step()
	for v.size() > 0 {
		drawLeaf(img, v, black)
		v = v.step().r().step()
	}

	noerr(png.Encode(f, img))

	noerr(f.Close())
}

// geometry

type vector struct{ x, y int }
type line struct{ vo, v vector }

func vec(x, y int) vector  { return vector{x: x, y: y} }
func ln(vo, v vector) line { return line{vo: vo, v: v} }

func (l line) rot(right bool) line {
	c := 2
	s := 2
	if right {
		s = -s
	}
	v := l.v
	x := v.x
	y := v.y
	return ln(l.vo, vec(x/c-y/s, x/s+y/c))
}

func (l line) l() line          { return l.rot(false) }                 // rotate and scale left π/4
func (l line) r() line          { return l.rot(true) }                  // rotate and scale right π/4
func (l line) ll() line         { return ln(l.vo, vec(-l.v.y, l.v.x)) } // just rotate left π/2
func (l line) rr() line         { return ln(l.vo, vec(l.v.y, -l.v.x)) } // just rotate right π/2
func (l line) mul(f int) line   { return ln(l.vo, vec(l.v.x*f, l.v.y*f)) }
func (l line) div(f int) line   { return ln(l.vo, vec(l.v.x/f, l.v.y/f)) }
func (l line) step() line       { return ln(vec(l.vo.x+l.v.x, l.vo.y+l.v.y), l.v) }
func (l line) stepf(f int) line { return ln(vec(l.vo.x+l.v.x*f, l.vo.y+l.v.y*f), l.v) }
func (l line) size() int        { return max(l.v.x*sign(l.v.x), l.v.y*sign(l.v.y)) }

// draw

func drawLeaf(img xImg, no line, c color.Color) {
	n := no
	d := 1
	for n.size() > 0 {
		m := n
		for range d {
			drawBox(img, m, c)
			m = m.rr().stepf(4).ll()
		}
		n = n.div(2).stepf(5).ll().stepf(2).rr()
		drawBox(img, n, c)
		d *= 2
	}
	q := no.stepf(3).ll().step().rr().div(2)
	d = 1
	for q.size() > 0 {
		n := q
		for range d {
			o := n
			n = n.r().step()
			drawBox(img, n, c)
			n = n.step().r().step()
			drawBoxSq(img, n, c)
			n = n.stepf(3).r().mul(2)
			drawBox(img, n, c)
			n = o.rr().stepf(4).ll()
		}
		q = q.stepf(2).ll().step().rr().div(2)
		d *= 2
		d++
	}
}

func drawBox(img xImg, n line, c color.Color) {
	p := n.ll().step().rr()
	drawLine(img, p, c)
	p = p.step().rr()
	drawLine(img, p.mul(2), c)
	p = p.stepf(2).rr()
	drawLine(img, p, c)
	p = p.step().rr()
	drawLine(img, p.mul(2), c)
}

func drawBoxSq(img xImg, n line, c color.Color) {
	p := n.ll().step().rr()
	drawLine(img, p.mul(2), c)
	p = p.stepf(2).rr()
	drawLine(img, p.mul(2), c)
	p = p.stepf(2).rr()
	drawLine(img, p.mul(2), c)
	p = p.stepf(2).rr()
	drawLine(img, p.mul(2), c)
}

func drawLine(img xImg, n line, c color.Color) {
	f := img.f
	sx := sign(n.v.x)
	sy := sign(n.v.y)
	x := n.vo.x / f
	y := n.vo.y / f
	for range max(sx*n.v.x/f, sy*n.v.y/f) + 1 {
		img.Set(x+img.dx, img.height-1-y-img.dy, c)
		x += sx
		y += sy
	}
}

func sign(x int) int {
	if x < 0 {
		return -1
	}
	if x > 0 {
		return 1
	}
	return 0
}

func fill(img draw.RGBA64Image, w, h int, c color.Color) {
	for y := range h {
		for x := range w {
			img.Set(x, y, c)
		}
	}
}

type xImg struct {
	draw.RGBA64Image
	height int
	dx     int
	dy     int
	f      int
}

func newImg(base, width, height int) xImg {
	w := base * 8
	h := base * 5
	f := max(w/width, h/height) + 1
	return xImg{
		RGBA64Image: image.NewNRGBA(image.Rect(0, 0, width, height)),
		height:      height,
		dx:          (width - w/f) / 2,
		dy:          (height - h/f) / 2,
		f:           f,
	}
}

func gray(c uint8) color.Color {
	return color.NRGBA{
		R: c,
		G: c,
		B: c,
		A: 255,
	}
}

func noerr(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func noerr2[T any](x T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return x
}
