package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"math"
	"math/cmplx"
	"os"
)

func main() {
	drawEtireImage(1024, 640, 512, 1, 128) // Small
	// drawEtireImage(2048, 1280, 1024, 1, 256) // Big
	// drawEtireImage(4096, 2560, 2048, 1, 512) // Hige
	// drawEtireImage(3456, 2234, 3456/2, 2, 432) // MacBook Pro 16 background size
}

func drawEtireImage(width, height, x, y, scale int) {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))

	NewPencil(img, 0x06, 0x0a, 0x08).Fill() // background color

	// foreground color (the first one; all the rest for debugging only)
	pencilBox := []*Pencil{NewPencil(img, 0x66, 0xa1, 0x82), NewPencil(img, 155, 0, 155), NewPencil(img, 255, 0, 0)}

	body(pencilBox, complex(float64(x), float64(y)), complex(0, float64(scale)))

	f := noerr2(os.Create("image.png"))
	noerr(png.Encode(f, img))
	noerr(f.Close())
}

// Draw

const Precision = .01

func body(pp []*Pencil, b, v complex128) {
	triangle(pp, b, v)
	branch(pp, b, v, 1.5+.5i, .5+.5i)
	branch(pp, b, v, 1.5-.5i, .5-.5i)
	foot(pp, b+v*.25i, v/8, 6i)
	foot(pp, b-v*.25i, v/8, -6i)
}

func foot(pp []*Pencil, b, v, s complex128) {
	for cmplx.Abs(v) > Precision {
		box2x1(pp, b, v)
		v /= 2
		b += v * s
	}
}

func branch(pp []*Pencil, b, v, m, s complex128) {
	for cmplx.Abs(v) > Precision {
		b += v * m
		v *= s
		triangle(pp, b, v)
	}
}

func triangle(pp []*Pencil, bo, vo complex128) {
	b := bo
	v := vo
	n := 1
	for cmplx.Abs(v) > Precision {
		if n == 1 {
			fbox2x1(pp, b, v)
		} else {
			for i := range n {
				fbox3(pp, b+v*(-4i*complex(float64(i), 0)), v)
			}
		}
		b += v * (2.5 + 1i)
		v /= 2
		n *= 2
	}
	fbox2x2set(pp, bo+vo*3.25, vo/4)
}

func fbox2x1(pp []*Pencil, b, v complex128) {
	fbox2x1_(pp, b+v*(.75+0.375i), v*(0+0.125i))
	fbox2x1_(pp, b+v*(.25-0.375i), v*(0-0.125i))
	fboxLink(pp, b+v*(1-0.25i), v/8, -6i)
	fboxLink(pp, b+v*(1+0.25i), v/8, 6i)
	fboxLink(pp, b+v*(1.5+0.5i)+v/8*(-1+1i), v/16*(1+1i), 6i)
	fboxLink(pp, b+v*(1.5+0.5i)+v/8*(1-1i), v/16*(-1-1i), 6i)
	fboxLink(pp, b+v*(1.5-0.5i)+v/8*(-1-1i), v/16*(-1+1i), 6i)
	fboxLink(pp, b+v*(1.5-0.5i)+v/8*(1+1i), v/16*(1-1i), 6i)
	ftriangle(pp, b+v*(1.25+0.375i), v*(.125i), false)
	ftriangle(pp, b+v*(1.25-0.375i), v*(-.125i), true)
	ftriangle(pp, b+v*(1.375+0.25i), v*(.125), true)
	ftriangle(pp, b+v*(1.375-0.25i), v*(.125), false)
	b += v * (1.5625)
	v *= .0625
	for cmplx.Abs(v) > Precision {
		box2x2(pp, b, v)
		b += v * 3.5
		v /= 2
	}
}

func ftriangle(pp []*Pencil, b, v complex128, inv bool) {
	s := (1.5 + .5i)
	f := (.5 + .5i)
	if inv {
		s = cmplx.Conj(s)
		f = cmplx.Conj(f)
	}
	for cmplx.Abs(v) > Precision {
		box2x1(pp, b, v)
		b += v * s
		v *= f
		s = cmplx.Conj(s)
		f = cmplx.Conj(f)
	}
}

func fbox2x1_(pp []*Pencil, b, v complex128) {
	{
		b := b
		v := v
		v /= 2
		b += v * (3 + 4i)
		box2x2set(pp, b, v)
	}
	n := 2
	for cmplx.Abs(v) > Precision {
		for i := range n {
			box3(pp, b, v)
			box3(pp, b+v*(4i*complex(float64(i), 0)), v)
		}
		b += v * (2.5 - 1i)
		v /= 2
		n *= 2
	}
}

func fboxLink(pp []*Pencil, b, v, s complex128) {
	for cmplx.Abs(v) > Precision {
		box2x2(pp, b-v, v)
		v /= 2
		b += v * s
	}
}

func box3(pp []*Pencil, b, v complex128) {
	box2x1(pp, b, v)
	box2x1(pp, b+v*(1.5+.5i), v*(.5+.5i))
	box2x1(pp, b+v*(1.5-.5i), v*(.5-.5i))
}

func fbox3(pp []*Pencil, b, v complex128) {
	fbox2x1(pp, b, v)
	fbox2x1(pp, b+v*(1.5+.5i), v*(.5+.5i))
	fbox2x1(pp, b+v*(1.5-.5i), v*(.5-.5i))
}

func box2x1(pp []*Pencil, b, v complex128) {
	pp[0].Line(b+v*1i, -v*2i)
	pp[0].Line(b+v*(1+1i), -v*2i)
	pp[0].Line(b+v*1i, v)
	pp[0].Line(b-v*1i, v)
}

func box2x2set(pp []*Pencil, b, v complex128) {
	n := 2
	for cmplx.Abs(v) > Precision {
		for i := range n - 1 {
			box2x2(pp, b+v*(-8i*complex(float64(i), 0)), v)
		}
		v /= 2
		b += v * (7 + 8i)
		n *= 2
	}
}

func fbox2x2set(pp []*Pencil, b, v complex128) { // [ugly] Mimics box2x2set. Only one letter diff
	n := 2
	for cmplx.Abs(v) > Precision {
		for i := range n - 1 {
			fbox2x2(pp, b+v*(-8i*complex(float64(i), 0)), v)
		}
		v /= 2
		b += v * (7 + 8i)
		n *= 2
	}
}

func fbox2x2(pp []*Pencil, b, v complex128) {
	b += v
	v /= 8
	fbox2x2side(pp, b+v*(3+6i), v)
	fbox2x2side(pp, b-v*(3+6i), -v)
	v /= 2
	fbox2x2sq(pp, b+v*(9+8i), v)
	fbox2x2sq(pp, b-v*(9+8i), -v)
}

func fbox2x2sq(pp []*Pencil, b, v complex128) {
	n := 3
	for cmplx.Abs(v) > Precision {
		for i := range n {
			box2x2(pp, b+v*complex(0, float64(-8*i)), v)
		}
		v /= 2
		n = n*2 + 1
		b += v * (7 + 8i)
	}
}

func fbox2x2side(pp []*Pencil, b, v complex128) {
	n := 4
	for cmplx.Abs(v) > Precision {
		for i := range n {
			box3(pp, b+v*complex(0, float64(-i*4)), v)
		}
		v /= 2
		b += v * (5 + 2i)
		n *= 2
	}
}

func box2x2(pp []*Pencil, b, v complex128) {
	pp[0].Line(b+v*1i, -v*2i)
	pp[0].Line(b+v*(2+1i), -v*2i)
	pp[0].Line(b+v*1i, v*2)
	pp[0].Line(b-v*1i, v*2)
}

// Pencil

type Pencil struct {
	image draw.RGBA64Image
	color color.Color
	baseY float64
}

func NewPencil(img draw.RGBA64Image, r, g, b uint8) *Pencil {
	return &Pencil{image: img, color: color.NRGBA{R: r, G: g, B: b, A: 255}, baseY: float64(img.Bounds().Max.Y)}
}

func (p *Pencil) Line(b, v complex128) {
	f := b + v
	dx := real(v)
	dy := -imag(v)
	x1 := real(b) // begin
	y1 := p.baseY - imag(b)
	x2 := real(f) // final
	y2 := p.baseY - imag(f)
	if math.Abs(dx) > math.Abs(dy) { // mostly horizontal
		if x1 > x2 {
			x1, x2, y1, y2 = x2, x1, y2, y1
		}
		for x := x1; x <= x2; x += 1 {
			p.image.Set(int(math.Round(x)), int(math.Round(y1+(x-x1)*dy/dx)), p.color)
		}
	} else { // mostly vertical
		if y1 > y2 {
			y1, y2, x1, x2 = y2, y1, x2, x1
		}
		for y := y1; y <= y2; y += 1 {
			p.image.Set(int(math.Round(x1+(y-y1)*dx/dy)), int(math.Round(y)), p.color)
		}
	}
}

func (p *Pencil) Fill() {
	b := p.image.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			p.image.Set(x, y, p.color)
		}
	}
}

// Utilities: errors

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
