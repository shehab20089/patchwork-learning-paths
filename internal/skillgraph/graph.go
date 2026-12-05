// Package skillgraph loads the skill graph from skills.json and answers
// questions about it: look-ups, parents, children and search.
//
// The graph is read once at start-up and never changes after that, so a
// *Graph is safe to share between goroutines.
package skillgraph

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// ID identifies a skill in the graph. Valid ids are positive.
type ID int

// Skill is one node of the graph.
type Skill struct {
	ID   ID     `json:"id"`
	Name string `json:"name"`
	// ParentID is the id of the parent skill, or 0 for a root skill.
	// A JSON null decodes to 0.
	ParentID ID `json:"parent_id"`
}

// IsRoot reports whether the skill has no parent.
func (s Skill) IsRoot() bool { return s.ParentID == 0 }

// Graph is the full set of skills, indexed for fast look-ups.
type Graph struct {
	skills   []Skill // in file order
	byID     map[ID]Skill
	byName   map[string]ID // key is the lower-case name
	children map[ID][]ID   // in file order
}

// Load reads the skill graph from a file. See Parse for the checks it runs.
func Load(path string) (*Graph, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("skillgraph: %w", err)
	}
	defer f.Close()
	return Parse(f)
}

// Parse reads a JSON array of skills and checks that it is a valid set of
// trees: ids are positive and unique, names are not empty and unique, every
// parent exists and no skill is its own ancestor.
func Parse(r io.Reader) (*Graph, error) {
	var skills []Skill
	if err := json.NewDecoder(r).Decode(&skills); err != nil {
		return nil, fmt.Errorf("skillgraph: decode: %w", err)
	}

	g := &Graph{
		skills:   skills,
		byID:     make(map[ID]Skill, len(skills)),
		byName:   make(map[string]ID, len(skills)),
		children: make(map[ID][]ID),
	}
	for _, s := range skills {
		if s.ID <= 0 {
			return nil, fmt.Errorf("skillgraph: skill %q: id %d must be positive", s.Name, s.ID)
		}
		key := nameKey(s.Name)
		if key == "" {
			return nil, fmt.Errorf("skillgraph: skill %d has no name", s.ID)
		}
		if _, ok := g.byID[s.ID]; ok {
			return nil, fmt.Errorf("skillgraph: duplicate skill id %d", s.ID)
		}
		if other, ok := g.byName[key]; ok {
			return nil, fmt.Errorf("skillgraph: skills %d and %d share the name %q", other, s.ID, s.Name)
		}
		g.byID[s.ID] = s
		g.byName[key] = s.ID
	}

	// Second pass, because a parent may come later in the file than its child.
	for _, s := range skills {
		if s.IsRoot() {
			continue
		}
		if _, ok := g.byID[s.ParentID]; !ok {
			return nil, fmt.Errorf("skillgraph: skill %d (%s): parent %d not found", s.ID, s.Name, s.ParentID)
		}
		g.children[s.ParentID] = append(g.children[s.ParentID], s.ID)
	}
	for _, s := range skills {
		if g.inCycle(s) {
			return nil, fmt.Errorf("skillgraph: skill %d (%s) is its own ancestor", s.ID, s.Name)
		}
	}
	return g, nil
}

// inCycle reports whether walking up from s never reaches a root. A walk in
// a valid graph takes fewer steps than there are skills.
func (g *Graph) inCycle(s Skill) bool {
	for steps := 0; !s.IsRoot(); steps++ {
		if steps >= len(g.skills) {
			return true
		}
		s = g.byID[s.ParentID]
	}
	return false
}

// Len reports how many skills the graph holds.
func (g *Graph) Len() int { return len(g.skills) }

// All returns every skill in file order. The caller may change the returned
// slice.
func (g *Graph) All() []Skill { return slices.Clone(g.skills) }

// Skill returns the skill with the given id. The second result is false if
// there is none.
func (g *Graph) Skill(id ID) (Skill, bool) {
	s, ok := g.byID[id]
	return s, ok
}

// ByName returns the skill with the given name, ignoring case and outer
// spaces. The second result is false if there is none.
func (g *Graph) ByName(name string) (Skill, bool) {
	id, ok := g.byName[nameKey(name)]
	if !ok {
		return Skill{}, false
	}
	return g.byID[id], true
}

// nameKey is the form of a name used to compare names.
func nameKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// Parent returns the parent of the given skill. The second result is false
// for a root skill and for an unknown id.
func (g *Graph) Parent(id ID) (Skill, bool) {
	s, ok := g.byID[id]
	if !ok || s.IsRoot() {
		return Skill{}, false
	}
	return g.byID[s.ParentID], true
}

// Ancestors returns the parents of the given skill, nearest first. It
// returns nil for a root skill and for an unknown id.
func (g *Graph) Ancestors(id ID) []Skill {
	var chain []Skill
	for parent, ok := g.Parent(id); ok; parent, ok = g.Parent(parent.ID) {
		chain = append(chain, parent)
	}
	return chain
}

// Children returns the direct children of the given skill in file order.
func (g *Graph) Children(id ID) []Skill {
	ids := g.children[id]
	if len(ids) == 0 {
		return nil
	}
	kids := make([]Skill, 0, len(ids))
	for _, kid := range ids {
		kids = append(kids, g.byID[kid])
	}
	return kids
}

// Search returns the skills whose name contains query, ignoring case. An
// exact match comes first, then names that start with query, then the rest;
// each group is sorted by name. An empty query returns every skill.
func (g *Graph) Search(query string) []Skill {
	query = strings.ToLower(strings.TrimSpace(query))

	type hit struct {
		skill Skill
		name  string // lower case, for sorting
		rank  int    // 0 exact, 1 prefix, 2 contains
	}
	var hits []hit
	for _, s := range g.skills {
		name := strings.ToLower(s.Name)
		switch {
		case name == query:
			hits = append(hits, hit{s, name, 0})
		case strings.HasPrefix(name, query):
			hits = append(hits, hit{s, name, 1})
		case strings.Contains(name, query):
			hits = append(hits, hit{s, name, 2})
		}
	}
	slices.SortFunc(hits, func(a, b hit) int {
		return cmp.Or(cmp.Compare(a.rank, b.rank), cmp.Compare(a.name, b.name))
	})

	found := make([]Skill, 0, len(hits))
	for _, h := range hits {
		found = append(found, h.skill)
	}
	return found
}
