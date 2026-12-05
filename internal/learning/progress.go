package learning

import (
	"fmt"
	"slices"

	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// Start moves a module from not started to in progress. Starting a module
// that is already in progress or done changes nothing. Any module can be
// started: "waits for" is advice, not a lock.
func (pl *Planner) Start(p *Path, id skillgraph.ID) error {
	m, _, err := pl.module(p, id)
	if err != nil {
		return err
	}
	if m.Status == StatusNotStarted {
		m.Status = StatusInProgress
	}
	return nil
}

// SetCheck ticks or unticks one check of a module. Checks count from 1.
//
// The first tick starts a module that was not started. Unticking a check of
// a done module puts it back in progress, because a done module has every
// check ticked.
func (pl *Planner) SetCheck(p *Path, id skillgraph.ID, check int, ticked bool) error {
	m, content, err := pl.module(p, id)
	if err != nil {
		return err
	}
	if check < 1 || check > len(content.Checks) {
		return fmt.Errorf("%w: module %d has no check %d", ErrNotFound, id, check)
	}

	i, found := slices.BinarySearch(m.Ticked, check)
	switch {
	case ticked && !found:
		m.Ticked = slices.Insert(m.Ticked, i, check)
	case !ticked && found:
		m.Ticked = slices.Delete(m.Ticked, i, i+1)
	}

	switch {
	case ticked && m.Status == StatusNotStarted:
		m.Status = StatusInProgress
	case !ticked && m.Status == StatusDone:
		m.Status = StatusInProgress
	}
	return nil
}

// NextReason says why a module is suggested as the next thing to do.
type NextReason string

// The reasons a module can be suggested.
const (
	NextInProgress NextReason = "in_progress" // already started: finish it
	NextUnlocked   NextReason = "unlocked"    // it just became ready
	NextReady      NextReason = "ready"       // it is ready to start
)

// NextStep is one suggestion for what to do now.
type NextStep struct {
	Module  ModuleView
	Because NextReason
}

// Outcome is what marking a module done leads to.
type Outcome struct {
	Module   ModuleView // the module that was marked done
	Progress Progress
	// Unlocked lists the modules that became ready because this one is done.
	Unlocked []ModuleView
	// Next lists the modules in progress first, then the unlocked ones. If
	// there are neither, it lists every module that is ready.
	Next []NextStep
	// PathDone is true when every module of the path is done.
	PathDone bool
}

// Done marks a module done. It fails with ErrChecksOpen while a check of
// the module is not ticked. The outcome says what opened up and what to do
// next.
func (pl *Planner) Done(p *Path, id skillgraph.ID) (Outcome, error) {
	m, content, err := pl.module(p, id)
	if err != nil {
		return Outcome{}, err
	}
	if open := len(content.Checks) - len(m.Ticked); open > 0 {
		return Outcome{}, fmt.Errorf("%w: %d of %d checks are not ticked", ErrChecksOpen, open, len(content.Checks))
	}

	readyBefore := make(map[skillgraph.ID]bool)
	for _, mv := range pl.View(*p).Modules {
		readyBefore[mv.Skill.ID] = mv.Ready
	}
	m.Status = StatusDone

	view := pl.View(*p)
	out := Outcome{
		Progress: view.Progress,
		PathDone: view.Progress.ModulesDone == view.Progress.ModulesTotal,
	}
	for _, mv := range view.Modules {
		if mv.Skill.ID == id {
			out.Module = mv
		}
		if mv.Ready && !readyBefore[mv.Skill.ID] {
			out.Unlocked = append(out.Unlocked, mv)
		}
	}
	out.Next = nextSteps(view.Modules, out.Unlocked)
	return out, nil
}

// nextSteps lists the modules in progress first, then the ones that were
// just unlocked. If there are neither, it lists every module that is ready,
// so the learner is never left without a next step while work remains.
func nextSteps(modules, unlocked []ModuleView) []NextStep {
	var steps []NextStep
	for _, mv := range modules {
		if mv.Status == StatusInProgress {
			steps = append(steps, NextStep{Module: mv, Because: NextInProgress})
		}
	}
	for _, mv := range unlocked {
		steps = append(steps, NextStep{Module: mv, Because: NextUnlocked})
	}
	if len(steps) > 0 {
		return steps
	}
	for _, mv := range modules {
		if mv.Ready {
			steps = append(steps, NextStep{Module: mv, Because: NextReady})
		}
	}
	return steps
}
