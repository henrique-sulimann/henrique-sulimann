package main

import "fmt"

const heroDesc = "An animated hub and spoke drawing on a Google Cloud slab. GitHub Actions and Terraform feed an Argo CD hub, which delivers to GKE and reports to observability."

func hero(t theme, narrow bool) string {
	c := newCanvas(846, 356, t, "Henrique Sulimann, DevOps Engineer Specialist", heroDesc)
	s := scene{c: c, ox: 582, oy: 178, scale: 1}
	if narrow {
		c.w, c.h = 420, 500
		s.ox, s.oy, s.scale = 210, 342, .8
	}

	y := 122.0
	if narrow {
		y = 48
	}
	c.text(0, y, "name", "start", "Henrique")
	c.text(0, y+54, "name", "start", "Sulimann")
	c.text(1, y+91, "role", "start", "DevOps Engineer Specialist")
	if narrow {
		c.text(1, y+116, "lead", "start", "I build the cloud platform other engineers ship on.")
	} else {
		c.text(1, y+121, "lead", "start", "I build the cloud platform")
		c.text(1, y+143, "lead", "start", "other engineers ship on.")
	}

	steel := faces{t.faceTop, t.faceLeft, t.faceRight, t.edge}
	slab := faces{t.slabTop, t.slabLeft, t.slabRight, t.line}
	accent := faces{t.accentTop, t.accentLeft, t.accentRig, t.accentLeft}

	s.box(0, 0, -14, 300, 300, 14, slab)
	lx, ly := s.at(-138, 142, 0)
	c.add(`<text transform="matrix(%.3f %.3f %.3f %.3f %.1f %.1f)" class="slab">Google Cloud</text>`,
		.866*s.scale, .5*s.scale, -.866*s.scale, .5*s.scale, lx, ly)

	s.flow(-78, 0, -30, 0, 0)
	s.flow(0, -78, 0, -30, 1.2)
	s.flow(30, 0, 78, 0, 1.2)
	s.flow(0, 30, 0, 78, .6)

	terraform(s, 0, -104, steel)
	pipeline(s, -104, 0, steel)
	hub(s, steel, accent)
	cluster(s, 104, 0, steel, t)
	signals(s, 0, 104, steel, accent)

	label := func(x, y, z, dx, dy float64, anchor, name string) {
		px, py := s.at(x, y, z)
		c.text(px+dx, py+dy, "label", anchor, name)
	}
	label(-104, 0, 0, 14, -58*s.scale, "end", "GitHub Actions")
	label(0, -104, 0, -14, -74*s.scale, "start", "Terraform")
	label(0, 0, 58, 0, -30*s.scale, "middle", "Argo CD")
	label(104, 0, 0, -14, 98*s.scale, "start", "GKE")
	label(0, 104, 0, 14, 98*s.scale, "end", "Observability")
	return c.String()
}

func terraform(s scene, x, y float64, f faces) {
	for i := range 3 {
		s.box(x, y, float64(i)*15, 46, 46, 7, f)
	}
}

func pipeline(s scene, x, y float64, f faces) {
	s.box(x, y, 0, 56, 26, 6, f)
	for i := range 3 {
		s.box(x-18+float64(i)*18, y, 6, 12, 12, 12, f)
	}
}

func hub(s scene, f, accent faces) {
	s.box(0, 0, 0, 58, 58, 12, f)
	s.box(0, 0, 12, 40, 40, 38, f)
	s.box(0, 0, 50, 40, 40, 8, accent)
}

func cluster(s scene, x, y float64, f faces, t theme) {
	s.box(x, y, 0, 54, 54, 6, f)
	for i := range 9 {
		px, py := x-16+float64(i%3)*16, y-16+float64(i/3)*16
		s.box(px, py, 6, 10, 10, 10, f)
		s.lid(px, py, 16, 10, 10, t.accentTop, "pulse", fmt.Sprintf("animation-delay:-%.1fs", float64((i*5)%9)*.5))
	}
}

func signals(s scene, x, y float64, f, accent faces) {
	s.box(x, y, 0, 54, 54, 6, f)
	for i, h := range []float64{12, 26, 18, 38} {
		face := f
		if i == 3 {
			face = accent
		}
		s.box(x-19.5+float64(i)*13, y, 6, 8, 30, h, face)
	}
}
