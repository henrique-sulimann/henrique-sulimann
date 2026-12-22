package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func main() {
	login := flag.String("login", os.Getenv("GITHUB_REPOSITORY_OWNER"), "GitHub login to draw")
	out := flag.String("out", "../assets", "directory for the generated SVG files")
	flag.Parse()
	if err := run(*login, os.Getenv("GITHUB_TOKEN"), *out); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(login, token, out string) error {
	if login == "" || token == "" {
		return errors.New("set -login (or GITHUB_REPOSITORY_OWNER) and GITHUB_TOKEN")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	p, err := fetch(ctx, endpoint, token, login)
	if err != nil {
		return err
	}
	for name, svg := range drawings(summarize(p, time.Now().UTC())) {
		if err := os.WriteFile(filepath.Join(out, name), []byte(svg), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func drawings(s stats) map[string]string {
	files := map[string]string{}
	for _, t := range themes {
		for _, narrow := range []bool{false, true} {
			suffix := "-" + t.name + ".svg"
			if narrow {
				suffix = "-narrow" + suffix
			}
			files["hero"+suffix] = hero(t, narrow)
			files["delivery"+suffix] = delivery(t, narrow)
			files["activity"+suffix] = statsPanel(t, narrow, s)
		}
	}
	return files
}
