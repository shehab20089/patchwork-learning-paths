package learning_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
)

// memStore is a Store that keeps learners in memory. It hands out copies, so
// a test notices a rule that changes a learner without saving it.
type memStore struct {
	mu       sync.Mutex
	learners map[string]learning.Learner
	saves    int
}

func newMemStore() *memStore {
	return &memStore{learners: make(map[string]learning.Learner)}
}

func (s *memStore) Learner(_ context.Context, user string) (learning.Learner, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.learners[user].Clone(), nil
}

func (s *memStore) Update(_ context.Context, user string, change func(*learning.Learner) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	l := s.learners[user].Clone()
	if err := change(&l); err != nil {
		return err
	}
	s.learners[user] = l
	s.saves++
	return nil
}

func TestServiceUnknownUser(t *testing.T) {
	f := newFixture(t)
	svc := learning.NewService(f.pl, newMemStore())
	ctx := context.Background()

	p, err := svc.Profile(ctx, "nobody")
	if err != nil {
		t.Fatalf("Profile: %v", err)
	}
	if p.Experience != "" || len(p.Skills) != 0 || !p.Goal.IsZero() {
		t.Errorf("Profile of an unknown user = %+v, want an empty profile", p)
	}

	view, err := svc.Path(ctx, "nobody")
	if err != nil {
		t.Fatalf("Path: %v", err)
	}
	if len(view.Modules) != 0 || len(view.Next) != 0 {
		t.Errorf("Path of an unknown user = %+v, want an empty path", view)
	}

	if _, err := svc.Module(ctx, "nobody", f.id("Golang")); !errors.Is(err, learning.ErrNotFound) {
		t.Errorf("Module of an unknown user = %v, want ErrNotFound", err)
	}
}

// TestServiceSavesEachStep walks through the demo with one call per step and
// reads everything back from the store.
func TestServiceSavesEachStep(t *testing.T) {
	f := newFixture(t)
	store := newMemStore()
	svc := learning.NewService(f.pl, store)
	ctx := context.Background()
	const user = "demo"

	// Profile, then the gap of the saved profile.
	if _, err := svc.SaveProfile(ctx, user, f.frontEnd("go-backend-developer")); err != nil {
		t.Fatalf("SaveProfile: %v", err)
	}
	saved, err := svc.Profile(ctx, user)
	if err != nil {
		t.Fatalf("Profile: %v", err)
	}
	if saved.Goal.Template != "go-backend-developer" || len(saved.Skills) != 6 {
		t.Fatalf("saved profile = %+v, want the Go backend goal and 6 skills", saved)
	}
	gap, err := svc.Gap(ctx, user)
	if err != nil {
		t.Fatalf("Gap: %v", err)
	}
	if len(gap.Missing) != 10 {
		t.Fatalf("gap = %d missing, want 10", len(gap.Missing))
	}

	// Path: the gap without Microservices, then JWT added by hand.
	var wanted []string
	for _, m := range gap.Missing {
		if m.Skill.Name != "Microservices" {
			wanted = append(wanted, m.Skill.Name)
		}
	}
	view, err := svc.CreatePath(ctx, user, f.ids(wanted...))
	if err != nil {
		t.Fatalf("CreatePath: %v", err)
	}
	if view.Progress.ModulesTotal != 9 {
		t.Fatalf("new path has %d modules, want 9", view.Progress.ModulesTotal)
	}
	view, err = svc.AddModule(ctx, user, f.id("JWT"), learning.SourceAdded)
	if err != nil {
		t.Fatalf("AddModule(JWT): %v", err)
	}
	if want := (learning.Progress{ModulesTotal: 10, ChecksTotal: 34}); view.Progress != want {
		t.Fatalf("progress after adding JWT = %+v, want %+v", view.Progress, want)
	}

	// Progress: start, tick, done.
	golang := f.id("Golang")
	detail, err := svc.Start(ctx, user, golang)
	if err != nil {
		t.Fatalf("Start(Golang): %v", err)
	}
	if detail.Status != learning.StatusInProgress {
		t.Errorf("Golang after Start has status %q, want %q", detail.Status, learning.StatusInProgress)
	}
	for n := 1; n <= detail.ChecksTotal; n++ {
		if detail, err = svc.SetCheck(ctx, user, golang, n, true); err != nil {
			t.Fatalf("SetCheck(Golang, %d): %v", n, err)
		}
	}
	if detail.ChecksDone != detail.ChecksTotal || !detail.Checks[0].Ticked {
		t.Errorf("Golang has %d of %d checks ticked after ticking all", detail.ChecksDone, detail.ChecksTotal)
	}
	out, err := svc.Done(ctx, user, golang)
	if err != nil {
		t.Fatalf("Done(Golang): %v", err)
	}
	if out.Module.Skill.Name != "Golang" || out.Module.Status != learning.StatusDone {
		t.Errorf("outcome module = %s (%s), want Golang (done)", out.Module.Skill.Name, out.Module.Status)
	}
	wantNames(t, "opened up by Golang", moduleNames(out.Unlocked), "Redis", "REST API")

	// Everything above is in the store, not only in the answers.
	view, err = svc.Path(ctx, user)
	if err != nil {
		t.Fatalf("Path: %v", err)
	}
	if want := (learning.Progress{ModulesDone: 1, ModulesTotal: 10, ChecksDone: 4, ChecksTotal: 34}); view.Progress != want {
		t.Errorf("saved progress = %+v, want %+v", view.Progress, want)
	}

	// Removing a module takes it out of the path.
	view, err = svc.RemoveModule(ctx, user, f.id("Kubernetes"))
	if err != nil {
		t.Fatalf("RemoveModule(Kubernetes): %v", err)
	}
	if view.Progress.ModulesTotal != 9 {
		t.Errorf("path has %d modules after removing one, want 9", view.Progress.ModulesTotal)
	}
	if _, err := svc.Module(ctx, user, f.id("Kubernetes")); !errors.Is(err, learning.ErrNotFound) {
		t.Errorf("Module(Kubernetes) after removing it = %v, want ErrNotFound", err)
	}
}

func TestServiceSavesNothingWhenARuleFails(t *testing.T) {
	f := newFixture(t)
	store := newMemStore()
	svc := learning.NewService(f.pl, store)
	ctx := context.Background()
	const user = "demo"

	if _, err := svc.SaveProfile(ctx, user, f.frontEnd("go-backend-developer")); err != nil {
		t.Fatalf("SaveProfile: %v", err)
	}
	if _, err := svc.CreatePath(ctx, user, f.ids("Golang", "SQL")); err != nil {
		t.Fatalf("CreatePath: %v", err)
	}
	if _, err := svc.SetCheck(ctx, user, f.id("Golang"), 1, true); err != nil {
		t.Fatalf("SetCheck: %v", err)
	}
	savesBefore := store.saves

	tests := []struct {
		name string
		call func() error
		want error
	}{
		{"done with open checks", func() error {
			_, err := svc.Done(ctx, user, f.id("Golang"))
			return err
		}, learning.ErrChecksOpen},
		{"start a module that is not in the path", func() error {
			_, err := svc.Start(ctx, user, f.id("Docker"))
			return err
		}, learning.ErrNotFound},
		{"tick a check that does not exist", func() error {
			_, err := svc.SetCheck(ctx, user, f.id("Golang"), 99, true)
			return err
		}, learning.ErrNotFound},
		{"add an unknown skill", func() error {
			_, err := svc.AddModule(ctx, user, 9999, learning.SourceAdded)
			return err
		}, learning.ErrInvalid},
		{"save a profile with an unknown skill", func() error {
			p := f.frontEnd("go-backend-developer")
			p.Skills = append(p.Skills, learning.KnownSkill{Skill: 9999, Level: learning.LevelBasic})
			_, err := svc.SaveProfile(ctx, user, p)
			return err
		}, learning.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.call(); !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
		})
	}

	if store.saves != savesBefore {
		t.Errorf("the store was saved %d times by failed calls, want 0", store.saves-savesBefore)
	}
	view, err := svc.Path(ctx, user)
	if err != nil {
		t.Fatalf("Path: %v", err)
	}
	if want := (learning.Progress{ModulesTotal: 2, ChecksDone: 1, ChecksTotal: view.Progress.ChecksTotal}); view.Progress != want {
		t.Errorf("progress after the failed calls = %+v, want %+v", view.Progress, want)
	}
}

func TestServicePreviewAndDraftGapSaveNothing(t *testing.T) {
	f := newFixture(t)
	store := newMemStore()
	svc := learning.NewService(f.pl, store)
	ctx := context.Background()
	const user = "demo"

	// A gap can be worked out for a profile that was never saved.
	gap, err := svc.GapFor(f.frontEnd("go-backend-developer"))
	if err != nil {
		t.Fatalf("GapFor: %v", err)
	}
	if len(gap.Missing) != 10 {
		t.Errorf("draft gap = %d missing, want 10", len(gap.Missing))
	}
	bad := f.frontEnd("go-backend-developer")
	bad.Goal.Skills = nil
	if _, err := svc.GapFor(bad); !errors.Is(err, learning.ErrInvalid) {
		t.Errorf("GapFor(a goal without skills) = %v, want ErrInvalid", err)
	}
	if store.saves != 0 {
		t.Fatalf("GapFor saved %d times, want 0", store.saves)
	}

	if _, err := svc.SaveProfile(ctx, user, f.frontEnd("go-backend-developer")); err != nil {
		t.Fatalf("SaveProfile: %v", err)
	}
	if _, err := svc.CreatePath(ctx, user, f.ids("Golang", "SQL", "REST API")); err != nil {
		t.Fatalf("CreatePath: %v", err)
	}
	savesBefore := store.saves

	change, err := svc.PreviewProfile(ctx, user, f.frontEnd("serverless-backend"))
	if err != nil {
		t.Fatalf("PreviewProfile: %v", err)
	}
	if len(change.Added) == 0 || len(change.Removed) == 0 {
		t.Errorf("preview = %d new and %d out, want both above 0", len(change.Added), len(change.Removed))
	}
	if store.saves != savesBefore {
		t.Errorf("PreviewProfile saved %d times, want 0", store.saves-savesBefore)
	}
	saved, err := svc.Profile(ctx, user)
	if err != nil {
		t.Fatalf("Profile: %v", err)
	}
	if saved.Goal.Template != "go-backend-developer" {
		t.Errorf("the preview changed the saved goal to %q", saved.Goal.Template)
	}

	// Saving the same profile does what the preview said.
	applied, err := svc.SaveProfile(ctx, user, f.frontEnd("serverless-backend"))
	if err != nil {
		t.Fatalf("SaveProfile: %v", err)
	}
	wantNames(t, "applied: new", moduleNames(applied.Added), moduleNames(change.Added)...)
	wantNames(t, "applied: out", moduleNames(applied.Removed), moduleNames(change.Removed)...)
}
