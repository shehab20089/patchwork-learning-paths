package learning_test

import (
	"errors"
	"testing"

	"github.com/shehab20089/patchwork-learning-paths/internal/catalog"
	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// skillsOf returns the ids of the skills in a profile.
func skillsOf(p learning.Profile) []skillgraph.ID {
	ids := make([]skillgraph.ID, 0, len(p.Skills))
	for _, known := range p.Skills {
		ids = append(ids, known.Skill)
	}
	return ids
}

func TestCompareGoals(t *testing.T) {
	f := newFixture(t)
	frontEnd := f.frontEnd("go-backend-developer")

	fits, err := f.pl.CompareGoals(skillsOf(frontEnd))
	if err != nil {
		t.Fatalf("CompareGoals: %v", err)
	}
	if len(fits) < 2 {
		t.Fatalf("CompareGoals lists %d goals, want every goal of the catalog", len(fits))
	}

	// Every goal says what the gap analysis says for it.
	for _, fit := range fits {
		gap := f.pl.Gap(f.frontEnd(fit.Goal.ID))
		if fit.Hours != gap.Hours || fit.Missing != len(gap.Missing) || fit.Have != len(gap.Have) {
			t.Errorf("%s: %d hours, %d missing, %d covered; the gap says %d, %d and %d",
				fit.Goal.ID, fit.Hours, fit.Missing, fit.Have, gap.Hours, len(gap.Missing), len(gap.Have))
		}
	}

	// The demo goal, with numbers to check by hand: a front-end developer
	// has none of its ten skills.
	demo := fits[0]
	if demo.Goal.ID != "go-backend-developer" || demo.Hours != 176 || demo.Missing != 10 || demo.Have != 0 {
		t.Errorf("the first goal = %s with %d hours, %d missing, %d covered; want go-backend-developer with 176, 10 and 0",
			demo.Goal.ID, demo.Hours, demo.Missing, demo.Have)
	}

	// Of each kind, the goal with the fewest hours is the closest, and only
	// that one.
	fewest := make(map[catalog.GoalKind]int)
	closest := make(map[catalog.GoalKind][]learning.GoalFit)
	for _, fit := range fits {
		kind := fit.Goal.Kind
		if hours, seen := fewest[kind]; !seen || fit.Hours < hours {
			fewest[kind] = fit.Hours
		}
		if fit.Closest {
			closest[kind] = append(closest[kind], fit)
		}
	}
	for kind, hours := range fewest {
		if got := closest[kind]; len(got) != 1 || got[0].Hours != hours {
			t.Errorf("kind %q: the closest goals are %+v, want one goal with %d hours", kind, got, hours)
		}
	}
}

func TestCompareGoalsForOtherLearners(t *testing.T) {
	f := newFixture(t)

	t.Run("a learner who has every skill of a goal has nothing to learn for it", func(t *testing.T) {
		goal, err := f.pl.GoalFromTemplate("devops-engineer")
		if err != nil {
			t.Fatalf("GoalFromTemplate: %v", err)
		}
		fits, err := f.pl.CompareGoals(goal.Skills)
		if err != nil {
			t.Fatalf("CompareGoals: %v", err)
		}
		for _, fit := range fits {
			if fit.Goal.ID != "devops-engineer" {
				continue
			}
			if fit.Hours != 0 || fit.Missing != 0 || fit.Have != len(goal.Skills) || !fit.Closest {
				t.Errorf("devops-engineer = %d hours, %d missing, %d covered, closest %t; want 0, 0, %d and true",
					fit.Hours, fit.Missing, fit.Have, fit.Closest, len(goal.Skills))
			}
		}
	})

	t.Run("a learner without skills gets every goal in full", func(t *testing.T) {
		fits, err := f.pl.CompareGoals(nil)
		if err != nil {
			t.Fatalf("CompareGoals: %v", err)
		}
		for _, fit := range fits {
			if fit.Have != 0 || fit.Hours == 0 || fit.Missing < len(fit.Goal.Skills) {
				t.Errorf("%s = %d hours, %d missing, %d covered; want every skill of the goal missing",
					fit.Goal.ID, fit.Hours, fit.Missing, fit.Have)
			}
		}
	})

	t.Run("a skill that is not in the skill graph is refused", func(t *testing.T) {
		if _, err := f.pl.CompareGoals([]skillgraph.ID{f.id("Golang"), 9999}); !errors.Is(err, learning.ErrInvalid) {
			t.Errorf("CompareGoals with an unknown skill = %v, want ErrInvalid", err)
		}
	})
}
