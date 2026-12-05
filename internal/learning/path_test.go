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

func TestHours(t *testing.T) {
	f := newFixture(t)
	l := f.goBackendLearner()

	// Golang 40, Linux 15, SQL 20, PostgreSQL 15, Redis 8, REST API 15, JWT 5,
	// Docker 12, GitHub Actions 6 and Kubernetes 25.
	const total = 161
	wantLeft := func(when string, want int) {
		t.Helper()
		view := f.pl.View(l.Path)
		if view.HoursTotal != total || view.HoursLeft != want {
			t.Errorf("%s: %d of %d hours left, want %d of %d", when, view.HoursLeft, view.HoursTotal, want, total)
		}
	}
	tick := func(module string, check int) {
		t.Helper()
		if err := f.pl.SetCheck(&l.Path, f.id(module), check, true); err != nil {
			t.Fatalf("SetCheck(%s, %d): %v", module, check, err)
		}
	}

	wantLeft("a new path", total)

	// One of the four checks of Golang: three quarters of its 40 hours are left.
	tick("Golang", 1)
	if got := f.module(l.Path, "Golang"); got.Hours != 40 || got.HoursLeft != 30 {
		t.Errorf("Golang with 1 of 4 checks = %d of %d hours left, want 30 of 40", got.HoursLeft, got.Hours)
	}
	wantLeft("after a tick in Golang", total-10)

	// One of the three checks of JWT: two thirds of 5 hours, rounded up.
	tick("JWT", 1)
	if got := f.module(l.Path, "JWT").HoursLeft; got != 4 {
		t.Errorf("JWT with 1 of 3 checks = %d hours left, want 4", got)
	}
	wantLeft("after a tick in JWT", total-10-1)

	// A module with every check ticked takes no more time, done or not.
	f.tickAll(&l.Path, "Golang")
	wantLeft("after every check of Golang", total-40-1)
	if _, err := f.pl.Done(&l.Path, f.id("Golang")); err != nil {
		t.Fatalf("Done: %v", err)
	}
	if got := f.module(l.Path, "Golang"); got.Hours != 40 || got.HoursLeft != 0 {
		t.Errorf("Golang when done = %d of %d hours left, want 0 of 40", got.HoursLeft, got.Hours)
	}
	wantLeft("after Golang is done", total-40-1)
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

// TestOneAlternativeIsEnough is a path with two languages. REST API is better
// learned after a language, and one is enough: it waits for one of them, and
// it is ready when either is done.
func TestOneAlternativeIsEnough(t *testing.T) {
	f := newFixture(t)
	l := &learning.Learner{Profile: f.frontEnd("go-backend-developer")}
	if err := f.pl.SetPath(l, f.ids("Golang", "Python", "REST API")); err != nil {
		t.Fatalf("SetPath: %v", err)
	}
	waits := func() []string { return skillNames(f.module(l.Path, "REST API").WaitsFor) }

	wantNames(t, "path order", moduleNames(f.pl.View(l.Path).Modules), "Golang", "Python", "REST API")
	wantNames(t, "REST API waits for", waits(), "Golang")

	// It waits for the language the learner works on.
	if err := f.pl.Start(&l.Path, f.id("Python")); err != nil {
		t.Fatalf("Start(Python): %v", err)
	}
	wantNames(t, "REST API waits for, with Python started", waits(), "Python")

	f.tickAll(&l.Path, "Python")
	out, err := f.pl.Done(&l.Path, f.id("Python"))
	if err != nil {
		t.Fatalf("Done(Python): %v", err)
	}
	wantNames(t, "opened up by Python", moduleNames(out.Unlocked), "REST API")
	if got := f.module(l.Path, "REST API"); !got.Ready {
		t.Errorf("REST API waits for %v after Python is done, want it ready", skillNames(got.WaitsFor))
	}
}
