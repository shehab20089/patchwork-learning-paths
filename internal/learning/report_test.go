package learning_test

import (
	"context"
	"errors"
	"testing"

	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
)

func TestReport(t *testing.T) {
	f := newFixture(t)
	l := f.goBackendLearner()
	l.HoursPerWeek = 6
	f.tickAll(&l.Path, "Golang")
	if _, err := f.pl.Done(&l.Path, f.id("Golang")); err != nil {
		t.Fatalf("Done: %v", err)
	}
	if err := f.pl.SetLink(&l.Path, f.id("Golang"), 2, "https://example.com/tool"); err != nil {
		t.Fatalf("SetLink: %v", err)
	}
	// A module that was removed is not in the report.
	if err := f.pl.Remove(&l.Path, f.id("JWT")); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	report, err := f.pl.Report(*l)
	if err != nil {
		t.Fatalf("Report: %v", err)
	}
	if report.Goal.Title != "Go backend developer" {
		t.Errorf("the goal of the report is %q, want the goal of the profile", report.Goal.Title)
	}

	// The path of the report is the path the screens show, with the pace.
	view := f.pl.View(l.Path)
	if report.Path.Progress != view.Progress || report.Path.HoursLeft != view.HoursLeft || report.Path.HoursPerWeek != 6 {
		t.Errorf("the report says %+v, %d hours left at %d a week; want %+v, %d and 6",
			report.Path.Progress, report.Path.HoursLeft, report.Path.HoursPerWeek, view.Progress, view.HoursLeft)
	}

	// Every module of the path is there once, in path order, under its stage.
	var got []string
	last := 0
	for _, stage := range report.Stages {
		if stage.Number <= last || stage.Name == "" || len(stage.Modules) == 0 {
			t.Errorf("stage %d %q with %d modules comes after stage %d: want rising stages with a name and modules",
				stage.Number, stage.Name, len(stage.Modules), last)
		}
		last = stage.Number
		for _, m := range stage.Modules {
			if m.Stage != stage.Number {
				t.Errorf("%s of stage %d is listed under stage %d", m.Skill.Name, m.Stage, stage.Number)
			}
			if len(m.Checks) != m.ChecksTotal || m.ChecksTotal == 0 {
				t.Errorf("%s has %d checks in the report, want all %d", m.Skill.Name, len(m.Checks), m.ChecksTotal)
			}
			got = append(got, m.Skill.Name)
		}
	}
	wantNames(t, "modules of the report", got, moduleNames(view.Modules)...)

	// A module carries its status, its ticks and its links.
	golang := report.Stages[0].Modules[0]
	if golang.Skill.Name != "Golang" || golang.Status != learning.StatusDone || golang.ChecksDone != golang.ChecksTotal {
		t.Fatalf("the first module is %s, %s with %d of %d checks; want Golang, done", golang.Skill.Name, golang.Status, golang.ChecksDone, golang.ChecksTotal)
	}
	for _, check := range golang.Checks {
		wantLink := ""
		if check.Number == 2 {
			wantLink = "https://example.com/tool"
		}
		if !check.Ticked || check.Link != wantLink || check.Text == "" {
			t.Errorf("check %d of Golang: ticked = %v, link %q, words %q; want ticked, the link %q and words",
				check.Number, check.Ticked, check.Link, check.Text, wantLink)
		}
	}
}

func TestReportNeedsAPath(t *testing.T) {
	f := newFixture(t)

	// No learner, a learner with only a profile, and a learner whose every
	// module was removed: none of them has a path to report.
	profileOnly := learning.Learner{Profile: f.frontEnd("go-backend-developer")}
	allRemoved := learning.Learner{Profile: f.frontEnd("go-backend-developer")}
	if err := f.pl.SetPath(&allRemoved, f.ids("JWT")); err != nil {
		t.Fatalf("SetPath: %v", err)
	}
	if err := f.pl.Remove(&allRemoved.Path, f.id("JWT")); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	for name, l := range map[string]learning.Learner{
		"nobody": {}, "a profile without a path": profileOnly, "every module removed": allRemoved,
	} {
		if _, err := f.pl.Report(l); !errors.Is(err, learning.ErrNoPath) {
			t.Errorf("%s: Report = %v, want ErrNoPath", name, err)
		}
	}

	// The service reads the learner and changes nothing.
	store := newMemStore()
	store.learners["demo"] = *f.goBackendLearner()
	svc := learning.NewService(f.pl, store)
	if report, err := svc.Report(context.Background(), "demo"); err != nil || len(report.Stages) == 0 {
		t.Errorf("Report of a learner with a path = %d stages, %v; want the report", len(report.Stages), err)
	}
	if _, err := svc.Report(context.Background(), "nobody"); !errors.Is(err, learning.ErrNoPath) {
		t.Errorf("Report of an unknown user = %v, want ErrNoPath", err)
	}
	if store.saves != 0 {
		t.Errorf("Report saved %d times, want 0", store.saves)
	}
}
