# How this profile works

`README.md` is the page GitHub shows on the profile. Its three drawings are SVG files in `assets/`, written by the Go program in `generator/`. The program uses the standard library only.

| Drawing | Source | Changes daily |
|---|---|---|
| `hero-*` | `generator/hero.go`, `generator/iso.go` | no |
| `delivery-*` | `generator/delivery.go` | no |
| `activity-*` | `generator/stats.go`, `generator/github.go` | yes |

Each drawing has four files: light and dark, wide and narrow. The `<picture>` tags in `README.md` choose one from the visitor's theme and screen width. Colors live in `generator/theme.go`.

Keep the wide dark `<source>` first in each `<picture>`. When a visitor fixes the dark theme in their GitHub settings, GitHub makes every dark source match at any width, and the first one wins. With the narrow file first, those visitors would see the phone layout on a desktop.

## Run it

```bash
cd generator
go test ./...
GITHUB_TOKEN=$(gh auth token) go run . -login henrique-sulimann -out ../assets
```

## Daily refresh

`.github/workflows/refresh.yaml` runs every day, on demand, and when `generator/` changes on `main`. It saves `assets/` to `main` when a file changed.

It uses the job's own `GITHUB_TOKEN`, so the drawings only contain what any visitor can already see. No personal token is stored.

- The totals depend on **Settings > Public profile > Include private contributions on my profile**. With it off, GitHub reports zero, and the program fails and keeps the last good drawings.
- Pull requests in private repositories are not visible to this token, so the drawing does not show a pull request count.
- GitHub disables scheduled workflows after 60 days without repository activity. The daily update counts as activity. If the job has been failing for that long, enable it again in the Actions tab.
