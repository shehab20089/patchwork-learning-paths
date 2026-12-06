package learning

import "errors"

// ErrNoPath means the learner has no path yet, so there is nothing to report.
var ErrNoPath = errors.New("no path")

// Report is a learner's whole path with every check: what is needed to write
// the path out, for example as a file the learner keeps.
type Report struct {
	Goal Goal
	Path PathView
	// Stages holds every module of the path, in path order, under its stage.
	// A stage without a module is left out.
	Stages []StageReport
}

// StageReport is one stage of the catalog with the modules of the path that
// belong to it.
type StageReport struct {
	Number  int
	Name    string
	Modules []ModuleDetail
}

// Report puts together the goal, the path and every module with its checks.
// It fails with ErrNoPath for a learner without modules.
func (pl *Planner) Report(l Learner) (Report, error) {
	view := pl.View(l.Path)
	if len(view.Modules) == 0 {
		return Report{}, ErrNoPath
	}
	view.HoursPerWeek = l.HoursPerWeek

	names := make(map[int]string)
	for _, stage := range pl.catalog.Stages() {
		names[stage.Number] = stage.Name
	}

	report := Report{Goal: l.Profile.Goal, Path: view}
	for _, mv := range view.Modules {
		// The modules come sorted by stage, so a new stage starts when the
		// number changes.
		if n := len(report.Stages); n == 0 || report.Stages[n-1].Number != mv.Stage {
			report.Stages = append(report.Stages, StageReport{Number: mv.Stage, Name: names[mv.Stage]})
		}
		stage := &report.Stages[len(report.Stages)-1]
		content, _ := pl.catalog.Module(mv.Skill.ID)
		stage.Modules = append(stage.Modules, detailOf(l.Path.find(mv.Skill.ID), content, mv))
	}
	return report, nil
}
