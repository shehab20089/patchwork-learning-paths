package learning

import (
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// SetPath makes the path hold exactly the given skills. It is used when the
// learner has reviewed the gap, removed what they do not want, added skills
// of their own, and asks for the path.
//
// A skill that is already a module keeps its status and ticks. A gap skill
// that is left out is remembered as removed by the learner, so a later
// profile change does not bring it back. Done modules always stay. A module
// that was set aside and comes back without the goal needing it now counts
// as added by hand, as in Add.
func (pl *Planner) SetPath(l *Learner, skills []skillgraph.ID) error {
	if len(skills) == 0 {
		return invalidf("a path needs at least one skill")
	}
	wanted := make(map[skillgraph.ID]bool, len(skills))
	for _, id := range skills {
		if _, ok := pl.graph.Skill(id); !ok {
			return invalidf("skill %d is not in the skill graph", id)
		}
		wanted[id] = true
	}

	gap := pl.Gap(l.Profile)
	fromGap := make(map[skillgraph.ID]Source, len(gap.Missing))
	for _, missing := range gap.Missing {
		fromGap[missing.Skill.ID] = sourceOf(missing.Reason)
	}

	next := l.Path.clone()
	for i := range next.Modules {
		m := &next.Modules[i]
		switch {
		case wanted[m.Skill]:
			if _, needed := fromGap[m.Skill]; m.Aside != AsideNo && !needed {
				m.Source = SourceAdded
			}
			m.Aside = AsideNo
		case m.Aside == AsideNo && m.Status != StatusDone:
			m.Aside = AsideByYou
		}
	}
	for _, id := range skills {
		if next.find(id) != nil {
			continue
		}
		source, ok := fromGap[id]
		if !ok {
			source = SourceAdded
		}
		next.Modules = append(next.Modules, Module{Skill: id, Status: StatusNotStarted, Source: source})
	}
	for _, missing := range gap.Missing {
		if id := missing.Skill.ID; next.find(id) == nil {
			next.Modules = append(next.Modules, Module{
				Skill: id, Status: StatusNotStarted, Source: fromGap[id], Aside: AsideByYou,
			})
		}
	}
	l.Path = next
	return nil
}

// Add puts a skill into the learner's path, by hand (SourceAdded) or from a
// coach suggestion (SourceCoach). A module that was set aside comes back
// with its status and ticks. Adding a skill that is already in the path
// changes nothing.
//
// A module that comes back keeps its source while the goal still needs it.
// If the goal does not need it, the module now belongs to who brought it
// back. That keeps it in the path: the next profile change would set a goal
// module that no goal needs aside again.
func (pl *Planner) Add(l *Learner, id skillgraph.ID, source Source) error {
	if _, ok := pl.graph.Skill(id); !ok {
		return invalidf("skill %d is not in the skill graph", id)
	}
	if source != SourceAdded && source != SourceCoach {
		return invalidf("a skill can be added by hand or by the coach, not by %q", source)
	}
	m := l.Path.find(id)
	if m == nil {
		l.Path.Modules = append(l.Path.Modules, Module{Skill: id, Status: StatusNotStarted, Source: source})
		return nil
	}
	if m.Aside == AsideNo {
		return nil
	}
	m.Aside = AsideNo
	if !pl.Gap(l.Profile).needs(id) {
		m.Source = source
	}
	return nil
}

// Remove takes a module out of the path. Its status and ticks are kept, so
// they come back if the skill is added again.
func (pl *Planner) Remove(p *Path, id skillgraph.ID) error {
	m, _, err := pl.module(p, id)
	if err != nil {
		return err
	}
	m.Aside = AsideByYou
	return nil
}

// Change lists what a new profile does to a path.
type Change struct {
	// Added lists new modules, and modules that come back with their ticks.
	Added []ModuleView
	// Removed lists modules that leave the path. Their ticks are saved:
	// ChecksDone says how many.
	Removed []ModuleView
	// Kept lists the modules that stay.
	Kept []ModuleView
	// HoursLeft is the estimate for what is still to learn on the path after
	// the change.
	HoursLeft int
}

// PreviewProfile reports what saving the profile would do to the path. It
// changes nothing.
func (pl *Planner) PreviewProfile(l Learner, p Profile) (Change, error) {
	if err := pl.CheckProfile(p); err != nil {
		return Change{}, err
	}
	return pl.diff(l.Path, pl.repiece(l.Path, p)), nil
}

// ChangeProfile saves a new profile. If the learner has a path, it is
// pieced again for the new profile and the result says what changed.
func (pl *Planner) ChangeProfile(l *Learner, p Profile) (Change, error) {
	if err := pl.CheckProfile(p); err != nil {
		return Change{}, err
	}
	next := pl.repiece(l.Path, p)
	change := pl.diff(l.Path, next)
	l.Profile, l.Path = p, next
	return change, nil
}

// repiece returns the path as it should be for a new profile. The rules:
//
//   - A skill the new gap needs gets a module. One that a goal change had set
//     aside comes back with its status and ticks.
//   - A module the learner removed by hand stays out.
//   - A done module stays, whatever the new goal is.
//   - A module the learner added by hand or took from the coach stays.
//   - Every other module the new gap does not need is set aside.
//
// A learner who has no path yet does not get one from a profile change.
func (pl *Planner) repiece(old Path, p Profile) Path {
	next := old.clone()
	if len(next.Modules) == 0 {
		return next
	}

	needed := make(map[skillgraph.ID]bool)
	gap := pl.Gap(p)
	for _, missing := range gap.Missing {
		needed[missing.Skill.ID] = true
	}

	for i := range next.Modules {
		m := &next.Modules[i]
		switch {
		case m.Aside == AsideByYou:
			// The learner said no. Only the learner brings it back.
		case needed[m.Skill]:
			m.Aside = AsideNo
		case m.Aside == AsideByGoal:
			// Already out.
		case m.Status == StatusDone, m.Source == SourceAdded, m.Source == SourceCoach:
			// Stays.
		default:
			m.Aside = AsideByGoal
		}
	}
	for _, missing := range gap.Missing {
		if next.find(missing.Skill.ID) == nil {
			next.Modules = append(next.Modules, Module{
				Skill: missing.Skill.ID, Status: StatusNotStarted, Source: sourceOf(missing.Reason),
			})
		}
	}
	return next
}

// diff compares two versions of a path, module by module.
func (pl *Planner) diff(old, next Path) Change {
	wasInPath := make(map[skillgraph.ID]bool)
	for _, m := range old.Modules {
		wasInPath[m.Skill] = m.Aside == AsideNo
	}
	isInPath := make(map[skillgraph.ID]bool)

	after := pl.View(next)
	change := Change{HoursLeft: after.HoursLeft}
	for _, mv := range after.Modules {
		isInPath[mv.Skill.ID] = true
		if wasInPath[mv.Skill.ID] {
			change.Kept = append(change.Kept, mv)
		} else {
			change.Added = append(change.Added, mv)
		}
	}
	for _, mv := range pl.View(old).Modules {
		if !isInPath[mv.Skill.ID] {
			change.Removed = append(change.Removed, mv)
		}
	}
	return change
}

// sourceOf turns the reason a skill is missing into the source of its module.
func sourceOf(r Reason) Source {
	if r == ReasonParent {
		return SourceParent
	}
	return SourceGoal
}
