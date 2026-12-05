package learning_test

import (
	"testing"

	"github.com/shehab20089/patchwork-learning-paths/internal/catalog"
	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
)

// describe shows a missing skill with its reason, for example
// "SQL (parent of PostgreSQL)".
func describe(missing []learning.MissingSkill) []string {
	out := make([]string, 0, len(missing))
	for _, m := range missing {
		if m.Reason == learning.ReasonParent {
			out = append(out, m.Skill.Name+" (parent of "+m.For.Name+")")
		} else {
			out = append(out, m.Skill.Name+" ("+string(m.Reason)+")")
		}
	}
	return out
}

func TestGap(t *testing.T) {
	f := newFixture(t)

	tests := []struct {
		name        string
		known       []string
		goal        []string
		wantMissing []string
		wantHave    []string
	}{
		{
			name:  "goal skills and their parents, in path order",
			known: []string{"Git"},
			goal:  []string{"PostgreSQL", "Kubernetes", "AWS Lambda", "Git"},
			wantMissing: []string{
				"SQL (parent of PostgreSQL)", "PostgreSQL (goal)",
				"AWS (parent of AWS Lambda)", "Kubernetes (goal)", "AWS Lambda (goal)",
			},
			wantHave: []string{"Git"},
		},
		{
			name:        "knowing a child covers its parent",
			known:       []string{"PostgreSQL"},
			goal:        []string{"SQL", "MySQL"},
			wantMissing: []string{"MySQL (goal)"},
			wantHave:    []string{"SQL"},
		},
		{
			name:        "a goal skill is not listed as a parent, child first",
			goal:        []string{"PostgreSQL", "SQL"},
			wantMissing: []string{"SQL (goal)", "PostgreSQL (goal)"},
		},
		{
			name:        "a goal skill is not listed as a parent, parent first",
			goal:        []string{"SQL", "PostgreSQL"},
			wantMissing: []string{"SQL (goal)", "PostgreSQL (goal)"},
		},
		{
			name:        "an umbrella parent such as DevOps is not added",
			goal:        []string{"Kubernetes"},
			wantMissing: []string{"Kubernetes (goal)"},
		},
		{
			name:     "nothing is missing when the profile covers the goal",
			known:    []string{"Golang"},
			goal:     []string{"Golang"},
			wantHave: []string{"Golang"},
		},
		{
			name:  "no goal, no gap",
			known: []string{"Golang"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var p learning.Profile
			for _, name := range tt.known {
				p.Skills = append(p.Skills, learning.KnownSkill{Skill: f.id(name), Level: learning.LevelWorking, Years: 2})
			}
			if len(tt.goal) > 0 {
				p.Goal = learning.Goal{Kind: catalog.KindStack, Title: "Test goal", Skills: f.ids(tt.goal...)}
			}

			gap := f.pl.Gap(p)
			wantNames(t, "Missing", describe(gap.Missing), tt.wantMissing...)
			wantNames(t, "Have", skillNames(gap.Have), tt.wantHave...)
		})
	}
}

func TestGapForTheDemoGoal(t *testing.T) {
	f := newFixture(t)

	gap := f.pl.Gap(f.frontEnd("go-backend-developer"))

	var got []string
	for _, m := range gap.Missing {
		got = append(got, m.Skill.Name)
		if m.Reason != learning.ReasonGoal {
			t.Errorf("%s has reason %q, want %q", m.Skill.Name, m.Reason, learning.ReasonGoal)
		}
	}
	wantNames(t, "Missing", got,
		// Foundations
		"Golang", "Linux", "SQL",
		// Build
		"PostgreSQL", "Redis", "REST API",
		// Ship
		"Docker", "GitHub Actions", "Kubernetes", "Microservices",
	)
	if stages := []int{gap.Missing[0].Stage, gap.Missing[3].Stage, gap.Missing[6].Stage}; stages[0] != 1 || stages[1] != 2 || stages[2] != 3 {
		t.Errorf("stages of Golang, PostgreSQL and Docker = %v, want [1 2 3]", stages)
	}
}

func TestMissingSkillWhy(t *testing.T) {
	f := newFixture(t)

	gap := f.pl.Gap(learning.Profile{
		Goal: learning.Goal{Kind: catalog.KindStack, Title: "Test goal", Skills: f.ids("PostgreSQL")},
	})
	if len(gap.Missing) != 2 {
		t.Fatalf("len(Missing) = %d, want 2 (SQL and PostgreSQL)", len(gap.Missing))
	}
	if got, want := gap.Missing[0].Why(), "PostgreSQL builds on it."; got != want {
		t.Errorf("Why() of SQL = %q, want %q", got, want)
	}
	if got, want := gap.Missing[1].Why(), "Your goal needs it."; got != want {
		t.Errorf("Why() of PostgreSQL = %q, want %q", got, want)
	}
}
