// Package catalog holds the hand-written learning content that the skill
// graph lacks: goal templates, stages, which module is better learned after
// which, what to learn, how long that takes, and the checks that tell a
// module is done.
//
// The content lives in catalog.json, which is built into the binary and uses
// skill names, not ids, so people can read it. Skills without an entry of
// their own get a general module made from their name.
package catalog

import (
	"bytes"
	_ "embed" // for the go:embed line below
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

//go:embed catalog.json
var defaultJSON []byte

// defaultStage is the stage of a skill that has no entry and no parent to
// take a stage from.
const defaultStage = 2

// generalHours is the estimate for a skill that has no entry: time for a
// first tutorial and a small project.
const generalHours = 10

// GoalKind says what sort of goal a template describes.
type GoalKind string

// The kinds of goal.
const (
	KindRole    GoalKind = "role"
	KindProject GoalKind = "project"
	KindStack   GoalKind = "stack"
)

// Valid reports whether k is one of the known kinds.
func (k GoalKind) Valid() bool {
	return k == KindRole || k == KindProject || k == KindStack
}

// Stage is one band of a path, such as "Foundations".
type Stage struct {
	Number int
	Name   string
}

// GoalTemplate is a ready-made goal with the skills it needs.
type GoalTemplate struct {
	ID      string
	Kind    GoalKind
	Title   string
	Summary string
	Skills  []skillgraph.ID
}

// Module is the learning content for one skill.
type Module struct {
	Skill skillgraph.ID
	Stage int
	// After lists the skills this one is better learned after. It always
	// includes the parent skill, unless the parent is an umbrella. It is
	// advice: a learner may start any module.
	After []skillgraph.ID
	// AfterOneOf lists skills of which one is enough to learn first: REST API
	// comes after Go or Python, not after both. No skill is in both lists.
	AfterOneOf []skillgraph.ID
	Learn      []string
	Checks     []string
	// Hours is a rough estimate of the focused hours the module takes, for a
	// developer who already writes software in another stack.
	Hours int
	// General is true when the module was made from the skill's name
	// because the catalog has no entry for it.
	General bool
}

// Before returns every skill the module can come after: the ones in After
// and the alternatives in AfterOneOf.
func (m Module) Before() []skillgraph.ID {
	return slices.Concat(m.After, m.AfterOneOf)
}

// Catalog is the loaded content. It never changes after loading, so it is
// safe to share between goroutines.
type Catalog struct {
	graph     *skillgraph.Graph
	stages    []Stage
	goals     []GoalTemplate
	modules   map[skillgraph.ID]Module
	umbrellas map[skillgraph.ID]bool
}

// Default loads the catalog that is built into the binary.
func Default(g *skillgraph.Graph) (*Catalog, error) {
	return Parse(bytes.NewReader(defaultJSON), g)
}

// The shapes of catalog.json.
type (
	file struct {
		Stages    []fileStage  `json:"stages"`
		Umbrellas []string     `json:"umbrellas"`
		Goals     []fileGoal   `json:"goals"`
		Modules   []fileModule `json:"modules"`
	}
	fileStage struct {
		Number int    `json:"number"`
		Name   string `json:"name"`
	}
	fileGoal struct {
		ID      string   `json:"id"`
		Kind    GoalKind `json:"kind"`
		Title   string   `json:"title"`
		Summary string   `json:"summary"`
		Skills  []string `json:"skills"`
	}
	fileModule struct {
		Skill string   `json:"skill"`
		Stage int      `json:"stage"`
		Hours int      `json:"hours"`
		After []string `json:"after"`
		// AfterOneOf lists alternatives: one of them is enough.
		AfterOneOf []string `json:"afterOneOf"`
		Learn      []string `json:"learn"`
		Checks     []string `json:"checks"`
	}
)

// Parse reads a catalog and checks it against the skill graph: every skill
// name must exist, and the "after" links must not form a loop or point to a
// later stage.
func Parse(r io.Reader, g *skillgraph.Graph) (*Catalog, error) {
	var f file
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields() // a typo in a hand-written file should fail loudly
	if err := dec.Decode(&f); err != nil {
		return nil, fmt.Errorf("catalog: decode: %w", err)
	}

	c := &Catalog{
		graph:     g,
		modules:   make(map[skillgraph.ID]Module, len(f.Modules)),
		umbrellas: make(map[skillgraph.ID]bool, len(f.Umbrellas)),
	}
	if err := c.fill(f); err != nil {
		return nil, fmt.Errorf("catalog: %w", err)
	}
	return c, nil
}

// fill copies the file into the catalog, checking each part on the way.
func (c *Catalog) fill(f file) error {
	if err := c.addStages(f.Stages); err != nil {
		return err
	}
	if err := c.addUmbrellas(f.Umbrellas); err != nil {
		return err
	}
	if err := c.addGoals(f.Goals); err != nil {
		return err
	}
	if err := c.addModules(f.Modules); err != nil {
		return err
	}
	return c.checkOrder()
}

func (c *Catalog) addStages(stages []fileStage) error {
	if len(stages) == 0 {
		return errors.New("no stages")
	}
	for i, s := range stages {
		if s.Number != i+1 {
			return fmt.Errorf("stage %q has number %d, want %d: stages count up from 1", s.Name, s.Number, i+1)
		}
		if strings.TrimSpace(s.Name) == "" {
			return fmt.Errorf("stage %d has no name", s.Number)
		}
		c.stages = append(c.stages, Stage(s))
	}
	return nil
}

func (c *Catalog) addUmbrellas(names []string) error {
	ids, err := c.resolve(names)
	if err != nil {
		return fmt.Errorf("umbrellas: %w", err)
	}
	for _, id := range ids {
		c.umbrellas[id] = true
	}
	return nil
}

func (c *Catalog) addGoals(goals []fileGoal) error {
	for _, g := range goals {
		if g.ID == "" || strings.TrimSpace(g.Title) == "" {
			return fmt.Errorf("goal %q (%q) needs an id and a title", g.ID, g.Title)
		}
		if _, ok := c.Goal(g.ID); ok {
			return fmt.Errorf("goal id %q is used twice", g.ID)
		}
		if !g.Kind.Valid() {
			return fmt.Errorf("goal %q has unknown kind %q", g.ID, g.Kind)
		}
		skills, err := c.resolve(g.Skills)
		if err != nil {
			return fmt.Errorf("goal %q: %w", g.ID, err)
		}
		if len(skills) == 0 {
			return fmt.Errorf("goal %q lists no skills", g.ID)
		}
		c.goals = append(c.goals, GoalTemplate{
			ID: g.ID, Kind: g.Kind, Title: g.Title, Summary: g.Summary, Skills: skills,
		})
	}
	return nil
}

func (c *Catalog) addModules(modules []fileModule) error {
	for _, m := range modules {
		skill, ok := c.graph.ByName(m.Skill)
		if !ok {
			return fmt.Errorf("module %q is not in the skill graph", m.Skill)
		}
		if _, ok := c.modules[skill.ID]; ok {
			return fmt.Errorf("module %q is listed twice", m.Skill)
		}
		if m.Stage < 1 || m.Stage > len(c.stages) {
			return fmt.Errorf("module %q has unknown stage %d", m.Skill, m.Stage)
		}
		if len(m.Learn) == 0 || len(m.Checks) == 0 {
			return fmt.Errorf("module %q needs at least one learn point and one check", m.Skill)
		}
		if m.Hours < 1 {
			return fmt.Errorf("module %q needs an estimate of at least 1 hour", m.Skill)
		}
		after, err := c.resolve(m.After)
		if err != nil {
			return fmt.Errorf("module %q: after: %w", m.Skill, err)
		}
		if slices.Contains(after, skill.ID) {
			return fmt.Errorf("module %q comes after itself", m.Skill)
		}
		if parent, ok := c.linkedParent(skill); ok && !slices.Contains(after, parent) {
			after = append(after, parent)
		}
		oneOf, err := c.resolve(m.AfterOneOf)
		if err != nil {
			return fmt.Errorf("module %q: afterOneOf: %w", m.Skill, err)
		}
		if len(oneOf) == 1 {
			return fmt.Errorf("module %q: afterOneOf has one skill: put it in after, or list an alternative", m.Skill)
		}
		for _, id := range oneOf {
			if id == skill.ID {
				return fmt.Errorf("module %q comes after itself", m.Skill)
			}
			if slices.Contains(after, id) {
				return fmt.Errorf("module %q lists %q in after and in afterOneOf", m.Skill, c.name(id))
			}
		}
		c.modules[skill.ID] = Module{
			Skill: skill.ID, Stage: m.Stage, After: after, AfterOneOf: oneOf,
			Learn: m.Learn, Checks: m.Checks, Hours: m.Hours,
		}
	}
	return nil
}

// checkOrder walks the "after" links of every skill in the graph, the
// alternatives included. It fails if they form a loop, or if a module comes
// after one from a later stage.
func (c *Catalog) checkOrder() error {
	const (
		unseen = iota
		open   // being walked right now: meeting it again means a loop
		closed
	)
	state := make(map[skillgraph.ID]int, c.graph.Len())

	var walk func(id skillgraph.ID) error
	walk = func(id skillgraph.ID) error {
		switch state[id] {
		case closed:
			return nil
		case open:
			return fmt.Errorf("the \"after\" links around %q form a loop", c.name(id))
		}
		state[id] = open
		m, _ := c.Module(id)
		for _, before := range m.Before() {
			if earlier, _ := c.Module(before); earlier.Stage > m.Stage {
				return fmt.Errorf("%q (stage %d) comes after %q, which is in the later stage %d",
					c.name(id), m.Stage, c.name(before), earlier.Stage)
			}
			if err := walk(before); err != nil {
				return err
			}
		}
		state[id] = closed
		return nil
	}

	for _, s := range c.graph.All() {
		if err := walk(s.ID); err != nil {
			return err
		}
	}
	return nil
}

// resolve turns skill names into ids. A name may appear only once.
func (c *Catalog) resolve(names []string) ([]skillgraph.ID, error) {
	ids := make([]skillgraph.ID, 0, len(names))
	for _, name := range names {
		s, ok := c.graph.ByName(name)
		if !ok {
			return nil, fmt.Errorf("skill %q is not in the skill graph", name)
		}
		if slices.Contains(ids, s.ID) {
			return nil, fmt.Errorf("skill %q is listed twice", name)
		}
		ids = append(ids, s.ID)
	}
	return ids, nil
}

// linkedParent returns the parent that a skill should be learned after. An
// umbrella parent, such as DevOps, is a label and not a thing to learn
// first, so it does not count.
func (c *Catalog) linkedParent(s skillgraph.Skill) (skillgraph.ID, bool) {
	if s.IsRoot() || c.umbrellas[s.ParentID] {
		return 0, false
	}
	return s.ParentID, true
}

func (c *Catalog) name(id skillgraph.ID) string {
	s, _ := c.graph.Skill(id)
	return s.Name
}

// Stages returns the stages in order.
func (c *Catalog) Stages() []Stage { return slices.Clone(c.stages) }

// Goals returns the goal templates in file order.
func (c *Catalog) Goals() []GoalTemplate { return slices.Clone(c.goals) }

// Goal returns the goal template with the given id. The second result is
// false if there is none.
func (c *Catalog) Goal(id string) (GoalTemplate, bool) {
	i := slices.IndexFunc(c.goals, func(g GoalTemplate) bool { return g.ID == id })
	if i < 0 {
		return GoalTemplate{}, false
	}
	return c.goals[i], true
}

// IsUmbrella reports whether a skill is a label for a group of skills, such
// as DevOps, and not a thing to learn as one module.
func (c *Catalog) IsUmbrella(id skillgraph.ID) bool { return c.umbrellas[id] }

// Module returns the learning content for a skill. A skill without an entry
// in the catalog gets a general module made from its name. The second result
// is false if the skill is not in the graph.
//
// Callers must not change the slices of the returned Module.
func (c *Catalog) Module(id skillgraph.ID) (Module, bool) {
	if m, ok := c.modules[id]; ok {
		return m, true
	}
	s, ok := c.graph.Skill(id)
	if !ok {
		return Module{}, false
	}
	return c.general(s), true
}

// general builds the module for a skill that has no entry of its own. It
// sits in the default stage, or in its parent's stage if that is later.
func (c *Catalog) general(s skillgraph.Skill) Module {
	m := Module{
		Skill:   s.ID,
		Stage:   defaultStage,
		General: true,
		Hours:   generalHours,
		Learn: []string{
			fmt.Sprintf("What %s is for, and when to use it", s.Name),
			fmt.Sprintf("The main ideas and words of %s", s.Name),
			fmt.Sprintf("Using %s in a small project of your own", s.Name),
		},
		Checks: []string{
			fmt.Sprintf("I can explain what %s is for and when I would not use it", s.Name),
			fmt.Sprintf("I followed a first tutorial for %s to the end", s.Name),
			fmt.Sprintf("I built something small of my own with %s", s.Name),
		},
	}
	if parent, ok := c.linkedParent(s); ok {
		m.After = []skillgraph.ID{parent}
		// The graph has no loops, so walking up through parents ends.
		parentModule, _ := c.Module(parent)
		m.Stage = max(defaultStage, parentModule.Stage)
	}
	return m
}
