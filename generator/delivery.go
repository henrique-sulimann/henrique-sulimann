package main

const deliveryDesc = "Four kinds of change and how each reaches Google Cloud. Services: GitHub Actions, Argo CD, GKE. App infrastructure: GitHub Actions, Argo CD with Config Connector, then databases, Redis and queues. Frontends: GitHub Actions, then a storage bucket behind a load balancer and CDN. Foundations: Terraform applied by Atlantis from the pull request, then projects, VPC, GKE and DNS. OpenTelemetry, Google Cloud Observability and Sentry watch all of it."

type step struct {
	lane, span, stage int
	title             string
	note              []string
	solid             bool
}

type link struct{ lane, from, to int }

var deliverySteps = []step{
	{0, 1, 0, "Service", []string{"code, Helm values"}, false},
	{1, 1, 0, "App infra", []string{"YAML, same repo"}, false},
	{2, 1, 0, "Frontend", []string{"SPA bundle"}, false},
	{3, 1, 0, "Foundation", []string{"Terraform module"}, false},
	{0, 3, 1, "GitHub Actions", []string{"custom actions"}, true},
	{3, 1, 1, "Atlantis", []string{"plan, apply on PR"}, true},
	{0, 2, 2, "Argo CD", []string{"Helm, GitOps sync"}, true},
	{0, 1, 3, "GKE", []string{"microservices"}, false},
	{1, 1, 3, "Data services", []string{"SQL, Redis, queues"}, false},
	{2, 1, 3, "Cloud CDN", []string{"bucket, balancer"}, false},
	{3, 1, 3, "Landing zone", []string{"projects, VPC, DNS"}, false},
}

var deliveryLinks = []link{
	{0, 0, 1}, {1, 0, 1}, {2, 0, 1}, {3, 0, 1},
	{0, 1, 2}, {1, 1, 2}, {2, 1, 3},
	{0, 2, 3}, {1, 2, 3}, {3, 1, 3},
}

func delivery(t theme, narrow bool) string {
	if narrow {
		return deliveryNarrow(t)
	}
	const (
		top, laneH, boxH = 34.0, 66.0, 50.0
		boxW, stageStep  = 158.0, 228.6
	)
	c := newCanvas(846, 368, t, "How a change reaches Google Cloud", deliveryDesc)
	for i, s := range []string{"You push", "The pipeline runs", "Git is the source of truth", "It runs on Google Cloud"} {
		c.text(1+float64(i)*stageStep, 14, "stage", "start", s)
	}
	for i, l := range deliveryLinks {
		y := top + float64(l.lane)*laneH + boxH/2
		x1, x2 := 1+float64(l.from)*stageStep+boxW, 1+float64(l.to)*stageStep
		c.flow(x1, y, x2, y, 38-3*float64(l.lane), float64(i)*.7)
	}
	for _, s := range deliverySteps {
		x, y := 1+float64(s.stage)*stageStep, top+float64(s.lane)*laneH
		h := float64(s.span-1)*laneH + boxH
		stepBox(c, x, y, boxW, h, s)
		c.text(x+14, y+h/2-3, "label", "start", s.title)
		c.text(x+14, y+h/2+14, "small", "start", s.note[0])
	}
	watch(c, 1, top+4*laneH+4, 844, "Watched end to end: OpenTelemetry, Google Cloud Observability, Sentry for frontends")
	return c.String()
}

func deliveryNarrow(t theme) string {
	const colW, boxW, stageH, boxH = 106.0, 100.0, 92.0, 56.0
	c := newCanvas(420, 424, t, "How a change reaches Google Cloud", deliveryDesc)
	for i, l := range deliveryLinks {
		x := 1 + float64(l.lane)*colW + boxW/2
		y1, y2 := 1+float64(l.from)*stageH+boxH, 1+float64(l.to)*stageH
		c.flow(x, y1, x, y2, 26-2*float64(l.lane), float64(i)*.7)
	}
	short := map[string][2]string{
		"Service": {"code, Helm", ""}, "App infra": {"YAML, same", "repo"}, "Frontend": {"SPA bundle", ""}, "Foundation": {"Terraform", ""},
		"GitHub Actions": {"custom actions", ""}, "Atlantis": {"plan, apply", "on the PR"}, "Argo CD": {"Helm, GitOps sync", ""},
		"GKE": {"microservices", ""}, "Data services": {"SQL, Redis,", "queues"}, "Cloud CDN": {"bucket,", "balancer"}, "Landing zone": {"projects,", "VPC, DNS"},
	}
	for _, s := range deliverySteps {
		x, y := 1+float64(s.lane)*colW, 1+float64(s.stage)*stageH
		w := float64(s.span-1)*colW + boxW
		stepBox(c, x, y, w, boxH, s)
		note := short[s.title]
		dy := 24.0
		if note[1] != "" {
			dy = 17
		}
		c.text(x+w/2, y+dy, "tight", "middle", s.title)
		c.text(x+w/2, y+dy+16, "small", "middle", note[0])
		if note[1] != "" {
			c.text(x+w/2, y+dy+30, "small", "middle", note[1])
		}
	}
	c.rect(1, 356, 418, 62, 6, "none", t.line)
	c.text(210, 382, "label", "middle", "Watched end to end")
	c.text(210, 402, "small", "middle", "OpenTelemetry, Google Cloud Observability, Sentry")
	return c.String()
}

func stepBox(c *canvas, x, y, w, h float64, s step) {
	fill, stroke := "none", c.theme.line
	if s.solid {
		fill, stroke = c.theme.slabTop, c.theme.edge
	}
	c.rect(x, y, w, h, 6, fill, stroke)
}

func watch(c *canvas, x, y, w float64, s string) {
	c.rect(x, y, w, 44, 6, "none", c.theme.line)
	c.add(`<circle cx="%.1f" cy="%.1f" r="4" fill="%s"/>`, x+18, y+22, c.theme.mark)
	c.text(x+32, y+26.5, "small", "start", s)
}
