package export_test

import (
	"strings"
	"testing"
	"time"

	"github.com/shehab20089/patchwork-learning-paths/internal/catalog"
	"github.com/shehab20089/patchwork-learning-paths/internal/export"
	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

var today = time.Date(2026, time.December, 6, 21, 15, 0, 0, time.UTC)

// module returns a module for a report, with one check per given tick.
func module(name string, status learning.Status, hours, hoursLeft int, ready bool, ticks ...bool) learning.ModuleDetail {
	d := learning.ModuleDetail{ModuleView: learning.ModuleView{
		Skill: skillgraph.Skill{Name: name}, Status: status, Hours: hours, HoursLeft: hoursLeft, Ready: ready,
	}}
	for i, ticked := range ticks {
		d.Checks = append(d.Checks, learning.Check{
			Number: i + 1, Text: "I did part " + string(rune('A'+i)) + " of " + name, Ticked: ticked,
		})
	}
	return d
}

// sample returns the report of a small path: one module in every state.
func sample() learning.Report {
	golang := module("Golang", learning.StatusDone, 40, 0, false, true, true)
	golang.Checks[1].Link = "https://example.com/you/file-tool"
	sql := module("SQL", learning.StatusInProgress, 12, 8, false, true, false, false)
	sql.Checks[2].Link = "https://example.com/notes" // a link needs no tick
	return learning.Report{
		Goal: learning.Goal{Kind: catalog.KindRole, Title: "Go backend developer"},
		Path: learning.PathView{
			Progress:     learning.Progress{ModulesDone: 1, ModulesTotal: 4, ChecksDone: 3, ChecksTotal: 8},
			HoursTotal:   78,
			HoursLeft:    34,
			HoursPerWeek: 6,
		},
		Stages: []learning.StageReport{
			{Number: 1, Name: "Foundations", Modules: []learning.ModuleDetail{golang, sql}},
			{Number: 3, Name: "Ship", Modules: []learning.ModuleDetail{
				module("Docker", learning.StatusNotStarted, 16, 16, true, false, false),
				module("Kubernetes", learning.StatusNotStarted, 10, 10, false, false),
			}},
		},
	}
}

func TestMarkdown(t *testing.T) {
	// 34 hours at 6 a week are 6 weeks, which end on Sunday 17 January 2027.
	const want = `# My path toward Go backend developer

A role. Saved on 6 December 2026.

## Where I am

- 1 of 4 modules done, 3 of 8 checks ticked
- About 34 hours to go, of about 78
- At 6 hours a week you could finish in about 6 weeks, around 17 January 2027. A rough guide, not a deadline.

## Stage 1: Foundations

### 1. Golang (Done)

About 40 hours

- [x] I did part A of Golang
- [x] I did part B of Golang
  - Proof: https://example.com/you/file-tool

### 2. SQL (In progress)

About 8 hours to go, of about 12

- [x] I did part A of SQL
- [ ] I did part B of SQL
- [ ] I did part C of SQL
  - Proof: https://example.com/notes

## Stage 3: Ship

### 3. Docker (Ready next)

About 16 hours

- [ ] I did part A of Docker
- [ ] I did part B of Docker

### 4. Kubernetes (Later)

About 10 hours

- [ ] I did part A of Kubernetes
`
	if got := export.Markdown(sample(), today); got != want {
		t.Errorf("Markdown:\n%s\nwant:\n%s", got, want)
	}
}

func TestMarkdownTop(t *testing.T) {
	// top returns the file down to the first stage.
	top := func(r learning.Report) string {
		before, _, _ := strings.Cut(export.Markdown(r, today), "\n## Stage")
		return before
	}
	change := func(edit func(*learning.Report)) learning.Report {
		r := sample()
		edit(&r)
		return r
	}

	tests := []struct {
		name string
		r    learning.Report
		want []string // words that must be there
		not  []string // words that must not be there
	}{
		{
			name: "nothing is ticked yet",
			r:    change(func(r *learning.Report) { r.Path.HoursLeft = 78; r.Path.HoursPerWeek = 0 }),
			want: []string{"- About 78 hours of learning"},
			not:  []string{"to go", "a week"},
		},
		{
			name: "the path is finished",
			r:    change(func(r *learning.Report) { r.Path.HoursLeft = 0 }),
			want: []string{"- 1 of 4 modules done, 3 of 8 checks ticked"},
			not:  []string{"hour", "a week"},
		},
		{
			name: "one hour is left, at one hour a week",
			r:    change(func(r *learning.Report) { r.Path.HoursLeft = 1; r.Path.HoursPerWeek = 1 }),
			want: []string{
				"- About 1 hour to go, of about 78",
				"- At 1 hour a week you could finish in about 1 week, around 13 December. A rough guide, not a deadline.",
			},
		},
		{
			name: "eight weeks away the day is still named",
			r:    change(func(r *learning.Report) { r.Path.HoursLeft = 48 }),
			want: []string{"you could finish in about 8 weeks, around 31 January 2027."},
		},
		{
			name: "nine weeks away only the month is named",
			r:    change(func(r *learning.Report) { r.Path.HoursLeft = 49 }),
			want: []string{"you could finish in about 9 weeks, around February 2027."},
		},
		{
			name: "a year away the month is still named",
			r:    change(func(r *learning.Report) { r.Path.HoursLeft = 52; r.Path.HoursPerWeek = 1 }),
			want: []string{"- At 1 hour a week you could finish in about 52 weeks, around December 2027."},
		},
		{
			name: "more than a year away only the year is named",
			r:    change(func(r *learning.Report) { r.Path.HoursLeft = 53; r.Path.HoursPerWeek = 1 }),
			want: []string{"you could finish in more than 1 year, around 2027."},
		},
		{
			name: "years away",
			r:    change(func(r *learning.Report) { r.Path.HoursLeft = 170; r.Path.HoursPerWeek = 1 }),
			want: []string{"you could finish in more than 3 years, around 2030."},
		},
		{
			name: "a project",
			r:    change(func(r *learning.Report) { r.Goal.Kind = catalog.KindProject }),
			want: []string{"A project. Saved on 6 December 2026."},
		},
		{
			name: "a stack",
			r:    change(func(r *learning.Report) { r.Goal.Kind = catalog.KindStack }),
			want: []string{"A stack. Saved on 6 December 2026."},
		},
		{
			name: "a goal in the learner's own words, with line breaks",
			r:    change(func(r *learning.Report) { r.Goal.Title = "  A shop\n\n## for my\tteam \r\n" }),
			want: []string{"# My path toward A shop ## for my team"},
		},
		{
			name: "no goal",
			r:    change(func(r *learning.Report) { r.Goal = learning.Goal{} }),
			want: []string{"# My path", "Saved on 6 December 2026."},
			not:  []string{"toward", "A role"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := top(tt.r)
			for _, want := range tt.want {
				if !strings.Contains(got, want) {
					t.Errorf("%q is missing in:\n%s", want, got)
				}
			}
			for _, not := range tt.not {
				if strings.Contains(got, not) {
					t.Errorf("%q should not be in:\n%s", not, got)
				}
			}
			// The title is one line: the file has one "# " heading.
			if n := strings.Count("\n"+got, "\n# "); n != 1 {
				t.Errorf("the top has %d title lines, want 1:\n%s", n, got)
			}
		})
	}
}

func TestMarkdownModuleHours(t *testing.T) {
	tests := []struct {
		name string
		m    learning.ModuleDetail
		want string
	}{
		{"in progress with nothing ticked", module("Redis", learning.StatusInProgress, 10, 10, false, false), "### 1. Redis (In progress)\n\nAbout 10 hours to go\n\n- [ ]"},
		{"in progress with one hour left", module("Redis", learning.StatusInProgress, 10, 1, false, true, false), "About 1 hour to go, of about 10\n"},
		{"in progress with every check ticked", module("Redis", learning.StatusInProgress, 10, 0, false, true), "### 1. Redis (In progress)\n\nAbout 10 hours\n\n- [x]"},
		{"a module of one hour", module("Redis", learning.StatusNotStarted, 1, 1, true, false), "### 1. Redis (Ready next)\n\nAbout 1 hour\n\n"},
		{"no estimate", module("Redis", learning.StatusNotStarted, 0, 0, false, false), "### 1. Redis (Later)\n\n- [ ] I did part A of Redis\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := learning.Report{Stages: []learning.StageReport{{Number: 2, Name: "Build", Modules: []learning.ModuleDetail{tt.m}}}}
			if got := export.Markdown(r, today); !strings.Contains(got, tt.want) {
				t.Errorf("%q is missing in:\n%s", tt.want, got)
			}
		})
	}
}

func TestFileName(t *testing.T) {
	long := strings.Repeat("abcdefghi ", 12) // 120 characters, the longest goal
	tests := []struct{ name, goal, want string }{
		{"a ready-made goal", "Go backend developer", "my-path-go-backend-developer-2026-12-06.md"},
		{"signs and spaces", "  C# / .NET  (API) & more!  ", "my-path-c-net-api-more-2026-12-06.md"},
		{"digits", "Web 3.0 in 2027", "my-path-web-3-0-in-2027-2026-12-06.md"},
		{"letters with marks are left out", "Café für Ärzte", "my-path-caf-f-r-rzte-2026-12-06.md"},
		{"no plain letter at all", "مطور خلفي", "my-path-2026-12-06.md"},
		{"no goal", "", "my-path-2026-12-06.md"},
		{"what a header or a disk could trip over", "a\"b\\c/d:e\r\nf;g=h..", "my-path-a-b-c-d-e-f-g-h-2026-12-06.md"},
		{"cut at 60 characters, not at a dash", long, "my-path-" + strings.Repeat("abcdefghi-", 6)[:59] + "-2026-12-06.md"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := export.FileName(tt.goal, today)
			if got != tt.want {
				t.Errorf("FileName(%q) = %q, want %q", tt.goal, got, tt.want)
			}
			goal := strings.TrimSuffix(strings.TrimPrefix(got, "my-path"), "-2026-12-06.md")
			if len(goal) > 61 || strings.Contains(got, "--") || strings.Trim(got, "abcdefghijklmnopqrstuvwxyz0123456789-.") != "" {
				t.Errorf("FileName(%q) = %q, want at most 60 plain characters of the goal and single dashes", tt.goal, got)
			}
		})
	}
}
