// Package learning holds the rules of the product: what a profile is, which
// skills are missing for a goal, how the missing skills become a path of
// modules, how a module moves from not started to done, and what happens to
// the path when the profile changes.
//
// Nothing here talks to the network, a database or a model. The rules work
// on plain values, so they can be tested alone.
package learning

import (
	"errors"
	"fmt"
	"slices"

	"github.com/shehab20089/patchwork-learning-paths/internal/catalog"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// Errors that callers can test for with errors.Is. The rules wrap them with
// the details, for example "invalid input: skill 999 is not in the skill
// graph".
var (
	// ErrInvalid means the input breaks a rule, such as an unknown skill id.
	ErrInvalid = errors.New("invalid input")
	// ErrNotFound means the path has no such module or check.
	ErrNotFound = errors.New("not found")
	// ErrChecksOpen means a module cannot be marked done yet.
	ErrChecksOpen = errors.New("checks still open")
)

// invalidf returns an error that wraps ErrInvalid.
func invalidf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, args...))
}

// Planner applies the rules. It only reads the skill graph and the catalog,
// so one Planner is safe to share between goroutines.
type Planner struct {
	graph   *skillgraph.Graph
	catalog *catalog.Catalog
}

// NewPlanner returns a Planner that works with the given graph and catalog.
func NewPlanner(g *skillgraph.Graph, c *catalog.Catalog) *Planner {
	return &Planner{graph: g, catalog: c}
}

// Learner is everything that is saved for one person.
type Learner struct {
	Profile Profile
	Path    Path
	// HoursPerWeek is how many hours a week the learner plans to study. It
	// is 0 when they did not say.
	HoursPerWeek int
}

// Clone returns a copy that shares no memory with l. A store that keeps
// learners in memory needs it, because the rules change a Learner in place.
func (l Learner) Clone() Learner {
	l.Profile.Skills = slices.Clone(l.Profile.Skills)
	l.Profile.Goal.Skills = slices.Clone(l.Profile.Goal.Skills)
	l.Path = l.Path.clone()
	return l
}
