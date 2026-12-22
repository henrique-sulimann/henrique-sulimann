package main

import (
	"context"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

func sample(counts ...int) profile {
	start := time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)
	p := profile{created: time.Date(2016, 4, 26, 0, 0, 0, 0, time.UTC), allTime: 7035}
	for i, n := range counts {
		if i%7 == 0 {
			p.weeks = append(p.weeks, nil)
		}
		last := len(p.weeks) - 1
		p.weeks[last] = append(p.weeks[last], day{start.AddDate(0, 0, i), n})
		p.total += n
	}
	p.languages = []string{"Go", "HCL", "HCL"}
	return p
}

func TestSummarizeCountsStreakAcrossWeeks(t *testing.T) {
	s := summarize(sample(0, 1, 0, 0, 0, 2, 3, 4, 5, 0, 1, 0, 0, 0), time.Now())
	if s.total != 16 || s.active != 6 || s.streak != 4 || s.since != 2016 {
		t.Fatalf("got total=%d active=%d streak=%d since=%d", s.total, s.active, s.streak, s.since)
	}
	if s.peak != 1 || s.weeks[1].count != 10 {
		t.Fatalf("got peak week %d with %d contributions", s.peak, s.weeks[1].count)
	}
}

func TestTopLanguagesFoldsTheTail(t *testing.T) {
	got := topLanguages([]string{"Go", "HCL", "HCL", "Java", "TypeScript", "TypeScript", "TypeScript", "Smarty"}, 3)
	want := []langCount{{"TypeScript", 3}, {"HCL", 2}, {"Go", 1}, {"Other", 2}}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestThousands(t *testing.T) {
	for n, want := range map[int]string{0: "0", 999: "999", 3877: "3,877", 1234567: "1,234,567"} {
		if got := thousands(n); got != want {
			t.Errorf("thousands(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestDrawingsAreWellFormedAndMatchReadme(t *testing.T) {
	files := drawings(summarize(sample(make([]int, 371)...), time.Now()))
	for name, svg := range files {
		if strings.Contains(svg, "NaN") || strings.Contains(svg, "Inf") || strings.Contains(svg, "%!") {
			t.Errorf("%s has a broken number or format verb", name)
		}
		d := xml.NewDecoder(strings.NewReader(svg))
		for {
			if _, err := d.Token(); errors.Is(err, io.EOF) {
				break
			} else if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
		}
	}
	readme, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	refs := regexp.MustCompile(`assets/([a-z-]+\.svg)`).FindAllStringSubmatch(string(readme), -1)
	if len(refs) != len(files) {
		t.Errorf("README references %d drawings, generator writes %d", len(refs), len(files))
	}
	for _, r := range refs {
		if _, ok := files[r[1]]; !ok {
			t.Errorf("README references %s, which the generator does not write", r[1])
		}
	}
}

func TestReadmeKeepsWideDrawingWhenGitHubForcesDarkTheme(t *testing.T) {
	readme, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	pictures := strings.Split(string(readme), "<picture>")[1:]
	if len(pictures) != 3 {
		t.Fatalf("got %d pictures, want 3", len(pictures))
	}
	source := regexp.MustCompile(`<source media="[^"]*prefers-color-scheme: dark[^"]*" srcset="([^"]+)"`)
	for _, p := range pictures {
		first := source.FindStringSubmatch(p)
		if first == nil || strings.Contains(first[1], "narrow") {
			t.Errorf("first dark source must be the wide drawing, got %v", first)
		}
	}
}

func serve(t *testing.T, status int, bodies ...string) string {
	t.Helper()
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, bodies[min(calls, len(bodies)-1)])
		calls++
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestFetchReadsProfile(t *testing.T) {
	url := serve(t, http.StatusOK,
		`{"data":{"user":{"createdAt":"2016-04-26T04:54:00Z","contributionsCollection":{"contributionYears":[2026,2025],"contributionCalendar":{"totalContributions":5,"weeks":[{"contributionDays":[{"contributionCount":5,"date":"2026-01-04"}]}]}},"repositories":{"nodes":[{"primaryLanguage":{"name":"Go"}},{"primaryLanguage":null}]}}}}`,
		`{"data":{"user":{"y2026":{"contributionCalendar":{"totalContributions":5}},"y2025":{"contributionCalendar":{"totalContributions":7}}}}}`)
	p, err := fetch(context.Background(), url, "token", "someone")
	if err != nil {
		t.Fatal(err)
	}
	if p.total != 5 || p.allTime != 12 || len(p.languages) != 1 || p.weeks[0][0].count != 5 {
		t.Fatalf("got %+v", p)
	}
}

func TestFetchFailsInsteadOfDrawingBadData(t *testing.T) {
	zero := `{"data":{"user":{"createdAt":"2016-04-26T04:54:00Z","contributionsCollection":{"contributionYears":[],"contributionCalendar":{"totalContributions":0,"weeks":[]}},"repositories":{"nodes":[]}}}}`
	for name, tc := range map[string]struct {
		status     int
		body, want string
	}{
		"zero contributions": {http.StatusOK, zero, "zero contributions"},
		"graphql error":      {http.StatusOK, `{"errors":[{"message":"rate limited"}]}`, "rate limited"},
		"http error":         {http.StatusUnauthorized, `{}`, "401"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := fetch(context.Background(), serve(t, tc.status, tc.body), "token", "someone")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got error %v, want one containing %q", err, tc.want)
			}
		})
	}
}
