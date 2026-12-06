package learning_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
)

func TestPace(t *testing.T) {
	today := time.Date(2026, time.December, 7, 10, 30, 0, 0, time.UTC)
	day := func(year int, month time.Month, day int) time.Time {
		return time.Date(year, month, day, 10, 30, 0, 0, time.UTC)
	}
	tests := []struct {
		name         string
		hoursLeft    int
		hoursPerWeek int
		weeks        int
		finishBy     time.Time
	}{
		{"the hours fill whole weeks", 120, 6, 20, day(2027, time.April, 26)},
		{"a part of a week counts as a week", 121, 6, 21, day(2027, time.May, 3)},
		{"one hour short of a whole week", 125, 6, 21, day(2027, time.May, 3)},
		{"less than one week of work", 5, 40, 1, day(2026, time.December, 14)},
		{"the most hours a week", 161, learning.MaxHoursPerWeek, 3, day(2026, time.December, 28)},
		{"nothing is left", 0, 6, 0, today},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			view := learning.PathView{HoursLeft: tt.hoursLeft, HoursPerWeek: tt.hoursPerWeek}
			got, ok := view.Pace(today)
			if !ok {
				t.Fatalf("Pace reports no pace, want one at %d hours a week", tt.hoursPerWeek)
			}
			if got.HoursPerWeek != tt.hoursPerWeek || got.Weeks != tt.weeks || !got.FinishBy.Equal(tt.finishBy) {
				t.Errorf("Pace = %d hours a week, %d weeks, until %s; want %d, %d and %s",
					got.HoursPerWeek, got.Weeks, got.FinishBy.Format(time.DateOnly),
					tt.hoursPerWeek, tt.weeks, tt.finishBy.Format(time.DateOnly))
			}
		})
	}

	t.Run("a learner who set no pace has none", func(t *testing.T) {
		if got, ok := (learning.PathView{HoursLeft: 120}).Pace(today); ok {
			t.Errorf("Pace = %+v, want none", got)
		}
	})
}

func TestSetPace(t *testing.T) {
	for _, hours := range []int{0, 1, 6, learning.MaxHoursPerWeek} {
		var l learning.Learner
		if err := l.SetPace(hours); err != nil || l.HoursPerWeek != hours {
			t.Errorf("SetPace(%d) = %v with %d saved, want no error and %d", hours, err, l.HoursPerWeek, hours)
		}
	}
	for _, hours := range []int{-1, learning.MaxHoursPerWeek + 1} {
		l := learning.Learner{HoursPerWeek: 6}
		if err := l.SetPace(hours); !errors.Is(err, learning.ErrInvalid) {
			t.Errorf("SetPace(%d) = %v, want ErrInvalid", hours, err)
		}
		if l.HoursPerWeek != 6 {
			t.Errorf("after a refused SetPace(%d) the pace is %d, want the old 6", hours, l.HoursPerWeek)
		}
	}
}

// TestServicePace checks that the pace is saved with the learner and comes
// back with every answer that holds the path.
func TestServicePace(t *testing.T) {
	f := newFixture(t)
	store := newMemStore()
	store.learners["demo"] = *f.goBackendLearner()
	svc := learning.NewService(f.pl, store)
	ctx := context.Background()

	view, err := svc.SetPace(ctx, "demo", 6)
	if err != nil {
		t.Fatalf("SetPace: %v", err)
	}
	if view.HoursPerWeek != 6 || len(view.Modules) == 0 {
		t.Fatalf("SetPace answers with %d hours a week and %d modules, want 6 and the path", view.HoursPerWeek, len(view.Modules))
	}

	// Reading the path, and changing it, both answer with the pace.
	if view, err = svc.Path(ctx, "demo"); err != nil || view.HoursPerWeek != 6 {
		t.Errorf("Path = %d hours a week, %v; want 6", view.HoursPerWeek, err)
	}
	if view, err = svc.RemoveModule(ctx, "demo", f.id("JWT")); err != nil || view.HoursPerWeek != 6 {
		t.Errorf("RemoveModule = %d hours a week, %v; want 6", view.HoursPerWeek, err)
	}

	// The pace is not part of the profile: a new goal keeps it.
	if _, err := svc.SaveProfile(ctx, "demo", f.frontEnd("devops-engineer")); err != nil {
		t.Fatalf("SaveProfile: %v", err)
	}
	if view, err = svc.Path(ctx, "demo"); err != nil || view.HoursPerWeek != 6 {
		t.Errorf("after a profile change: %d hours a week, %v; want 6", view.HoursPerWeek, err)
	}

	// A pace that breaks the rule is not saved.
	if _, err := svc.SetPace(ctx, "demo", learning.MaxHoursPerWeek+1); !errors.Is(err, learning.ErrInvalid) {
		t.Errorf("SetPace above the limit = %v, want ErrInvalid", err)
	}
	if view, err = svc.Path(ctx, "demo"); err != nil || view.HoursPerWeek != 6 {
		t.Errorf("after a refused pace: %d hours a week, %v; want 6", view.HoursPerWeek, err)
	}

	// Zero takes the pace away, and so does starting over.
	if view, err = svc.SetPace(ctx, "demo", 0); err != nil || view.HoursPerWeek != 0 {
		t.Errorf("SetPace(0) = %d hours a week, %v; want none", view.HoursPerWeek, err)
	}
	if _, err := svc.SetPace(ctx, "demo", 10); err != nil {
		t.Fatalf("SetPace: %v", err)
	}
	if err := svc.StartOver(ctx, "demo"); err != nil {
		t.Fatalf("StartOver: %v", err)
	}
	if view, err = svc.Path(ctx, "demo"); err != nil || view.HoursPerWeek != 0 {
		t.Errorf("after starting over: %d hours a week, %v; want none", view.HoursPerWeek, err)
	}
}
