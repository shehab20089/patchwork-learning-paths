package learning_test

import (
	"slices"
	"testing"

	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

func ideaNames(ideas []learning.Idea) []string {
	out := make([]string, 0, len(ideas))
	for _, idea := range ideas {
		out = append(out, idea.Skill.Name)
	}
	return out
}

func TestIdeasNeedAPath(t *testing.T) {
	f := newFixture(t)
	l := learning.Learner{Profile: f.frontEnd("go-backend-developer")}
	if ideas := f.pl.Ideas(l, nil); len(ideas) != 0 {
		t.Errorf("ideas without a path = %v, want none", ideaNames(ideas))
	}
}

func TestIdeas(t *testing.T) {
	f := newFixture(t)
	l := f.goBackendLearner()
	ideas := f.pl.Ideas(*l, nil)

	if len(ideas) == 0 || len(ideas) > 12 {
		t.Fatalf("%d ideas, want between 1 and 12: %v", len(ideas), ideaNames(ideas))
	}
	names := ideaNames(ideas)

	// What must never be an idea.
	for _, name := range []string{
		"Golang",        // in the path
		"JavaScript",    // the learner has it
		"Microservices", // the learner left it out of the path
		"DevOps",        // a group label, not something to learn
	} {
		if slices.Contains(names, name) {
			t.Errorf("%s is an idea, want it left out: %v", name, names)
		}
	}

	byName := make(map[string]learning.Idea)
	for i, idea := range ideas {
		byName[idea.Skill.Name] = idea
		if idea.Why() == "" || idea.Near.Name == "" || idea.Stage == 0 {
			t.Errorf("idea %s is not filled in: %+v", idea.Skill.Name, idea)
		}
		// Ideas that build on a module come before ideas from a group.
		if i > 0 && ideas[i-1].Link == learning.LinkNextTo && idea.Link == learning.LinkBuildsOn {
			t.Errorf("%s (builds on) comes after %s (next to)", idea.Skill.Name, ideas[i-1].Skill.Name)
		}
	}

	mysql, ok := byName["MySQL"]
	if !ok {
		t.Fatalf("MySQL is not an idea, want it because SQL is in the path: %v", names)
	}
	if mysql.Link != learning.LinkBuildsOn || mysql.Near.Name != "SQL" {
		t.Errorf("MySQL = %s %s, want builds_on SQL", mysql.Link, mysql.Near.Name)
	}
	if got, want := mysql.Why(), "It builds on SQL, which is in your path."; got != want {
		t.Errorf("MySQL.Why() = %q, want %q", got, want)
	}
}

func TestIdeasFromAGroup(t *testing.T) {
	f := newFixture(t)
	l := &learning.Learner{Profile: f.frontEnd("go-backend-developer")}
	// Kubernetes is in the DevOps group. Nothing in this path is something
	// that Grafana builds on, so Grafana can only come from the group.
	if err := f.pl.SetPath(l, f.ids("Kubernetes")); err != nil {
		t.Fatalf("SetPath: %v", err)
	}

	var grafana learning.Idea
	for _, idea := range f.pl.Ideas(*l, nil) {
		if idea.Skill.Name == "Grafana" {
			grafana = idea
		}
	}
	if grafana.Link != learning.LinkNextTo || grafana.Near.Name != "Kubernetes" || grafana.Group.Name != "DevOps" {
		t.Fatalf("Grafana = %+v, want next to Kubernetes in DevOps", grafana)
	}
	if got, want := grafana.Why(), "It is part of DevOps, like Kubernetes in your path."; got != want {
		t.Errorf("Grafana.Why() = %q, want %q", got, want)
	}
}

func TestIdeasPreferModulesTheLearnerWorkedOn(t *testing.T) {
	f := newFixture(t)
	l := f.goBackendLearner()
	if err := f.pl.Start(&l.Path, f.id("SQL")); err != nil {
		t.Fatalf("Start(SQL): %v", err)
	}

	ideas := f.pl.Ideas(*l, nil)
	if len(ideas) == 0 || ideas[0].Near.Name != "SQL" {
		t.Errorf("first idea = %+v, want one that builds on SQL, the only module in progress", ideas[:min(1, len(ideas))])
	}
}

func TestIdeasLeaveOutWhatIsAdded(t *testing.T) {
	f := newFixture(t)
	l := f.goBackendLearner()
	if !slices.Contains(ideaNames(f.pl.Ideas(*l, nil)), "MySQL") {
		t.Fatal("MySQL is not an idea before it is added")
	}
	if err := f.pl.Add(l, f.id("MySQL"), learning.SourceCoach); err != nil {
		t.Fatalf("Add(MySQL): %v", err)
	}
	if slices.Contains(ideaNames(f.pl.Ideas(*l, nil)), "MySQL") {
		t.Error("MySQL is still an idea after it was added to the path")
	}
}

// TestIdeasLeaveOutWhatWasDeclined checks that saying no to every idea that
// is shown brings the ideas behind them, and not an empty list.
func TestIdeasLeaveOutWhatWasDeclined(t *testing.T) {
	f := newFixture(t)
	l := f.goBackendLearner()

	first := f.pl.Ideas(*l, nil)
	if len(first) != 12 {
		t.Fatalf("%d ideas, want the limit of 12 for this test", len(first))
	}
	declined := make([]skillgraph.ID, 0, len(first))
	for _, idea := range first {
		declined = append(declined, idea.Skill.ID)
	}

	next := f.pl.Ideas(*l, declined)
	if len(next) == 0 {
		t.Fatal("no ideas after saying no to the first 12, want the ones behind them")
	}
	for _, idea := range next {
		if slices.Contains(declined, idea.Skill.ID) {
			t.Errorf("%s was declined and is an idea again", idea.Skill.Name)
		}
	}
}
