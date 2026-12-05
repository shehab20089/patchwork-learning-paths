package skillgraph_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// sample is a small graph: JavaScript > TypeScript > Angular, JavaScript >
// JSON, and Java alone. Angular comes before its parent on purpose.
const sample = `[
	{"id": 3, "name": "Angular", "parent_id": 2},
	{"id": 1, "name": "JavaScript", "parent_id": null},
	{"id": 2, "name": "TypeScript", "parent_id": 1},
	{"id": 4, "name": "Java", "parent_id": null},
	{"id": 5, "name": "JSON", "parent_id": 1}
]`

func parse(t *testing.T, doc string) *skillgraph.Graph {
	t.Helper()
	g, err := skillgraph.Parse(strings.NewReader(doc))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return g
}

func names(skills []skillgraph.Skill) []string {
	out := make([]string, 0, len(skills))
	for _, s := range skills {
		out = append(out, s.Name)
	}
	return out
}

func TestParseRejectsBadGraphs(t *testing.T) {
	tests := []struct {
		name    string
		doc     string
		wantErr string
	}{
		{"not JSON", `{`, "decode"},
		{"id zero", `[{"id": 0, "name": "A", "parent_id": null}]`, "must be positive"},
		{"empty name", `[{"id": 1, "name": " ", "parent_id": null}]`, "no name"},
		{"duplicate id", `[{"id": 1, "name": "A", "parent_id": null}, {"id": 1, "name": "B", "parent_id": null}]`, "duplicate"},
		{"same name twice", `[{"id": 1, "name": "Go", "parent_id": null}, {"id": 2, "name": " go", "parent_id": null}]`, "share the name"},
		{"missing parent", `[{"id": 1, "name": "A", "parent_id": 9}]`, "parent 9 not found"},
		{"own parent", `[{"id": 1, "name": "A", "parent_id": 1}]`, "own ancestor"},
		{"loop of two", `[{"id": 1, "name": "A", "parent_id": 2}, {"id": 2, "name": "B", "parent_id": 1}]`, "own ancestor"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := skillgraph.Parse(strings.NewReader(tt.doc))
			if err == nil {
				t.Fatal("Parse succeeded, want an error")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Parse error = %q, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

func TestSkill(t *testing.T) {
	g := parse(t, sample)

	got, ok := g.Skill(2)
	if !ok || got.Name != "TypeScript" || got.ParentID != 1 || got.IsRoot() {
		t.Errorf("Skill(2) = %+v, %v; want TypeScript with parent 1", got, ok)
	}
	if root, _ := g.Skill(1); !root.IsRoot() {
		t.Errorf("Skill(1).IsRoot() = false, want true")
	}
	if _, ok := g.Skill(99); ok {
		t.Errorf("Skill(99) found, want not found")
	}
	if g.Len() != 5 {
		t.Errorf("Len() = %d, want 5", g.Len())
	}
}

func TestByName(t *testing.T) {
	g := parse(t, sample)

	if got, ok := g.ByName("  typescript "); !ok || got.ID != 2 {
		t.Errorf(`ByName("  typescript ") = %+v, %v; want skill 2`, got, ok)
	}
	if _, ok := g.ByName("Rust"); ok {
		t.Errorf(`ByName("Rust") found, want not found`)
	}
}

func TestAllReturnsACopy(t *testing.T) {
	g := parse(t, sample)

	all := g.All()
	all[0].Name = "changed"
	if got := g.All()[0].Name; got != "Angular" {
		t.Errorf("All()[0].Name = %q after the caller changed its copy, want Angular", got)
	}
}

func TestAncestors(t *testing.T) {
	g := parse(t, sample)

	tests := []struct {
		name string
		id   skillgraph.ID
		want []string
	}{
		{"two levels up, nearest first", 3, []string{"TypeScript", "JavaScript"}},
		{"one level up", 5, []string{"JavaScript"}},
		{"root", 1, nil},
		{"unknown id", 99, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := names(g.Ancestors(tt.id)); !slices.Equal(got, tt.want) {
				t.Errorf("Ancestors(%d) = %v, want %v", tt.id, got, tt.want)
			}
		})
	}
}

func TestChildren(t *testing.T) {
	g := parse(t, sample)

	tests := []struct {
		name string
		id   skillgraph.ID
		want []string
	}{
		{"in file order", 1, []string{"TypeScript", "JSON"}},
		{"leaf", 3, nil},
		{"unknown id", 99, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := names(g.Children(tt.id)); !slices.Equal(got, tt.want) {
				t.Errorf("Children(%d) = %v, want %v", tt.id, got, tt.want)
			}
		})
	}
}

func TestSearch(t *testing.T) {
	g := parse(t, sample)

	tests := []struct {
		name  string
		query string
		want  []string
	}{
		{"exact match first, then prefix", "java", []string{"Java", "JavaScript"}},
		{"ignores case and spaces", "  SCRIPT ", []string{"JavaScript", "TypeScript"}},
		{"prefix matches sorted by name", "j", []string{"Java", "JavaScript", "JSON"}},
		{"prefix before contains", "a", []string{"Angular", "Java", "JavaScript"}},
		{"no match", "rust", nil},
		{"empty query lists everything by name", "", []string{"Angular", "Java", "JavaScript", "JSON", "TypeScript"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := names(g.Search(tt.query)); !slices.Equal(got, tt.want) {
				t.Errorf("Search(%q) = %v, want %v", tt.query, got, tt.want)
			}
		})
	}
}

// TestRealFile loads the skills.json that ships with the repo, so a change
// to that file that breaks the graph fails here first.
func TestRealFile(t *testing.T) {
	g, err := skillgraph.Load("../../skills.json")
	if err != nil {
		t.Fatalf("Load(skills.json): %v", err)
	}
	if g.Len() != 100 {
		t.Errorf("Len() = %d, want 100", g.Len())
	}
	if s, ok := g.Skill(52); !ok || s.Name != "Golang" {
		t.Errorf("Skill(52) = %+v, %v; want Golang", s, ok)
	}
	// Microsoft Power BI > Microsoft Power Platform > MS 365.
	want := []string{"Microsoft Power Platform", "MS 365"}
	if got := names(g.Ancestors(130)); !slices.Equal(got, want) {
		t.Errorf("Ancestors(130) = %v, want %v", got, want)
	}
}
