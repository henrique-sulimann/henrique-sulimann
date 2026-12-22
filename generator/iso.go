package main

import "fmt"

type scene struct {
	c      *canvas
	ox, oy float64
	scale  float64
}

type faces struct{ top, left, right, edge string }

func (s scene) at(x, y, z float64) (float64, float64) {
	return s.ox + (x-y)*0.866*s.scale, s.oy + ((x+y)*0.5-z)*s.scale
}

func (s scene) polygon(fill, stroke, class string, pts ...[3]float64) {
	d := ""
	for i, p := range pts {
		px, py := s.at(p[0], p[1], p[2])
		op := "L"
		if i == 0 {
			op = "M"
		}
		d += fmt.Sprintf("%s%.1f %.1f", op, px, py)
	}
	s.c.add(`<path d="%sZ" fill="%s" stroke="%s" stroke-width=".8" stroke-linejoin="round" class="%s"/>`, d, fill, stroke, class)
}

func (s scene) box(cx, cy, z, w, d, h float64, f faces) {
	x0, x1, y0, y1, t := cx-w/2, cx+w/2, cy-d/2, cy+d/2, z+h
	s.polygon(f.left, f.edge, "f", [3]float64{x0, y1, z}, [3]float64{x1, y1, z}, [3]float64{x1, y1, t}, [3]float64{x0, y1, t})
	s.polygon(f.right, f.edge, "f", [3]float64{x1, y0, z}, [3]float64{x1, y1, z}, [3]float64{x1, y1, t}, [3]float64{x1, y0, t})
	s.polygon(f.top, f.edge, "f", [3]float64{x0, y0, t}, [3]float64{x1, y0, t}, [3]float64{x1, y1, t}, [3]float64{x0, y1, t})
}

func (s scene) lid(cx, cy, z, w, d float64, fill, class, style string) {
	x0, x1, y0, y1 := cx-w/2, cx+w/2, cy-d/2, cy+d/2
	s.c.add(`<g class="%s" style="%s">`, class, style)
	s.polygon(fill, "none", "f", [3]float64{x0, y0, z}, [3]float64{x1, y0, z}, [3]float64{x1, y1, z}, [3]float64{x0, y1, z})
	s.c.add(`</g>`)
}

func (s scene) flow(x1, y1, x2, y2, delay float64) {
	ax, ay := s.at(x1, y1, 0)
	bx, by := s.at(x2, y2, 0)
	s.c.flow(ax, ay, bx, by, 24, delay)
}
