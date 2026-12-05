package learning_test

import (
	"slices"
	"testing"

	"github.com/shehab20089/patchwork-learning-paths/internal/catalog"
	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// fixture gives the tests a planner on the real skill graph and catalog,
// and lets them name skills instead of using ids.
type fixture struct {
	t  *testing.T
	g  *skillgraph.Graph
	pl *learning.Planner
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	g, err := skillgraph.Load("../../skills.json")
	if err != nil {
		t.Fatalf("load skill graph: %v", err)
	}
	c, err := catalog.Default(g)
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	return fixture{t: t, g: g, pl: learning.NewPlanner(g, c)}
}

func (f fixture) id(name string) skillgraph.ID {
	f.t.Helper()
	s, ok := f.g.ByName(name)
	if !ok {
		f.t.Fatalf("skill %q is not in the graph", name)
	}
	return s.ID
}

func (f fixture) ids(names ...string) []skillgraph.ID {
	f.t.Helper()
	out := make([]skillgraph.ID, 0, len(names))
	for _, name := range names {
		out = append(out, f.id(name))
	}
	return out
}

// frontEnd returns the profile of an invented front-end developer who wants
// the goal of the given catalog template.
func (f fixture) frontEnd(template string) learning.Profile {
	f.t.Helper()
	goal, err := f.pl.GoalFromTemplate(template)
	if err != nil {
		f.t.Fatalf("GoalFromTemplate(%q): %v", template, err)
	}
	return learning.Profile{
		Experience: "Six years of front-end work on web shops.",
		Skills: []learning.KnownSkill{
			{Skill: f.id("JavaScript"), Level: learning.LevelStrong, Years: 6},
			{Skill: f.id("TypeScript"), Level: learning.LevelStrong, Years: 4},
			{Skill: f.id("React.js"), Level: learning.LevelStrong, Years: 5},
			{Skill: f.id("HTML"), Level: learning.LevelStrong, Years: 6},
			{Skill: f.id("CSS"), Level: learning.LevelWorking, Years: 6},
			{Skill: f.id("Git"), Level: learning.LevelWorking, Years: 6},
		},
		Goal: goal,
	}
}

// goBackendLearner returns the front-end developer with the path from the
// demo: the gap for "Go backend developer", without Microservices and with
// JWT added by hand.
func (f fixture) goBackendLearner() *learning.Learner {
	f.t.Helper()
	l := &learning.Learner{Profile: f.frontEnd("go-backend-developer")}
	skills := f.ids("Golang", "Linux", "SQL", "PostgreSQL", "Redis", "REST API", "Docker", "GitHub Actions", "Kubernetes", "JWT")
	if err := f.pl.SetPath(l, skills); err != nil {
		f.t.Fatalf("SetPath: %v", err)
	}
	return l
}

// module returns the view of one module of a path.
func (f fixture) module(p learning.Path, name string) learning.ModuleView {
	f.t.Helper()
	for _, mv := range f.pl.View(p).Modules {
		if mv.Skill.Name == name {
			return mv
		}
	}
	f.t.Fatalf("the path has no module %q", name)
	return learning.ModuleView{}
}

// tickAll ticks every check of a module.
func (f fixture) tickAll(p *learning.Path, name string) {
	f.t.Helper()
	for n := 1; n <= f.module(*p, name).ChecksTotal; n++ {
		if err := f.pl.SetCheck(p, f.id(name), n, true); err != nil {
			f.t.Fatalf("SetCheck(%s, %d): %v", name, n, err)
		}
	}
}

func moduleNames(views []learning.ModuleView) []string {
	out := make([]string, 0, len(views))
	for _, mv := range views {
		out = append(out, mv.Skill.Name)
	}
	return out
}

func skillNames(skills []skillgraph.Skill) []string {
	out := make([]string, 0, len(skills))
	for _, s := range skills {
		out = append(out, s.Name)
	}
	return out
}

// wantNames fails the test if got and want differ.
func wantNames(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s:\n got  %v\n want %v", what, got, want)
	}
}
