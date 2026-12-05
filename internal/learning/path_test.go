package learning_test

import (
	"errors"
	"testing"

	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
)

func TestSetPathAndView(t *testing.T) {
	f := newFixture(t)
	l := f.goBackendLearner()

	view := f.pl.View(l.Path)
	wantNames(t, "path order", moduleNames(view.Modules),
		// Foundations
		"Golang", "Linux", "SQL",
		// Build: JWT last, because it comes after REST API
		"PostgreSQL", "Redis", "REST API", "JWT",
		// Ship
		"Docker", "GitHub Actions", "Kubernetes",
	)
	if want := (learning.Progress{ModulesTotal: 10, ChecksTotal: 34}); view.Progress != want {
		t.Errorf("Progress = %+v, want %+v", view.Progress, want)
	}

	var ready []string
	for _, mv := range view.Modules {
		if mv.Status != learning.StatusNotStarted {
			t.Errorf("%s has status %q, want %q", mv.Skill.Name, mv.Status, learning.StatusNotStarted)
		}
		if mv.Ready {
			ready = append(ready, mv.Skill.Name)
		}
	}
	wantNames(t, "ready modules", ready, "Golang", "Linux", "SQL")

	tests := []struct {
		module     string
		wantWaits  []string
		wantSource learning.Source
	}{
		{"Golang", nil, learning.SourceGoal},
		{"PostgreSQL", []string{"SQL"}, learning.SourceGoal},
		{"REST API", []string{"Golang"}, learning.SourceGoal},
		{"JWT", []string{"REST API"}, learning.SourceAdded},
		{"GitHub Actions", []string{"Docker"}, learning.SourceGoal}, // Git is known, so it does not wait for it
	}
	for _, tt := range tests {
		mv := f.module(l.Path, tt.module)
		wantNames(t, tt.module+" waits for", skillNames(mv.WaitsFor), tt.wantWaits...)
		if mv.Source != tt.wantSource {
			t.Errorf("%s has source %q, want %q", tt.module, mv.Source, tt.wantSource)
		}
	}
}

func TestSetPathRejectsBadLists(t *testing.T) {
	f := newFixture(t)
	l := &learning.Learner{Profile: f.frontEnd("go-backend-developer")}

	if err := f.pl.SetPath(l, nil); !errors.Is(err, learning.ErrInvalid) {
		t.Errorf("SetPath(no skills) = %v, want an error that wraps ErrInvalid", err)
	}
	if err := f.pl.SetPath(l, append(f.ids("Golang"), 99999)); !errors.Is(err, learning.ErrInvalid) {
		t.Errorf("SetPath(unknown skill) = %v, want an error that wraps ErrInvalid", err)
	}
	if len(l.Path.Modules) != 0 {
		t.Errorf("a rejected SetPath left %d modules in the path, want 0", len(l.Path.Modules))
	}
}

func TestSetPathAgainKeepsProgress(t *testing.T) {
	f := newFixture(t)
	l := f.goBackendLearner()
	f.tickAll(&l.Path, "Golang")
	if _, err := f.pl.Done(&l.Path, f.id("Golang")); err != nil {
		t.Fatalf("Done(Golang): %v", err)
	}
	if err := f.pl.SetCheck(&l.Path, f.id("SQL"), 2, true); err != nil {
		t.Fatalf("SetCheck(SQL): %v", err)
	}

	// The learner goes back and asks for a shorter path, without Golang.
	if err := f.pl.SetPath(l, f.ids("SQL", "Docker")); err != nil {
		t.Fatalf("SetPath: %v", err)
	}

	view := f.pl.View(l.Path)
	wantNames(t, "path order", moduleNames(view.Modules), "Golang", "SQL", "Docker")
	if got := f.module(l.Path, "Golang").Status; got != learning.StatusDone {
		t.Errorf("Golang has status %q, want it to stay %q", got, learning.StatusDone)
	}
	if got := f.module(l.Path, "SQL"); got.Status != learning.StatusInProgress || got.ChecksDone != 1 {
		t.Errorf("SQL = %q with %d ticks, want in progress with 1 tick", got.Status, got.ChecksDone)
	}
}

func TestModuleDetail(t *testing.T) {
	f := newFixture(t)
	l := f.goBackendLearner()
	if err := f.pl.SetCheck(&l.Path, f.id("Golang"), 3, true); err != nil {
		t.Fatalf("SetCheck: %v", err)
	}

	detail, err := f.pl.Module(l.Path, f.id("Golang"))
	if err != nil {
		t.Fatalf("Module(Golang): %v", err)
	}
	if detail.Skill.Name != "Golang" || detail.General || len(detail.Learn) != 4 || len(detail.Checks) != 4 {
		t.Fatalf("Module(Golang) = %+v, want hand-written content with 4 learn points and 4 checks", detail)
	}
	for i, check := range detail.Checks {
		if check.Number != i+1 || check.Text == "" || check.Ticked != (check.Number == 3) {
			t.Errorf("check %d = %+v, want number %d, some text and ticked only for check 3", i, check, i+1)
		}
	}
	if detail.Status != learning.StatusInProgress || detail.ChecksDone != 1 {
		t.Errorf("status %q with %d ticks, want in progress with 1 tick", detail.Status, detail.ChecksDone)
	}

	// Microservices is in the gap but the learner left it out.
	for _, name := range []string{"Microservices", "Flutter"} {
		if _, err := f.pl.Module(l.Path, f.id(name)); !errors.Is(err, learning.ErrNotFound) {
			t.Errorf("Module(%s) = %v, want an error that wraps ErrNotFound", name, err)
		}
	}
}
