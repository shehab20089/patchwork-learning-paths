package learning_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/shehab20089/patchwork-learning-paths/internal/catalog"
	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
)

func TestCheckProfile(t *testing.T) {
	f := newFixture(t)
	golang, sql := f.id("Golang"), f.id("SQL")

	known := func(level learning.Level, years int) []learning.KnownSkill {
		return []learning.KnownSkill{{Skill: sql, Level: level, Years: years}}
	}
	goal := learning.Goal{Kind: catalog.KindStack, Title: "Learn Go", Skills: f.ids("Golang")}

	tests := []struct {
		name    string
		profile learning.Profile
		wantErr string // empty: the profile is fine
	}{
		{"the demo profile", f.frontEnd("go-backend-developer"), ""},
		{"no goal yet", learning.Profile{Skills: known(learning.LevelBasic, 0)}, ""},
		{"empty profile", learning.Profile{}, ""},
		{"experience too long", learning.Profile{Experience: strings.Repeat("x", 2001)}, "experience is longer"},
		{"unknown skill", learning.Profile{Skills: []learning.KnownSkill{{Skill: 99999, Level: learning.LevelBasic}}}, "skill 99999 is not in the skill graph"},
		{"skill listed twice", learning.Profile{Skills: append(known(learning.LevelBasic, 1), known(learning.LevelStrong, 2)...)}, "SQL is listed twice"},
		{"unknown level", learning.Profile{Skills: known("expert", 1)}, `unknown level "expert"`},
		{"negative years", learning.Profile{Skills: known(learning.LevelBasic, -1)}, "years must be between"},
		{"too many years", learning.Profile{Skills: known(learning.LevelBasic, 61)}, "years must be between"},
		{"goal with unknown kind", learning.Profile{Goal: learning.Goal{Kind: "hobby", Title: "T", Skills: f.ids("Golang")}}, "unknown goal kind"},
		{"goal without title", learning.Profile{Goal: learning.Goal{Kind: catalog.KindRole, Title: "  ", Skills: f.ids("Golang")}}, "needs a title"},
		{"goal without skills", learning.Profile{Goal: learning.Goal{Kind: catalog.KindRole, Title: "T"}}, "at least one skill"},
		{"goal with unknown template", learning.Profile{Goal: learning.Goal{Kind: catalog.KindRole, Title: "T", Template: "nope", Skills: f.ids("Golang")}}, `template "nope" does not exist`},
		{"goal with unknown skill", learning.Profile{Goal: learning.Goal{Kind: catalog.KindRole, Title: "T", Skills: append(f.ids("Golang"), 99999)}}, "goal skill 99999"},
		{"goal lists a skill twice", learning.Profile{Goal: learning.Goal{Kind: catalog.KindRole, Title: "T", Skills: append(f.ids("Golang"), golang)}}, "lists Golang twice"},
		{"good goal in own words", learning.Profile{Goal: goal}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := f.pl.CheckProfile(tt.profile)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("CheckProfile = %v, want no error", err)
				}
				return
			}
			if !errors.Is(err, learning.ErrInvalid) {
				t.Fatalf("CheckProfile = %v, want an error that wraps ErrInvalid", err)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("CheckProfile error = %q, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestGoalFromTemplate(t *testing.T) {
	f := newFixture(t)

	goal, err := f.pl.GoalFromTemplate("serverless-backend")
	if err != nil {
		t.Fatalf("GoalFromTemplate: %v", err)
	}
	if goal.Kind != catalog.KindProject || goal.Title != "Serverless backend" || goal.Template != "serverless-backend" || len(goal.Skills) != 8 {
		t.Errorf("GoalFromTemplate = %+v, want the project \"Serverless backend\" with 8 skills", goal)
	}

	if _, err := f.pl.GoalFromTemplate("nope"); !errors.Is(err, learning.ErrInvalid) {
		t.Errorf("GoalFromTemplate(nope) = %v, want an error that wraps ErrInvalid", err)
	}
}
