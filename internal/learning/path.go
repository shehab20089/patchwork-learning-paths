package learning

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/shehab20089/patchwork-learning-paths/internal/catalog"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// Status is where a module stands. It belongs to each module: any number of
// modules can be in progress at the same time, and there is no single
// "current step".
type Status string

// The statuses of a module.
const (
	StatusNotStarted Status = "not_started"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

// Source says how a module got into the path.
type Source string

// The ways a module can get into the path.
const (
	SourceGoal   Source = "goal"   // the goal needs the skill
	SourceParent Source = "parent" // a goal skill builds on it
	SourceAdded  Source = "added"  // the learner added it by hand
	SourceCoach  Source = "coach"  // the learner accepted a suggestion of the AI coach
)

// Aside says who took a module out of the path. A module that is set aside
// keeps its status and its ticks, so they come back if the module returns.
type Aside string

// Who can set a module aside.
const (
	AsideNo     Aside = ""            // the module is in the path
	AsideByYou  Aside = "you"         // the learner removed it by hand
	AsideByGoal Aside = "goal_change" // a profile change made it unneeded
)

// Module is one skill to learn, with the learner's progress on it.
type Module struct {
	Skill  skillgraph.ID
	Status Status
	Source Source
	// Ticked holds the numbers of the ticked checks. Checks count from 1 and
	// the numbers are kept in rising order.
	Ticked []int
	// Links holds the links the learner put on checks, in rising order of
	// the checks. A check has at most one link.
	Links []Link
	Aside Aside
}

// Path is a learner's set of modules. It also holds the modules that were
// set aside. The order of Modules has no meaning: View works out the order
// to show.
type Path struct {
	Modules []Module
}

// find returns the module for a skill, set aside or not, or nil.
func (p *Path) find(id skillgraph.ID) *Module {
	for i := range p.Modules {
		if p.Modules[i].Skill == id {
			return &p.Modules[i]
		}
	}
	return nil
}

// clone returns a copy that shares no memory with p.
func (p Path) clone() Path {
	modules := slices.Clone(p.Modules)
	for i := range modules {
		modules[i].Ticked = slices.Clone(modules[i].Ticked)
		modules[i].Links = slices.Clone(modules[i].Links)
	}
	return Path{Modules: modules}
}

// ModuleView is a module with everything worked out for showing it.
type ModuleView struct {
	Skill       skillgraph.Skill
	Stage       int
	Status      Status
	Source      Source
	ChecksDone  int
	ChecksTotal int
	// Hours is the estimate for the whole module, from the catalog. HoursLeft
	// is what remains of it for this learner.
	Hours     int
	HoursLeft int
	// Ready is true for a module that is not started and waits for nothing.
	Ready bool
	// WaitsFor lists the modules of the path that this one is better learned
	// after and that are not done yet. Of alternatives it lists one, and none
	// once one of them is done. It is advice: any module can be started at
	// any time.
	WaitsFor []skillgraph.Skill
}

// Progress counts how far a path is.
type Progress struct {
	ModulesDone  int
	ModulesTotal int
	ChecksDone   int
	ChecksTotal  int
}

// PathView is a path worked out for showing it.
type PathView struct {
	Progress Progress
	// Modules is in path order: by stage, then modules before the ones that
	// come after them, then by name.
	Modules []ModuleView
	// Next suggests what to do now: the modules in progress, or if there are
	// none, the modules that are ready to start.
	Next []NextStep
	// Done is true when the path has modules and every one of them is done.
	// It turns false again when a module is added or opened again.
	Done bool
	// HoursTotal is the estimate for every module together, and HoursLeft is
	// what remains of it.
	HoursTotal int
	HoursLeft  int
	// HoursPerWeek is the pace of the learner, or 0. A Path does not know
	// it, so View leaves it at 0 and viewOf fills it in. See Pace.
	HoursPerWeek int
	// Proof lists the checks that have a link, in path order.
	Proof []Proof
}

// hoursLeft estimates the time a module still takes. A done module takes
// none. Any other module takes its hours, cut down by the share of its
// checks that are ticked and rounded up to a whole hour.
func hoursLeft(m ModuleView) int {
	if m.Status == StatusDone {
		return 0
	}
	if m.ChecksTotal == 0 {
		return m.Hours
	}
	open := m.ChecksTotal - m.ChecksDone
	return (m.Hours*open + m.ChecksTotal - 1) / m.ChecksTotal
}

// View works out the order, the progress and the readiness of every module
// in the path. Modules that were set aside are left out.
func (pl *Planner) View(p Path) PathView {
	inPath := make(map[skillgraph.ID]Module, len(p.Modules))
	ids := make([]skillgraph.ID, 0, len(p.Modules))
	for _, m := range p.Modules {
		if m.Aside == AsideNo {
			inPath[m.Skill] = m
			ids = append(ids, m.Skill)
		}
	}

	var view PathView
	for _, sp := range pl.arrange(ids) {
		m := inPath[sp.skill.ID]
		mv := ModuleView{
			Skill:       sp.skill,
			Stage:       sp.content.Stage,
			Status:      m.Status,
			Source:      m.Source,
			ChecksDone:  min(len(m.Ticked), len(sp.content.Checks)),
			ChecksTotal: len(sp.content.Checks),
			Hours:       sp.content.Hours,
		}
		mv.HoursLeft = hoursLeft(mv)
		if m.Status != StatusDone {
			for _, before := range sp.waitsFor(inPath) {
				earlier, _ := pl.graph.Skill(before)
				mv.WaitsFor = append(mv.WaitsFor, earlier)
			}
		}
		mv.Ready = m.Status == StatusNotStarted && len(mv.WaitsFor) == 0

		view.Modules = append(view.Modules, mv)
		view.Progress.ModulesTotal++
		view.Progress.ChecksTotal += mv.ChecksTotal
		view.Progress.ChecksDone += mv.ChecksDone
		view.HoursTotal += mv.Hours
		view.HoursLeft += mv.HoursLeft
		if m.Status == StatusDone {
			view.Progress.ModulesDone++
		}
		for _, link := range m.Links {
			// A link on a check the catalog no longer has is not shown.
			if link.Check >= 1 && link.Check <= len(sp.content.Checks) {
				view.Proof = append(view.Proof, Proof{
					Module: sp.skill, Check: link.Check, Text: sp.content.Checks[link.Check-1], URL: link.URL,
				})
			}
		}
	}
	view.Next = nextSteps(view.Modules, nil)
	view.Done = view.Progress.ModulesTotal > 0 && view.Progress.ModulesDone == view.Progress.ModulesTotal
	return view
}

// Check is one "done when" line of a module.
type Check struct {
	Number int // counts from 1
	Text   string
	Ticked bool
	// Link is the link the learner put on the check, or "".
	Link string
}

// ModuleDetail is one module with its learning content.
type ModuleDetail struct {
	ModuleView
	Learn  []string
	Checks []Check
	// General is true when the content was made from the skill's name
	// because the catalog has no entry for it.
	General bool
}

// Module returns one module of the path with its content and its checks.
func (pl *Planner) Module(p Path, id skillgraph.ID) (ModuleDetail, error) {
	m, content, err := pl.module(&p, id)
	if err != nil {
		return ModuleDetail{}, err
	}
	var view ModuleView
	for _, mv := range pl.View(p).Modules {
		if mv.Skill.ID == id {
			view = mv
			break
		}
	}
	return detailOf(m, content, view), nil
}

// detailOf puts the view of a module together with its content and with the
// ticks and links of its checks.
func detailOf(m *Module, content catalog.Module, view ModuleView) ModuleDetail {
	detail := ModuleDetail{ModuleView: view, Learn: content.Learn, General: content.General}
	for i, text := range content.Checks {
		check := Check{Number: i + 1, Text: text}
		_, check.Ticked = slices.BinarySearch(m.Ticked, check.Number)
		if at, found := m.linkAt(check.Number); found {
			check.Link = m.Links[at].URL
		}
		detail.Checks = append(detail.Checks, check)
	}
	return detail
}

// checkOf returns the module of the path that has the given check. Checks
// count from 1. It fails if the path has no such module or the module has no
// such check.
func (pl *Planner) checkOf(p *Path, id skillgraph.ID, check int) (*Module, error) {
	m, content, err := pl.module(p, id)
	if err != nil {
		return nil, err
	}
	if check < 1 || check > len(content.Checks) {
		return nil, fmt.Errorf("%w: module %d has no check %d", ErrNotFound, id, check)
	}
	return m, nil
}

// module returns the module of the path for a skill, with its content. It
// fails if the path has no such module or the module is set aside.
func (pl *Planner) module(p *Path, id skillgraph.ID) (*Module, catalog.Module, error) {
	m := p.find(id)
	if m == nil || m.Aside != AsideNo {
		return nil, catalog.Module{}, fmt.Errorf("%w: the path has no module %d", ErrNotFound, id)
	}
	content, _ := pl.catalog.Module(id)
	return m, content, nil
}

// spot is where one skill sits among the skills that are learned together.
type spot struct {
	skill   skillgraph.Skill
	content catalog.Module
	after   []skillgraph.ID // the skills of the same set that this one comes after
	oneOf   []skillgraph.ID // the skills of the same set of which one is enough
	depth   int             // length of the longest chain of "after" links below it
}

// waitsFor lists the modules that are not done and that the module of this
// spot is better learned after. inPath holds the modules of the path.
func (sp spot) waitsFor(inPath map[skillgraph.ID]Module) []skillgraph.ID {
	var open []skillgraph.ID
	for _, before := range sp.after {
		if inPath[before].Status != StatusDone {
			open = append(open, before)
		}
	}
	// Of the alternatives one is enough. While none is done, the module waits
	// for the one the learner works on, or else for the first in the catalog.
	var pick skillgraph.ID
	found := false
	for _, option := range sp.oneOf {
		switch inPath[option].Status {
		case StatusDone:
			return open
		case StatusInProgress:
			if !found || inPath[pick].Status != StatusInProgress {
				pick, found = option, true
			}
		default:
			if !found {
				pick, found = option, true
			}
		}
	}
	if found {
		open = append(open, pick)
	}
	return open
}

// arrange puts skills in path order: by stage, then modules before the ones
// that come after them, then by name. Ids that are not in the graph and
// repeated ids are dropped.
//
// Only "after" links between skills of the set count. Alternatives count
// like any other link here: a module sits behind every alternative that is
// in the set. A module never comes after one from a later stage (the catalog
// checks this), so sorting by stage and then by depth always puts a module
// behind what it comes after.
func (pl *Planner) arrange(ids []skillgraph.ID) []spot {
	spots := make(map[skillgraph.ID]*spot, len(ids))
	for _, id := range ids {
		skill, ok := pl.graph.Skill(id)
		if !ok {
			continue
		}
		content, _ := pl.catalog.Module(id)
		spots[id] = &spot{skill: skill, content: content}
	}
	outside := func(id skillgraph.ID) bool {
		_, ok := spots[id]
		return !ok
	}
	for _, sp := range spots {
		sp.after = slices.DeleteFunc(slices.Clone(sp.content.After), outside)
		sp.oneOf = slices.DeleteFunc(slices.Clone(sp.content.AfterOneOf), outside)
	}

	// The catalog has no loops in its "after" links, so this ends.
	depths := make(map[skillgraph.ID]int, len(spots))
	var depthOf func(skillgraph.ID) int
	depthOf = func(id skillgraph.ID) int {
		if d, ok := depths[id]; ok {
			return d
		}
		d := 0
		for _, before := range slices.Concat(spots[id].after, spots[id].oneOf) {
			d = max(d, depthOf(before)+1)
		}
		depths[id] = d
		return d
	}

	out := make([]spot, 0, len(spots))
	for id, sp := range spots {
		sp.depth = depthOf(id)
		out = append(out, *sp)
	}
	slices.SortFunc(out, func(a, b spot) int {
		return cmp.Or(
			cmp.Compare(a.content.Stage, b.content.Stage),
			cmp.Compare(a.depth, b.depth),
			cmp.Compare(strings.ToLower(a.skill.Name), strings.ToLower(b.skill.Name)),
		)
	})
	return out
}
