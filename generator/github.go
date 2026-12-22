package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const endpoint = "https://api.github.com/graphql"

type profile struct {
	created        time.Time
	total, allTime int
	weeks          [][]day
	languages      []string
}

type calendar struct {
	ContributionCalendar struct {
		TotalContributions int
		Weeks              []struct {
			ContributionDays []struct {
				ContributionCount int
				Date              string
			}
		}
	}
}

func query(ctx context.Context, url, token, q string, vars map[string]any, out any) error {
	payload, err := json.Marshal(map[string]any{"query": q, "variables": vars})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("GitHub GraphQL returned %s", res.Status)
	}
	var envelope struct {
		Data   json.RawMessage
		Errors []struct{ Message string }
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return err
	}
	if len(envelope.Errors) > 0 {
		return fmt.Errorf("GitHub GraphQL error: %s", envelope.Errors[0].Message)
	}
	return json.Unmarshal(envelope.Data, out)
}

func fetch(ctx context.Context, url, token, login string) (profile, error) {
	var res struct {
		User struct {
			CreatedAt               time.Time
			ContributionsCollection struct {
				calendar
				ContributionYears []int
			}
			Repositories struct {
				Nodes []struct {
					PrimaryLanguage *struct{ Name string }
				}
			}
		}
	}
	err := query(ctx, url, token, `query($login:String!){user(login:$login){createdAt
contributionsCollection{contributionYears contributionCalendar{totalContributions weeks{contributionDays{contributionCount date}}}}
repositories(first:100,privacy:PUBLIC,ownerAffiliations:OWNER,isFork:false){nodes{primaryLanguage{name}}}}}`,
		map[string]any{"login": login}, &res)
	if err != nil {
		return profile{}, err
	}

	cal := res.User.ContributionsCollection.ContributionCalendar
	p := profile{created: res.User.CreatedAt, total: cal.TotalContributions}
	if p.total == 0 {
		return profile{}, errors.New("GitHub reported zero contributions; enable private contributions on the profile, or check the token")
	}
	for _, w := range cal.Weeks {
		var days []day
		for _, d := range w.ContributionDays {
			date, err := time.Parse(time.DateOnly, d.Date)
			if err != nil {
				return profile{}, err
			}
			days = append(days, day{date, d.ContributionCount})
		}
		p.weeks = append(p.weeks, days)
	}
	for _, r := range res.User.Repositories.Nodes {
		if r.PrimaryLanguage != nil {
			p.languages = append(p.languages, r.PrimaryLanguage.Name)
		}
	}
	p.allTime, err = allTime(ctx, url, token, login, res.User.ContributionsCollection.ContributionYears)
	return p, err
}

func allTime(ctx context.Context, url, token, login string, years []int) (int, error) {
	var q strings.Builder
	q.WriteString("query($login:String!){user(login:$login){")
	for _, y := range years {
		fmt.Fprintf(&q, `y%d:contributionsCollection(from:"%d-01-01T00:00:00Z",to:"%d-12-31T23:59:59Z"){contributionCalendar{totalContributions}} `, y, y, y)
	}
	q.WriteString("}}")
	var res struct{ User map[string]calendar }
	if err := query(ctx, url, token, q.String(), map[string]any{"login": login}, &res); err != nil {
		return 0, err
	}
	sum := 0
	for _, c := range res.User {
		sum += c.ContributionCalendar.TotalContributions
	}
	return sum, nil
}
