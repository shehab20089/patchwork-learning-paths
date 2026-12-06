package learning

import (
	"github.com/shehab20089/patchwork-learning-paths/internal/catalog"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// GoalFit says how far one ready-made goal is from the skills a learner has.
type GoalFit struct {
	Goal catalog.GoalTemplate
	// Hours is the estimate for the skills that are missing for the goal.
	Hours int
	// Missing counts the skills to learn: the ones the goal needs, and the
	// ones those build on.
	Missing int
	// Have counts the skills of the goal that the learner already covers.
	Have int
	// Closest is true for the goal that takes the fewest hours among the
	// goals of its kind. The first one wins a tie. A kind with only one goal
	// has no closest: there is nothing to compare it with.
	Closest bool
}

// CompareGoals works out the gap to every ready-made goal of the catalog for
// a learner with the given skills, in the order of the catalog. A learner can
// then see how far each goal is before they pick one.
//
// Only which skills the learner has counts, not how well they know them: the
// same rule as in Gap.
func (pl *Planner) CompareGoals(skills []skillgraph.ID) ([]GoalFit, error) {
	p := Profile{Skills: make([]KnownSkill, 0, len(skills))}
	for _, id := range skills {
		if _, ok := pl.graph.Skill(id); !ok {
			return nil, invalidf("skill %d is not in the skill graph", id)
		}
		p.Skills = append(p.Skills, KnownSkill{Skill: id})
	}

	goals := pl.catalog.Goals()
	fits := make([]GoalFit, len(goals))
	inKind := make(map[catalog.GoalKind]int)  // how many goals a kind has
	closest := make(map[catalog.GoalKind]int) // the place of its closest goal in fits
	for i, goal := range goals {
		p.Goal = Goal{Skills: goal.Skills}
		gap := pl.Gap(p)
		fits[i] = GoalFit{Goal: goal, Hours: gap.Hours, Missing: len(gap.Missing), Have: len(gap.Have)}

		best, seen := closest[goal.Kind]
		if !seen || gap.Hours < fits[best].Hours {
			closest[goal.Kind] = i
		}
		inKind[goal.Kind]++
	}
	for kind, i := range closest {
		fits[i].Closest = inKind[kind] > 1
	}
	return fits, nil
}
