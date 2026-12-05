package learning_test

import (
	"errors"
	"testing"

	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

func TestStart(t *testing.T) {
	f := newFixture(t)
	l := f.goBackendLearner()
	golang, sql := f.id("Golang"), f.id("SQL")

	// Any number of modules can be in progress at once.
	// Starting Golang a second time changes nothing.
	for _, id := range []skillgraph.ID{golang, sql, golang} {
		if err := f.pl.Start(&l.Path, id); err != nil {
			t.Fatalf("Start(%d): %v", id, err)
		}
	}
	for _, name := range []string{"Golang", "SQL"} {
		if got := f.module(l.Path, name).Status; got != learning.StatusInProgress {
			t.Errorf("%s has status %q, want %q", name, got, learning.StatusInProgress)
		}
	}

	// PostgreSQL waits for SQL, but that is advice: it can still be started.
	if err := f.pl.Start(&l.Path, f.id("PostgreSQL")); err != nil {
		t.Errorf("Start(PostgreSQL) = %v, want no error", err)
	}

	if err := f.pl.Start(&l.Path, f.id("Flutter")); !errors.Is(err, learning.ErrNotFound) {
		t.Errorf("Start(Flutter) = %v, want an error that wraps ErrNotFound", err)
	}
}

func TestSetCheck(t *testing.T) {
	f := newFixture(t)
	l := f.goBackendLearner()
	golang := f.id("Golang")

	ticked := func() []int {
		t.Helper()
		detail, err := f.pl.Module(l.Path, golang)
		if err != nil {
			t.Fatalf("Module: %v", err)
		}
		var numbers []int
		for _, check := range detail.Checks {
			if check.Ticked {
				numbers = append(numbers, check.Number)
			}
		}
		return numbers
	}
	set := func(check int, on bool) {
		t.Helper()
		if err := f.pl.SetCheck(&l.Path, golang, check, on); err != nil {
			t.Fatalf("SetCheck(%d, %v): %v", check, on, err)
		}
	}

	set(3, true)
	if got := f.module(l.Path, "Golang").Status; got != learning.StatusInProgress {
		t.Errorf("status after the first tick = %q, want %q", got, learning.StatusInProgress)
	}
	set(1, true)
	set(3, true) // ticking twice counts once
	if got := ticked(); len(got) != 2 || got[0] != 1 || got[1] != 3 {
		t.Errorf("ticked checks = %v, want [1 3]", got)
	}
	set(1, false)
	set(2, false) // unticking an open check changes nothing
	if got := ticked(); len(got) != 1 || got[0] != 3 {
		t.Errorf("ticked checks = %v, want [3]", got)
	}

	for _, check := range []int{0, 5, -1} {
		if err := f.pl.SetCheck(&l.Path, golang, check, true); !errors.Is(err, learning.ErrNotFound) {
			t.Errorf("SetCheck(check %d) = %v, want an error that wraps ErrNotFound", check, err)
		}
	}
}

func TestDone(t *testing.T) {
	f := newFixture(t)
	l := f.goBackendLearner()
	golang := f.id("Golang")

	// Not while a check is open.
	if err := f.pl.SetCheck(&l.Path, golang, 1, true); err != nil {
		t.Fatalf("SetCheck: %v", err)
	}
	if _, err := f.pl.Done(&l.Path, golang); !errors.Is(err, learning.ErrChecksOpen) {
		t.Fatalf("Done with open checks = %v, want an error that wraps ErrChecksOpen", err)
	}
	if got := f.module(l.Path, "Golang").Status; got != learning.StatusInProgress {
		t.Errorf("status after a refused Done = %q, want %q", got, learning.StatusInProgress)
	}

	f.tickAll(&l.Path, "Golang")
	out, err := f.pl.Done(&l.Path, golang)
	if err != nil {
		t.Fatalf("Done: %v", err)
	}
	if got := f.module(l.Path, "Golang"); got.Status != learning.StatusDone || got.Ready {
		t.Errorf("Golang = status %q, ready %v; want done and not ready", got.Status, got.Ready)
	}
	wantNames(t, "unlocked", moduleNames(out.Unlocked), "Redis", "REST API")
	if want := (learning.Progress{ModulesDone: 1, ModulesTotal: 10, ChecksDone: 4, ChecksTotal: 34}); out.Progress != want {
		t.Errorf("Progress = %+v, want %+v", out.Progress, want)
	}
	if out.PathDone {
		t.Errorf("PathDone = true, want false")
	}

	// Marking it done again is fine and unlocks nothing new.
	again, err := f.pl.Done(&l.Path, golang)
	if err != nil || len(again.Unlocked) != 0 {
		t.Errorf("second Done = %d unlocked, %v; want 0 and no error", len(again.Unlocked), err)
	}

	// A done module has every check ticked, so unticking one reopens it.
	if err := f.pl.SetCheck(&l.Path, golang, 2, false); err != nil {
		t.Fatalf("SetCheck: %v", err)
	}
	if got := f.module(l.Path, "Golang").Status; got != learning.StatusInProgress {
		t.Errorf("status after unticking a done module = %q, want %q", got, learning.StatusInProgress)
	}
	wantNames(t, "REST API waits for", skillNames(f.module(l.Path, "REST API").WaitsFor), "Golang")
}

func TestNext(t *testing.T) {
	f := newFixture(t)
	l := f.goBackendLearner()

	describe := func(steps []learning.NextStep) []string {
		out := make([]string, 0, len(steps))
		for _, s := range steps {
			out = append(out, s.Module.Skill.Name+" ("+string(s.Because)+")")
		}
		return out
	}

	wantNames(t, "next on a fresh path", describe(f.pl.View(l.Path).Next),
		"Golang (ready)", "Linux (ready)", "SQL (ready)")

	if err := f.pl.Start(&l.Path, f.id("SQL")); err != nil {
		t.Fatalf("Start: %v", err)
	}
	wantNames(t, "next with one module in progress", describe(f.pl.View(l.Path).Next), "SQL (in_progress)")

	f.tickAll(&l.Path, "Golang")
	out, err := f.pl.Done(&l.Path, f.id("Golang"))
	if err != nil {
		t.Fatalf("Done: %v", err)
	}
	wantNames(t, "next after Golang is done", describe(out.Next),
		"SQL (in_progress)", "Redis (unlocked)", "REST API (unlocked)")
}

func TestDoneOnTheLastModule(t *testing.T) {
	f := newFixture(t)
	l := &learning.Learner{}
	if err := f.pl.SetPath(l, f.ids("JWT")); err != nil {
		t.Fatalf("SetPath: %v", err)
	}

	f.tickAll(&l.Path, "JWT")
	out, err := f.pl.Done(&l.Path, f.id("JWT"))
	if err != nil {
		t.Fatalf("Done: %v", err)
	}
	if !out.PathDone || len(out.Next) != 0 || len(out.Unlocked) != 0 {
		t.Errorf("Done on the last module = %+v, want PathDone with nothing next", out)
	}
	if !f.pl.View(l.Path).Done {
		t.Errorf("the path with its only module done has Done = false, want true")
	}
}

// A finished path is open again as soon as something is left to do.
func TestAFinishedPathOpensAgain(t *testing.T) {
	f := newFixture(t)
	finished := func(t *testing.T) *learning.Learner {
		t.Helper()
		l := &learning.Learner{}
		if err := f.pl.SetPath(l, f.ids("JWT")); err != nil {
			t.Fatalf("SetPath: %v", err)
		}
		f.tickAll(&l.Path, "JWT")
		if _, err := f.pl.Done(&l.Path, f.id("JWT")); err != nil {
			t.Fatalf("Done: %v", err)
		}
		return l
	}

	t.Run("a check is unticked", func(t *testing.T) {
		l := finished(t)
		if err := f.pl.SetCheck(&l.Path, f.id("JWT"), 1, false); err != nil {
			t.Fatalf("SetCheck: %v", err)
		}
		if f.pl.View(l.Path).Done {
			t.Errorf("Done = true with an open check, want false")
		}
	})

	t.Run("a module is added", func(t *testing.T) {
		l := finished(t)
		if err := f.pl.SetPath(l, f.ids("JWT", "Redis")); err != nil {
			t.Fatalf("SetPath: %v", err)
		}
		if f.pl.View(l.Path).Done {
			t.Errorf("Done = true with a new module, want false")
		}
	})

	t.Run("a path without modules is not done", func(t *testing.T) {
		if f.pl.View(learning.Path{}).Done {
			t.Errorf("Done = true for an empty path, want false")
		}
	})
}
