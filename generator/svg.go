package main

import (
	"fmt"
	"html"
	"math"
	"strings"
)

const (
	sans = `-apple-system,BlinkMacSystemFont,'Segoe UI','Noto Sans',Helvetica,Arial,sans-serif`
	mono = `ui-monospace,SFMono-Regular,'SF Mono',Menlo,Consolas,monospace`
)

type canvas struct {
	w, h  float64
	title string
	desc  string
	theme theme
	body  strings.Builder
}

func newCanvas(w, h float64, t theme, title, desc string) *canvas {
	return &canvas{w: w, h: h, theme: t, title: title, desc: desc}
}

func (c *canvas) add(format string, args ...any) {
	fmt.Fprintf(&c.body, format+"\n", args...)
}

func (c *canvas) text(x, y float64, class, anchor, s string) {
	c.add(`<text x="%.1f" y="%.1f" class="%s" text-anchor="%s">%s</text>`, x, y, class, anchor, html.EscapeString(s))
}

func (c *canvas) rect(x, y, w, h, r float64, fill, stroke string) {
	c.add(`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="%.1f" fill="%s" stroke="%s"/>`, x, y, w, h, r, fill, stroke)
}

func (c *canvas) rule(x1, y1, x2, y2 float64, stroke string) {
	c.add(`<path d="M%.1f %.1fL%.1f %.1f" stroke="%s" fill="none"/>`, x1, y1, x2, y2, stroke)
}

func (c *canvas) flow(x1, y1, x2, y2, speed, delay float64) {
	const dash = 8.0
	length := math.Hypot(x2-x1, y2-y1)
	d := fmt.Sprintf("M%.1f %.1fL%.1f %.1f", x1, y1, x2, y2)
	c.add(`<path d="%s" stroke="%s" stroke-width="2" fill="none"/>`, d, c.theme.line)
	c.add(`<path d="%s" class="packet" style="stroke-dasharray:%.0f %.0f;--end:-%.0fpx;--rest:-%.0fpx;animation-duration:%.1fs;animation-delay:-%.1fs"/>`,
		d, dash, length+2*dash, length+dash/2, length/2, (length+dash)/speed, delay)
}

func (c *canvas) String() string {
	t := c.theme
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" width="%.0f" height="%.0f" role="img" aria-labelledby="t d">`+"\n", c.w, c.h, c.w, c.h)
	fmt.Fprintf(&b, "<title id=\"t\">%s</title>\n<desc id=\"d\">%s</desc>\n", html.EscapeString(c.title), html.EscapeString(c.desc))
	fmt.Fprintf(&b, `<style>
text{font-family:%s;fill:%s}
.name{font-size:52px;font-weight:750;letter-spacing:-1.8px}
.role{font-size:17px;font-weight:600}
.lead{font-size:15px;fill:%s}
.label{font-size:13px;font-weight:600}
.tight{font-size:12px;font-weight:600}
.small{font-size:12px;fill:%s}
.stage{font-size:13px;fill:%s}
.slab{font-family:%s;font-size:12px;fill:%s;letter-spacing:.4px}
.hero{font-size:46px;font-weight:700;letter-spacing:-1.4px}
.value{font-size:18px;font-weight:650;font-variant-numeric:tabular-nums}
.packet{fill:none;stroke:%s;stroke-width:3.5;animation:move linear infinite}
.pulse{animation:pulse 4.5s ease-in-out infinite}
@keyframes move{from{stroke-dashoffset:12px}to{stroke-dashoffset:var(--end)}}
@keyframes pulse{0%%,70%%,100%%{opacity:0}20%%,45%%{opacity:1}}
@media (prefers-reduced-motion:reduce){.packet{animation:none;stroke-dashoffset:var(--rest)}.pulse{animation:none;opacity:0}}
</style>
`, sans, t.ink, t.muted, t.muted, t.muted, mono, t.muted, t.mark)
	b.WriteString(c.body.String())
	b.WriteString("</svg>\n")
	return b.String()
}
