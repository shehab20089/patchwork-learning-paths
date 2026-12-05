package learning

import (
	"slices"

	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// Reason says why a skill is in the gap.
type Reason string

// The reasons a skill can be missing.
const (
	ReasonGoal   Reason = "goal"   // the goal needs it
	ReasonParent Reason = "parent" // a skill the goal needs builds on it
)

// MissingSkill is one skill the learner needs and does not have.
type MissingSkill struct {
	Skill  skillgraph.Skill
	Stage  int
	Reason Reason
	// Hours is the estimate for learning the skill, from the catalog.
	Hours int
	// For is the goal skill that builds on this one. It is set only when
	// Reason is ReasonParent.
	For skillgraph.Skill
}

// Why says in one sentence why the skill is listed.
func (m MissingSkill) Why() string {
	if m.Reason == ReasonParent {
		return m.For.Name + " builds on it."
	}
	return "Your goal needs it."
}

// Gap is the result of comparing a profile with its goal.
type Gap struct {
	// Missing lists the skills to learn, in the order of a path.
	Missing []MissingSkill
	// Have lists the goal skills the profile already covers, in goal order.
	Have []skillgraph.Skill
	// Hours is the estimate for all missing skills together.
	Hours int
}

// needs reports whether the skill is one of the missing skills.
func (g Gap) needs(id skillgraph.ID) bool {
	return slices.ContainsFunc(g.Missing, func(m MissingSkill) bool { return m.Skill.ID == id })
}

// HoursWithout is the estimate for the missing skills that are not in skip.
// It is what the gap takes after the learner left some skills out.
func (g Gap) HoursWithout(skip []skillgraph.ID) int {
	hours := 0
	for _, m := range g.Missing {
		if !slices.Contains(skip, m.Skill.ID) {
			hours += m.Hours
		}
	}
	return hours
}

// Gap lists the skills that are missing for the goal of a profile.
//
// A goal skill is missing if the profile does not cover it. Each missing
// skill also brings in the parents it builds on, unless the profile covers
// them or they are umbrella labels such as DevOps. A profile without a goal
// has an empty gap.
func (pl *Planner) Gap(p Profile) Gap {
	known := pl.known(p)

	var gap Gap
	missing := make(map[skillgraph.ID]MissingSkill)
	for _, id := range p.Goal.Skills {
		skill, ok := pl.graph.Skill(id)
		if !ok {
			continue
		}
		if known[id] {
			gap.Have = append(gap.Have, skill)
			continue
		}
		// A goal skill wins over an earlier entry as somebody's parent.
		missing[id] = MissingSkill{Skill: skill, Reason: ReasonGoal}
		for _, parent := range pl.graph.Ancestors(id) {
			if known[parent.ID] || pl.catalog.IsUmbrella(parent.ID) {
				continue
			}
			if _, ok := missing[parent.ID]; !ok {
				missing[parent.ID] = MissingSkill{Skill: parent, Reason: ReasonParent, For: skill}
			}
		}
	}

	ids := make([]skillgraph.ID, 0, len(missing))
	for id := range missing {
		ids = append(ids, id)
	}
	for _, sp := range pl.arrange(ids) {
		m := missing[sp.skill.ID]
		m.Stage = sp.content.Stage
		m.Hours = sp.content.Hours
		gap.Hours += m.Hours
		gap.Missing = append(gap.Missing, m)
	}
	return gap
}
