package learning_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

func TestRemoveAndAddKeepTicks(t *testing.T) {
	f := newFixture(t)
	l := f.goBackendLearner()
	sql := f.id("SQL")
	if err := f.pl.SetCheck(&l.Path, sql, 1, true); err != nil {
		t.Fatalf("SetCheck: %v", err)
	}

	if err := f.pl.Remove(&l.Path, sql); err != nil {
		t.Fatalf("Remove(SQL): %v", err)
	}
	view := f.pl.View(l.Path)
	if view.Progress.ModulesTotal != 9 || view.Progress.ChecksDone != 0 {
		t.Errorf("after Remove: %d modules and %d ticks, want 9 and 0", view.Progress.ModulesTotal, view.Progress.ChecksDone)
	}
	// PostgreSQL no longer waits for a module that is not in the path.
	if got := f.module(l.Path, "PostgreSQL"); !got.Ready {
		t.Errorf("PostgreSQL waits for %v after SQL was removed, want it ready", skillNames(got.WaitsFor))
	}
	if err := f.pl.Remove(&l.Path, sql); !errors.Is(err, learning.ErrNotFound) {
		t.Errorf("second Remove(SQL) = %v, want an error that wraps ErrNotFound", err)
	}

	if err := f.pl.Add(l, sql, learning.SourceAdded); err != nil {
		t.Fatalf("Add(SQL): %v", err)
	}
	got := f.module(l.Path, "SQL")
	if got.Status != learning.StatusInProgress || got.ChecksDone != 1 || got.Source != learning.SourceGoal {
		t.Errorf("SQL after it came back = %q, %d ticks, source %q; want in progress, 1 tick, source goal",
			got.Status, got.ChecksDone, got.Source)
	}
}

func TestAdd(t *testing.T) {
	f := newFixture(t)
	l := f.goBackendLearner()

	if err := f.pl.Add(l, f.id("Terraform"), learning.SourceCoach); err != nil {
		t.Fatalf("Add(Terraform): %v", err)
	}
	if got := f.module(l.Path, "Terraform"); got.Source != learning.SourceCoach || got.Status != learning.StatusNotStarted {
		t.Errorf("Terraform = source %q, status %q; want coach and not started", got.Source, got.Status)
	}

	// Adding a module that is already there changes nothing.
	if err := f.pl.Add(l, f.id("Golang"), learning.SourceAdded); err != nil {
		t.Fatalf("Add(Golang): %v", err)
	}
	if got := f.pl.View(l.Path).Progress.ModulesTotal; got != 11 {
		t.Errorf("ModulesTotal = %d, want 11", got)
	}
	if got := f.module(l.Path, "Golang").Source; got != learning.SourceGoal {
		t.Errorf("Golang has source %q after a second Add, want it to stay %q", got, learning.SourceGoal)
	}

	if err := f.pl.Add(l, 99999, learning.SourceAdded); !errors.Is(err, learning.ErrInvalid) {
		t.Errorf("Add(unknown skill) = %v, want an error that wraps ErrInvalid", err)
	}
	if err := f.pl.Add(l, f.id("Flutter"), learning.SourceGoal); !errors.Is(err, learning.ErrInvalid) {
		t.Errorf("Add(source goal) = %v, want an error that wraps ErrInvalid", err)
	}
}

func TestChangeProfileWithoutAPath(t *testing.T) {
	f := newFixture(t)
	l := &learning.Learner{}

	change, err := f.pl.ChangeProfile(l, f.frontEnd("go-backend-developer"))
	if err != nil {
		t.Fatalf("ChangeProfile: %v", err)
	}
	if len(l.Path.Modules) != 0 || len(change.Added) != 0 {
		t.Errorf("saving a first profile made a path with %d modules, want none", len(l.Path.Modules))
	}
	if l.Profile.Goal.Template != "go-backend-developer" {
		t.Errorf("the profile was not saved: %+v", l.Profile.Goal)
	}
}

func TestChangeProfileRejectsABadProfile(t *testing.T) {
	f := newFixture(t)
	l := f.goBackendLearner()
	bad := f.frontEnd("go-backend-developer")
	bad.Skills[0].Level = "expert"

	if _, err := f.pl.ChangeProfile(l, bad); !errors.Is(err, learning.ErrInvalid) {
		t.Errorf("ChangeProfile = %v, want an error that wraps ErrInvalid", err)
	}
	if _, err := f.pl.PreviewProfile(*l, bad); !errors.Is(err, learning.ErrInvalid) {
		t.Errorf("PreviewProfile = %v, want an error that wraps ErrInvalid", err)
	}
	if l.Profile.Skills[0].Level != learning.LevelStrong {
		t.Errorf("a rejected profile was saved")
	}
}

func TestChangeProfileWhenASkillIsLearnedElsewhere(t *testing.T) {
	f := newFixture(t)
	l := f.goBackendLearner()

	// The learner now lists Docker as a skill they have.
	p := f.frontEnd("go-backend-developer")
	p.Skills = append(p.Skills, learning.KnownSkill{Skill: f.id("Docker"), Level: learning.LevelBasic, Years: 1})

	change, err := f.pl.ChangeProfile(l, p)
	if err != nil {
		t.Fatalf("ChangeProfile: %v", err)
	}
	wantNames(t, "removed", moduleNames(change.Removed), "Docker")
	wantNames(t, "added", moduleNames(change.Added))
	// The path took 161 hours, and Docker was 12 of them.
	if change.HoursLeft != 149 {
		t.Errorf("hours left after the change = %d, want 149", change.HoursLeft)
	}
	if len(change.Kept) != 9 {
		t.Errorf("%d modules kept, want 9", len(change.Kept))
	}
	// Kubernetes came after Docker, and Docker is no longer in the path.
	if got := f.module(l.Path, "Kubernetes"); !got.Ready {
		t.Errorf("Kubernetes waits for %v, want it ready", skillNames(got.WaitsFor))
	}
}

func TestChangeProfileKeepsWhatTheLearnerRemoved(t *testing.T) {
	f := newFixture(t)
	l := f.goBackendLearner() // Microservices was left out by hand

	// The Java stack needs Microservices too.
	change, err := f.pl.ChangeProfile(l, f.frontEnd("java-spring-stack"))
	if err != nil {
		t.Fatalf("ChangeProfile: %v", err)
	}
	for _, mv := range append(change.Added, change.Kept...) {
		if mv.Skill.Name == "Microservices" {
			t.Errorf("Microservices is back in the path, want it to stay out until the learner adds it")
		}
	}

	// The learner can still bring it back by hand.
	if err := f.pl.Add(l, f.id("Microservices"), learning.SourceAdded); err != nil {
		t.Fatalf("Add(Microservices): %v", err)
	}
	if got := f.module(l.Path, "Microservices").Source; got != learning.SourceGoal {
		t.Errorf("Microservices has source %q, want %q", got, learning.SourceGoal)
	}
}

// TestAModuleTheLearnerBringsBackStays is a module that a new goal set aside
// and that the learner then wants anyway. The next profile change must leave
// it in the path.
func TestAModuleTheLearnerBringsBackStays(t *testing.T) {
	tests := []struct {
		name  string
		bring func(f fixture, l *learning.Learner) error
		want  learning.Source
	}{
		{"added by hand", func(f fixture, l *learning.Learner) error {
			return f.pl.Add(l, f.id("SQL"), learning.SourceAdded)
		}, learning.SourceAdded},
		{"taken from the coach", func(f fixture, l *learning.Learner) error {
			return f.pl.Add(l, f.id("SQL"), learning.SourceCoach)
		}, learning.SourceCoach},
		{"picked again in the setup", func(f fixture, l *learning.Learner) error {
			skills := []skillgraph.ID{f.id("SQL")}
			for _, mv := range f.pl.View(l.Path).Modules {
				skills = append(skills, mv.Skill.ID)
			}
			return f.pl.SetPath(l, skills)
		}, learning.SourceAdded},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			l := f.goBackendLearner()
			if err := f.pl.SetCheck(&l.Path, f.id("SQL"), 1, true); err != nil {
				t.Fatalf("SetCheck: %v", err)
			}

			// The serverless goal does not need SQL.
			serverless := f.frontEnd("serverless-backend")
			change, err := f.pl.ChangeProfile(l, serverless)
			if err != nil {
				t.Fatalf("ChangeProfile: %v", err)
			}
			if !slices.Contains(moduleNames(change.Removed), "SQL") {
				t.Fatalf("the new goal removed %v, want SQL among them", moduleNames(change.Removed))
			}

			if err := tt.bring(f, l); err != nil {
				t.Fatalf("bring SQL back: %v", err)
			}
			if got := f.module(l.Path, "SQL"); got.Source != tt.want || got.ChecksDone != 1 {
				t.Errorf("SQL after it came back = source %q, %d ticks; want %q and 1", got.Source, got.ChecksDone, tt.want)
			}

			// Saving the same profile again changes nothing.
			change, err = f.pl.ChangeProfile(l, serverless)
			if err != nil {
				t.Fatalf("ChangeProfile again: %v", err)
			}
			wantNames(t, "removed by the second save", moduleNames(change.Removed))
			wantNames(t, "added by the second save", moduleNames(change.Added))
			if !slices.Contains(moduleNames(change.Kept), "SQL") {
				t.Errorf("kept = %v, want SQL among them", moduleNames(change.Kept))
			}
		})
	}
}
