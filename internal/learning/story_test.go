package learning_test

import (
	"errors"
	"testing"

	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
)

// TestDemoStory walks through the product the way the demo does, from the
// first profile to a goal change and back. Every step uses only the rules:
// no network, no database, no model.
func TestDemoStory(t *testing.T) {
	f := newFixture(t)
	pl := f.pl
	l := &learning.Learner{}

	// 1. Skill profile: a front-end developer who wants to be a Go backend
	// developer.
	if _, err := pl.ChangeProfile(l, f.frontEnd("go-backend-developer")); err != nil {
		t.Fatalf("save the profile: %v", err)
	}

	// 2. Gap analysis: ten skills are missing. The learner removes
	// Microservices and adds JWT.
	gap := pl.Gap(l.Profile)
	if len(gap.Missing) != 10 || len(gap.Have) != 0 {
		t.Fatalf("gap = %d missing, %d have; want 10 and 0", len(gap.Missing), len(gap.Have))
	}
	var wanted []string
	for _, m := range gap.Missing {
		if m.Skill.Name != "Microservices" {
			wanted = append(wanted, m.Skill.Name)
		}
	}
	wanted = append(wanted, "JWT")

	// 3. Learning path.
	if err := pl.SetPath(l, f.ids(wanted...)); err != nil {
		t.Fatalf("create the path: %v", err)
	}
	if got, want := pl.View(l.Path).Progress, (learning.Progress{ModulesTotal: 10, ChecksTotal: 34}); got != want {
		t.Fatalf("progress of the new path = %+v, want %+v", got, want)
	}

	// 4. Progress: two modules at once, then Golang gets done.
	for _, name := range []string{"Golang", "SQL"} {
		if err := pl.Start(&l.Path, f.id(name)); err != nil {
			t.Fatalf("start %s: %v", name, err)
		}
	}
	if err := pl.SetCheck(&l.Path, f.id("SQL"), 1, true); err != nil {
		t.Fatalf("tick a check of SQL: %v", err)
	}
	if _, err := pl.Done(&l.Path, f.id("Golang")); !errors.Is(err, learning.ErrChecksOpen) {
		t.Fatalf("Done(Golang) with open checks = %v, want ErrChecksOpen", err)
	}
	f.tickAll(&l.Path, "Golang")
	out, err := pl.Done(&l.Path, f.id("Golang"))
	if err != nil {
		t.Fatalf("mark Golang done: %v", err)
	}
	wantNames(t, "opened up by Golang", moduleNames(out.Unlocked), "Redis", "REST API")
	if want := (learning.Progress{ModulesDone: 1, ModulesTotal: 10, ChecksDone: 5, ChecksTotal: 34}); out.Progress != want {
		t.Errorf("progress after Golang = %+v, want %+v", out.Progress, want)
	}
	if len(out.Next) != 3 || out.Next[0].Module.Skill.Name != "SQL" || out.Next[0].Because != learning.NextInProgress {
		t.Errorf("next = %+v, want SQL (in progress) first, then the two unlocked modules", out.Next)
	}

	// 5. The path changes: the learner looks at a new goal first...
	serverless := f.frontEnd("serverless-backend")
	preview, err := pl.PreviewProfile(*l, serverless)
	if err != nil {
		t.Fatalf("preview the new goal: %v", err)
	}
	wantNames(t, "preview: new", moduleNames(preview.Added), "MongoDB", "AWS", "AWS S3", "AWS Lambda")
	wantNames(t, "preview: out", moduleNames(preview.Removed), "Linux", "SQL", "PostgreSQL", "Redis", "Docker", "Kubernetes")
	wantNames(t, "preview: stays", moduleNames(preview.Kept), "Golang", "REST API", "JWT", "GitHub Actions")
	if got := pl.View(l.Path).Progress.ModulesTotal; got != 10 {
		t.Fatalf("the preview changed the path: %d modules, want 10", got)
	}
	if l.Profile.Goal.Template != "go-backend-developer" {
		t.Fatalf("the preview changed the profile")
	}

	// ...and then applies it. The done module stays, and so does JWT,
	// which the learner added by hand.
	applied, err := pl.ChangeProfile(l, serverless)
	if err != nil {
		t.Fatalf("apply the new goal: %v", err)
	}
	wantNames(t, "applied: new", moduleNames(applied.Added), moduleNames(preview.Added)...)
	wantNames(t, "path after the goal change", moduleNames(pl.View(l.Path).Modules),
		"Golang", "MongoDB", "REST API", "JWT", "AWS", "GitHub Actions", "AWS S3", "AWS Lambda")
	if got := f.module(l.Path, "Golang").Status; got != learning.StatusDone {
		t.Errorf("Golang has status %q after the goal change, want %q", got, learning.StatusDone)
	}
	wantNames(t, "AWS Lambda waits for", skillNames(f.module(l.Path, "AWS Lambda").WaitsFor), "REST API", "AWS")

	// 6. The learner accepts a suggestion of the coach.
	if err := pl.Add(&l.Path, f.id("Terraform"), learning.SourceCoach); err != nil {
		t.Fatalf("add Terraform: %v", err)
	}
	wantNames(t, "Terraform waits for", skillNames(f.module(l.Path, "Terraform").WaitsFor), "AWS")

	// 7. Back to the first goal: SQL returns with its tick, Terraform
	// stays, and Microservices stays out because the learner removed it.
	back, err := pl.ChangeProfile(l, f.frontEnd("go-backend-developer"))
	if err != nil {
		t.Fatalf("go back to the first goal: %v", err)
	}
	wantNames(t, "back: new", moduleNames(back.Added), "Linux", "SQL", "PostgreSQL", "Redis", "Docker", "Kubernetes")
	wantNames(t, "back: out", moduleNames(back.Removed), "MongoDB", "AWS", "AWS S3", "AWS Lambda")
	wantNames(t, "back: stays", moduleNames(back.Kept), "Golang", "REST API", "JWT", "Terraform", "GitHub Actions")
	if sql := f.module(l.Path, "SQL"); sql.Status != learning.StatusInProgress || sql.ChecksDone != 1 {
		t.Errorf("SQL came back as %q with %d ticks, want in progress with 1 tick", sql.Status, sql.ChecksDone)
	}
	if want := (learning.Progress{ModulesDone: 1, ModulesTotal: 11, ChecksDone: 5, ChecksTotal: 37}); pl.View(l.Path).Progress != want {
		t.Errorf("progress at the end = %+v, want %+v", pl.View(l.Path).Progress, want)
	}
}
