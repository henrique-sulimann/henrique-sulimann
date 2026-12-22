package main

import (
	"fmt"
	"slices"
	"strconv"
	"time"
)

type day struct {
	date  time.Time
	count int
}

type week struct {
	start time.Time
	count int
}

type langCount struct {
	name  string
	repos int
}

type stats struct {
	total, allTime, active, streak int
	since                          int
	weeks                          []week
	peak                           int
	languages                      []langCount
	updated                        time.Time
}

func summarize(p profile, now time.Time) stats {
	s := stats{total: p.total, allTime: p.allTime, since: p.created.Year(), updated: now}
	run := 0
	for _, w := range p.weeks {
		sum := 0
		for _, d := range w {
			sum += d.count
			if d.count == 0 {
				run = 0
				continue
			}
			run++
			s.active++
			s.streak = max(s.streak, run)
		}
		if len(w) > 0 {
			s.weeks = append(s.weeks, week{w[0].date, sum})
		}
	}
	for i, w := range s.weeks {
		if w.count > s.weeks[s.peak].count {
			s.peak = i
		}
	}
	s.languages = topLanguages(p.languages, 3)
	return s
}

func topLanguages(names []string, keep int) []langCount {
	byName := map[string]int{}
	for _, n := range names {
		byName[n]++
	}
	var all []langCount
	for n, c := range byName {
		all = append(all, langCount{n, c})
	}
	slices.SortFunc(all, func(a, b langCount) int {
		if a.repos != b.repos {
			return b.repos - a.repos
		}
		if a.name < b.name {
			return -1
		}
		return 1
	})
	if len(all) <= keep+1 {
		return all
	}
	other := 0
	for _, l := range all[keep:] {
		other += l.repos
	}
	return append(all[:keep:keep], langCount{"Other", other})
}

func thousands(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

func statsPanel(t theme, narrow bool, s stats) string {
	desc := fmt.Sprintf("%s contributions in the last 12 months, %d active days, longest streak %d days, %s contributions since %d. Busiest week: %d contributions, week of %s.",
		thousands(s.total), s.active, s.streak, thousands(s.allTime), s.since, s.weeks[s.peak].count, s.weeks[s.peak].start.Format("January 2, 2006"))
	c := newCanvas(846, 262, t, "GitHub activity", desc)
	chartW, sideX, sideY, sideW := 530.0, 594.0, 0.0, 251.0
	if narrow {
		c.w, c.h = 420, 526
		chartW, sideX, sideY, sideW = 418, 1, 270, 418
	}

	c.text(0, 40, "hero", "start", thousands(s.total))
	c.text(1, 64, "lead", "start", "contributions in the last 12 months")
	weeklyBars(c, s, 1, 100, chartW, 120)

	y := sideY
	for _, r := range [][2]string{
		{"Active days", strconv.Itoa(s.active)},
		{"Longest streak", fmt.Sprintf("%d days", s.streak)},
		{fmt.Sprintf("Contributions since %d", s.since), thousands(s.allTime)},
	} {
		c.text(sideX, y+22, "stage", "start", r[0])
		c.text(sideX+sideW, y+23, "value", "end", r[1])
		c.rule(sideX, y+36, sideX+sideW, y+36, t.line)
		y += 37
	}
	languageBars(c, s.languages, sideX, y+22, sideW)
	if narrow {
		c.text(1, 518, "small", "start", "Updated "+s.updated.Format("January 2, 2006"))
	} else {
		c.text(sideX, 256, "small", "start", "Updated "+s.updated.Format("January 2, 2006"))
	}
	return c.String()
}

func weeklyBars(c *canvas, s stats, x, y, w, h float64) {
	t := c.theme
	peak := float64(max(1, s.weeks[s.peak].count))
	slot := w / float64(len(s.weeks))
	base := y + h
	lastLabel := -100.0
	for i, wk := range s.weeks {
		bx := x + float64(i)*slot
		bh := max(1.5, h*float64(wk.count)/peak)
		fill := t.bar
		if i == s.peak {
			fill = t.mark
		}
		r := min(2, bh/2)
		c.add(`<path d="M%.1f %.1fv-%.1fq0 -%.1f %.1f -%.1fh%.1fq%.1f 0 %.1f %.1fv%.1fz" fill="%s"/>`,
			bx, base, bh-r, r, r, r, slot-2-2*r, r, r, r, bh-r, fill)
		newMonth := i == 0 || wk.start.Month() != s.weeks[i-1].start.Month()
		if newMonth && int(wk.start.Month())%2 == 0 && bx-lastLabel > 40 && x+w-bx > 24 {
			c.text(bx, base+18, "small", "start", wk.start.Format("Jan"))
			lastLabel = bx
		}
	}
	c.rule(x, base+.5, x+w-2, base+.5, t.line)

	px := x + float64(s.peak)*slot
	label := fmt.Sprintf("%s in the week of %s", thousands(s.weeks[s.peak].count), s.weeks[s.peak].start.Format("Jan 2"))
	if px > x+w/2 {
		c.text(px-7, y+10, "small", "end", label)
	} else {
		c.text(px+slot+5, y+10, "small", "start", label)
	}
}

func languageBars(c *canvas, langs []langCount, x, y, w float64) {
	c.text(x, y, "stage", "start", "Public repositories by main language")
	most := 1
	for _, l := range langs {
		most = max(most, l.repos)
	}
	const labelW = 82.0
	for i, l := range langs {
		by := y + 12 + float64(i)*21
		bw := (w - labelW - 26) * float64(l.repos) / float64(most)
		c.text(x, by+11, "small", "start", l.name)
		c.add(`<path d="M%.1f %.1fh%.1fq3 0 3 3v4q0 3 -3 3h-%.1fz" fill="%s"/>`, x+labelW, by+1.5, bw-3, bw-3, c.theme.bar)
		c.text(x+labelW+bw+7, by+11, "small", "start", strconv.Itoa(l.repos))
	}
}
