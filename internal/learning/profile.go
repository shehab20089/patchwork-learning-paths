package learning

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/shehab20089/patchwork-learning-paths/internal/catalog"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// Limits for what a profile may hold.
const (
	MaxYears         = 60
	maxTitleLen      = 120
	MaxExperienceLen = 2000
)

// Level says how well someone knows a skill.
type Level string

// The levels, weakest first.
const (
	LevelBasic   Level = "basic"
	LevelWorking Level = "working"
	LevelStrong  Level = "strong"
)

// Valid reports whether l is one of the known levels.
func (l Level) Valid() bool {
	return l == LevelBasic || l == LevelWorking || l == LevelStrong
}

// KnownSkill is one skill in a profile.
type KnownSkill struct {
	Skill skillgraph.ID
	Level Level
	Years int // whole years of experience with the skill
}

// Goal is what the learner wants to reach: a role, a project or a stack,
// and the skills it needs.
type Goal struct {
	Kind  catalog.GoalKind
	Title string
	// Template is the id of the catalog template the goal came from. It is
	// empty for a goal in the learner's own words.
	Template string
	Skills   []skillgraph.ID
}

// IsZero reports whether no goal is set.
func (g Goal) IsZero() bool {
	return g.Kind == "" && g.Title == "" && g.Template == "" && len(g.Skills) == 0
}

// Profile is what a learner tells us about themselves.
type Profile struct {
	Experience string // a few words on their background, in their own words
	Skills     []KnownSkill
	Goal       Goal
}

// GoalFromTemplate returns the goal described by a catalog template.
func (pl *Planner) GoalFromTemplate(id string) (Goal, error) {
	tpl, ok := pl.catalog.Goal(id)
	if !ok {
		return Goal{}, invalidf("goal template %q does not exist", id)
	}
	return Goal{Kind: tpl.Kind, Title: tpl.Title, Template: tpl.ID, Skills: slices.Clone(tpl.Skills)}, nil
}

// CheckProfile reports whether a profile follows the rules. The error wraps
// ErrInvalid and names the first problem. A profile without a goal is fine:
// the learner may not have picked one yet.
func (pl *Planner) CheckProfile(p Profile) error {
	if utf8.RuneCountInString(p.Experience) > MaxExperienceLen {
		return invalidf("experience is longer than %d characters", MaxExperienceLen)
	}
	seen := make(map[skillgraph.ID]bool, len(p.Skills))
	for _, known := range p.Skills {
		skill, ok := pl.graph.Skill(known.Skill)
		switch {
		case !ok:
			return invalidf("skill %d is not in the skill graph", known.Skill)
		case seen[known.Skill]:
			return invalidf("%s is listed twice", skill.Name)
		case !known.Level.Valid():
			return invalidf("%s has unknown level %q", skill.Name, known.Level)
		case known.Years < 0 || known.Years > MaxYears:
			return invalidf("%s: years must be between 0 and %d", skill.Name, MaxYears)
		}
		seen[known.Skill] = true
	}
	return pl.checkGoal(p.Goal)
}

func (pl *Planner) checkGoal(g Goal) error {
	if g.IsZero() {
		return nil
	}
	if !g.Kind.Valid() {
		return invalidf("unknown goal kind %q", g.Kind)
	}
	if title := strings.TrimSpace(g.Title); title == "" || utf8.RuneCountInString(title) > maxTitleLen {
		return invalidf("the goal needs a title of at most %d characters", maxTitleLen)
	}
	if g.Template != "" {
		if _, ok := pl.catalog.Goal(g.Template); !ok {
			return invalidf("goal template %q does not exist", g.Template)
		}
	}
	if len(g.Skills) == 0 {
		return invalidf("the goal needs at least one skill")
	}
	seen := make(map[skillgraph.ID]bool, len(g.Skills))
	for _, id := range g.Skills {
		skill, ok := pl.graph.Skill(id)
		switch {
		case !ok:
			return invalidf("goal skill %d is not in the skill graph", id)
		case seen[id]:
			return invalidf("the goal lists %s twice", skill.Name)
		}
		seen[id] = true
	}
	return nil
}

// known returns the skills a profile covers: the listed ones and all their
// ancestors, because someone who knows PostgreSQL knows SQL.
func (pl *Planner) known(p Profile) map[skillgraph.ID]bool {
	known := make(map[skillgraph.ID]bool, len(p.Skills))
	for _, k := range p.Skills {
		known[k.Skill] = true
		for _, ancestor := range pl.graph.Ancestors(k.Skill) {
			known[ancestor.ID] = true
		}
	}
	return known
}
