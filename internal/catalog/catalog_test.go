package catalog_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/shehab20089/patchwork-learning-paths/internal/catalog"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// realCatalog loads the skill graph and the catalog that ship with the repo.
func realCatalog(t *testing.T) (*skillgraph.Graph, *catalog.Catalog) {
	t.Helper()
	g, err := skillgraph.Load("../../skills.json")
	if err != nil {
		t.Fatalf("load skill graph: %v", err)
	}
	c, err := catalog.Default(g)
	if err != nil {
		t.Fatalf("Default: %v", err)
	}
	return g, c
}

func id(t *testing.T, g *skillgraph.Graph, name string) skillgraph.ID {
	t.Helper()
	s, ok := g.ByName(name)
	if !ok {
		t.Fatalf("skill %q is not in the graph", name)
	}
	return s.ID
}

func names(g *skillgraph.Graph, ids []skillgraph.ID) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		s, _ := g.Skill(id)
		out = append(out, s.Name)
	}
	return out
}

// TestDefault is the safety net for the hand-written file: loading it runs
// every check in Parse against the real skill graph.
func TestDefault(t *testing.T) {
	g, c := realCatalog(t)

	if got := len(c.Stages()); got != 3 {
		t.Errorf("len(Stages()) = %d, want 3", got)
	}

	perKind := make(map[catalog.GoalKind]int)
	for _, goal := range c.Goals() {
		perKind[goal.Kind]++
	}
	for _, kind := range []catalog.GoalKind{catalog.KindRole, catalog.KindProject, catalog.KindStack} {
		if perKind[kind] == 0 {
			t.Errorf("no goal template of kind %q", kind)
		}
	}

	goal, ok := c.Goal("go-backend-developer")
	if !ok || len(goal.Skills) != 10 || goal.Kind != catalog.KindRole {
		t.Errorf(`Goal("go-backend-developer") = %+v, %v; want a role with 10 skills`, goal, ok)
	}
	if _, ok := c.Goal("no-such-goal"); ok {
		t.Errorf(`Goal("no-such-goal") found, want not found`)
	}

	m, ok := c.Module(id(t, g, "Golang"))
	if !ok || m.General || m.Stage != 1 || len(m.Checks) != 4 || m.Hours != 40 {
		t.Errorf("Module(Golang) = %+v, %v; want a hand-written stage 1 module with 4 checks and 40 hours", m, ok)
	}
	if _, ok := c.Module(99999); ok {
		t.Errorf("Module(99999) found, want not found")
	}
	if !c.IsUmbrella(id(t, g, "DevOps")) || c.IsUmbrella(id(t, g, "Docker")) {
		t.Errorf("IsUmbrella: want true for DevOps and false for Docker")
	}
}

func TestModuleAfterLinks(t *testing.T) {
	g, c := realCatalog(t)

	tests := []struct {
		name  string
		skill string
		want  []string
	}{
		{"the parent is added", "PostgreSQL", []string{"SQL"}},
		{"an umbrella parent is not added", "Kubernetes", []string{"Docker"}},
		{"links from the entry come first, then the parent", "AWS Lambda", []string{"REST API", "AWS"}},
		{"a general module comes after its parent", "Vue.js", []string{"JavaScript"}},
		{"a root skill with no entry comes after nothing", "Selenium", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := c.Module(id(t, g, tt.skill))
			if got := names(g, m.After); !slices.Equal(got, tt.want) {
				t.Errorf("Module(%s).After = %v, want %v", tt.skill, got, tt.want)
			}
		})
	}
}

// TestModuleAlternatives checks the links of which one is enough.
func TestModuleAlternatives(t *testing.T) {
	g, c := realCatalog(t)

	rest, _ := c.Module(id(t, g, "REST API"))
	languages := []string{"Golang", "Java", "Python", "Node.js", "Dart"}
	if got := names(g, rest.AfterOneOf); !slices.Equal(got, languages) {
		t.Errorf("Module(REST API).AfterOneOf = %v, want %v", got, languages)
	}
	if len(rest.After) != 0 {
		t.Errorf("Module(REST API).After = %v, want none: a language is in one list only", names(g, rest.After))
	}
	if got := names(g, rest.Before()); !slices.Equal(got, languages) {
		t.Errorf("Module(REST API).Before() = %v, want %v", got, languages)
	}

	lambda, _ := c.Module(id(t, g, "AWS Lambda"))
	if len(lambda.AfterOneOf) != 0 {
		t.Errorf("Module(AWS Lambda).AfterOneOf = %v, want none", names(g, lambda.AfterOneOf))
	}
	if got, want := names(g, lambda.Before()), []string{"REST API", "AWS"}; !slices.Equal(got, want) {
		t.Errorf("Module(AWS Lambda).Before() = %v, want %v", got, want)
	}
}

func TestGeneralModule(t *testing.T) {
	g, c := realCatalog(t)

	m, ok := c.Module(id(t, g, "Vue.js"))
	if !ok || !m.General {
		t.Fatalf("Module(Vue.js) = %+v, %v; want a general module", m, ok)
	}
	if m.Stage != 2 {
		t.Errorf("Stage = %d, want 2", m.Stage)
	}
	if m.Hours != 10 {
		t.Errorf("Hours = %d, want the general estimate of 10", m.Hours)
	}
	if len(m.Learn) == 0 || len(m.Checks) == 0 {
		t.Fatalf("general module has %d learn points and %d checks, want some of each", len(m.Learn), len(m.Checks))
	}
	for _, check := range m.Checks {
		if !strings.Contains(check, "Vue.js") {
			t.Errorf("check %q does not name the skill", check)
		}
	}
}

// A tiny graph for the tests of bad catalogs.
const testGraph = `[
	{"id": 1, "name": "Go", "parent_id": null},
	{"id": 2, "name": "SQL", "parent_id": null},
	{"id": 3, "name": "PostgreSQL", "parent_id": 2}
]`

// doc builds a catalog with two stages around the given goals and modules.
func doc(goals, modules string) string {
	return fmt.Sprintf(`{
		"stages": [{"number": 1, "name": "One"}, {"number": 2, "name": "Two"}],
		"umbrellas": [],
		"goals": [%s],
		"modules": [%s]
	}`, goals, modules)
}

func module(skill string, stage int, after string) string {
	return fmt.Sprintf(`{"skill": %q, "stage": %d, "hours": 5, "after": [%s], "learn": ["a"], "checks": ["b"]}`, skill, stage, after)
}

// oneOf is a module with alternatives: one of them is enough to learn first.
func oneOf(skill string, stage int, alternatives string) string {
	return fmt.Sprintf(`{"skill": %q, "stage": %d, "hours": 5, "afterOneOf": [%s], "learn": ["a"], "checks": ["b"]}`, skill, stage, alternatives)
}

func TestParseRejectsBadCatalogs(t *testing.T) {
	g, err := skillgraph.Parse(strings.NewReader(testGraph))
	if err != nil {
		t.Fatalf("parse test graph: %v", err)
	}

	tests := []struct {
		name    string
		doc     string
		wantErr string
	}{
		{"not JSON", `{`, "decode"},
		{"misspelt field", `{"stagez": []}`, "decode"},
		{"no stages", `{"stages": []}`, "no stages"},
		{"stages not counting from 1", `{"stages": [{"number": 2, "name": "Two"}]}`, "count up from 1"},
		{"goal with an unknown skill", doc(`{"id": "g", "kind": "role", "title": "G", "skills": ["Rust"]}`, ""), `"Rust" is not in the skill graph`},
		{"goal with an unknown kind", doc(`{"id": "g", "kind": "hobby", "title": "G", "skills": ["Go"]}`, ""), "unknown kind"},
		{"goal without skills", doc(`{"id": "g", "kind": "role", "title": "G", "skills": []}`, ""), "lists no skills"},
		{"goal without a title", doc(`{"id": "g", "kind": "role", "title": " ", "skills": ["Go"]}`, ""), "needs an id and a title"},
		{"goal id used twice", doc(`{"id": "g", "kind": "role", "title": "G", "skills": ["Go"]}, {"id": "g", "kind": "stack", "title": "H", "skills": ["SQL"]}`, ""), "used twice"},
		{"goal lists a skill twice", doc(`{"id": "g", "kind": "role", "title": "G", "skills": ["Go", "go"]}`, ""), "listed twice"},
		{"module for an unknown skill", doc("", module("Rust", 1, "")), "not in the skill graph"},
		{"module listed twice", doc("", module("Go", 1, "")+","+module("Go", 1, "")), "listed twice"},
		{"module with an unknown stage", doc("", module("Go", 9, "")), "unknown stage 9"},
		{"module without checks", doc("", `{"skill": "Go", "stage": 1, "learn": ["a"], "checks": []}`), "at least one"},
		{"module without hours", doc("", `{"skill": "Go", "stage": 1, "learn": ["a"], "checks": ["b"]}`), "at least 1 hour"},
		{"module after itself", doc("", module("Go", 1, `"Go"`)), "comes after itself"},
		{"after links in a loop", doc("", module("Go", 1, `"SQL"`)+","+module("SQL", 1, `"Go"`)), "form a loop"},
		{"after a module from a later stage", doc("", module("Go", 1, `"SQL"`)+","+module("SQL", 2, "")), "later stage"},
		{"one alternative only", doc("", oneOf("PostgreSQL", 2, `"Go"`)), "afterOneOf has one skill"},
		{"an unknown alternative", doc("", oneOf("PostgreSQL", 2, `"Go", "Rust"`)), `"Rust" is not in the skill graph`},
		{"a module among its own alternatives", doc("", oneOf("Go", 1, `"Go", "SQL"`)), "comes after itself"},
		{"a skill in after and among the alternatives", doc("", oneOf("PostgreSQL", 2, `"Go", "SQL"`)), "in after and in afterOneOf"},
		{"alternatives in a loop", doc("", oneOf("Go", 1, `"SQL", "PostgreSQL"`)+","+module("SQL", 1, `"Go"`)), "form a loop"},
		{"an alternative from a later stage", doc("", oneOf("Go", 1, `"SQL", "PostgreSQL"`)+","+module("SQL", 1, "")+","+module("PostgreSQL", 2, "")), "later stage"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := catalog.Parse(strings.NewReader(tt.doc), g)
			if err == nil {
				t.Fatal("Parse succeeded, want an error")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Parse error = %q, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestParseAcceptsASmallCatalog(t *testing.T) {
	g, err := skillgraph.Parse(strings.NewReader(testGraph))
	if err != nil {
		t.Fatalf("parse test graph: %v", err)
	}

	c, err := catalog.Parse(strings.NewReader(doc(
		`{"id": "g", "kind": "stack", "title": "G", "skills": ["Go", "PostgreSQL"]}`,
		module("PostgreSQL", 2, `"Go"`),
	)), g)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	m, _ := c.Module(3)
	if want := []skillgraph.ID{1, 2}; !slices.Equal(m.After, want) {
		t.Errorf("Module(PostgreSQL).After = %v, want %v (Go from the entry, then the parent SQL)", m.After, want)
	}
	if m.Hours != 5 {
		t.Errorf("Module(PostgreSQL).Hours = %d, want 5", m.Hours)
	}
}
