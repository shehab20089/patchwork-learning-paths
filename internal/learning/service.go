package learning

import (
	"context"

	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// Store saves and loads what is known about each learner. This package only
// says what it needs; the program plugs in a real store at start-up (see
// package sqlite).
type Store interface {
	// Learner returns what is saved for a user. A user that is not known
	// yet has an empty Learner.
	Learner(ctx context.Context, user string) (Learner, error)
	// Update loads the learner, lets change edit it and saves the result,
	// all as one step. If change returns an error, nothing is saved and
	// Update returns that error.
	Update(ctx context.Context, user string, change func(*Learner) error) error
}

// Service is the door to the rules for the rest of the program. Each method
// loads a learner, applies one rule with the Planner and saves the result.
type Service struct {
	planner *Planner
	store   Store
}

// NewService returns a Service that applies the planner's rules to the
// learners in the store.
func NewService(planner *Planner, store Store) *Service {
	return &Service{planner: planner, store: store}
}

// GoalFromTemplate returns the goal described by a catalog template.
func (s *Service) GoalFromTemplate(id string) (Goal, error) {
	return s.planner.GoalFromTemplate(id)
}

// Profile returns the saved profile of a user.
func (s *Service) Profile(ctx context.Context, user string) (Profile, error) {
	l, err := s.store.Learner(ctx, user)
	return l.Profile, err
}

// SaveProfile saves a new profile. If the user has a path, it is pieced
// again and the result says what changed.
func (s *Service) SaveProfile(ctx context.Context, user string, p Profile) (Change, error) {
	var change Change
	err := s.store.Update(ctx, user, func(l *Learner) error {
		var err error
		change, err = s.planner.ChangeProfile(l, p)
		return err
	})
	return change, err
}

// StartOver forgets what is saved for a user: the profile, the path and the
// progress. The user is then like one that was never seen.
func (s *Service) StartOver(ctx context.Context, user string) error {
	return s.store.Update(ctx, user, func(l *Learner) error {
		*l = Learner{}
		return nil
	})
}

// PreviewProfile says what saving the profile would do to the user's path.
// It saves nothing.
func (s *Service) PreviewProfile(ctx context.Context, user string, p Profile) (Change, error) {
	l, err := s.store.Learner(ctx, user)
	if err != nil {
		return Change{}, err
	}
	return s.planner.PreviewProfile(l, p)
}

// Gap lists the skills missing for the goal of the saved profile.
func (s *Service) Gap(ctx context.Context, user string) (Gap, error) {
	l, err := s.store.Learner(ctx, user)
	if err != nil {
		return Gap{}, err
	}
	return s.planner.Gap(l.Profile), nil
}

// GapFor lists the skills missing for a profile that is not saved, so a
// screen can show the gap while the learner is still editing.
func (s *Service) GapFor(p Profile) (Gap, error) {
	if err := s.planner.CheckProfile(p); err != nil {
		return Gap{}, err
	}
	return s.planner.Gap(p), nil
}

// CompareGoals says how far each ready-made goal of the catalog is for a
// learner with the given skills. It reads and saves nothing.
func (s *Service) CompareGoals(skills []skillgraph.ID) ([]GoalFit, error) {
	return s.planner.CompareGoals(skills)
}

// CreatePath makes the user's path hold exactly the given skills.
func (s *Service) CreatePath(ctx context.Context, user string, skills []skillgraph.ID) (PathView, error) {
	return s.changePath(ctx, user, func(l *Learner) error {
		return s.planner.SetPath(l, skills)
	})
}

// Path returns the user's path, worked out for showing it.
func (s *Service) Path(ctx context.Context, user string) (PathView, error) {
	l, err := s.store.Learner(ctx, user)
	if err != nil {
		return PathView{}, err
	}
	return s.view(l), nil
}

// Report returns the user's whole path with every check, for writing it out.
// It fails with ErrNoPath for a user without a path.
func (s *Service) Report(ctx context.Context, user string) (Report, error) {
	l, err := s.store.Learner(ctx, user)
	if err != nil {
		return Report{}, err
	}
	return s.planner.Report(l)
}

// SetPace saves how many hours a week the user plans to study, and returns
// the path, which then says how long the rest of it takes. Zero takes the
// pace away.
func (s *Service) SetPace(ctx context.Context, user string, hoursPerWeek int) (PathView, error) {
	return s.changePath(ctx, user, func(l *Learner) error {
		return l.SetPace(hoursPerWeek)
	})
}

// Ideas lists skills that could be added to the user's path, best first.
// declined are skills the learner already said no to: they are left out.
func (s *Service) Ideas(ctx context.Context, user string, declined []skillgraph.ID) ([]Idea, error) {
	l, err := s.store.Learner(ctx, user)
	if err != nil {
		return nil, err
	}
	return s.planner.Ideas(l, declined), nil
}

// AddModule puts a skill into the user's path. The source says who asked
// for it: the learner (SourceAdded) or the coach (SourceCoach).
func (s *Service) AddModule(ctx context.Context, user string, id skillgraph.ID, source Source) (PathView, error) {
	return s.changePath(ctx, user, func(l *Learner) error {
		return s.planner.Add(l, id, source)
	})
}

// RemoveModule takes a module out of the user's path and keeps its ticks.
func (s *Service) RemoveModule(ctx context.Context, user string, id skillgraph.ID) (PathView, error) {
	return s.changePath(ctx, user, func(l *Learner) error {
		return s.planner.Remove(&l.Path, id)
	})
}

// Module returns one module of the user's path with its content.
func (s *Service) Module(ctx context.Context, user string, id skillgraph.ID) (ModuleDetail, error) {
	l, err := s.store.Learner(ctx, user)
	if err != nil {
		return ModuleDetail{}, err
	}
	return s.planner.Module(l.Path, id)
}

// Start moves a module of the user's path to in progress.
func (s *Service) Start(ctx context.Context, user string, id skillgraph.ID) (ModuleDetail, error) {
	return s.changeModule(ctx, user, id, func(p *Path) error {
		return s.planner.Start(p, id)
	})
}

// SetCheck ticks or unticks one check of a module of the user's path.
func (s *Service) SetCheck(ctx context.Context, user string, id skillgraph.ID, check int, ticked bool) (ModuleDetail, error) {
	return s.changeModule(ctx, user, id, func(p *Path) error {
		return s.planner.SetCheck(p, id, check, ticked)
	})
}

// SetLink puts a link on one check of a module of the user's path.
func (s *Service) SetLink(ctx context.Context, user string, id skillgraph.ID, check int, link string) (ModuleDetail, error) {
	return s.changeModule(ctx, user, id, func(p *Path) error {
		return s.planner.SetLink(p, id, check, link)
	})
}

// RemoveLink takes the link off one check of a module of the user's path.
func (s *Service) RemoveLink(ctx context.Context, user string, id skillgraph.ID, check int) (ModuleDetail, error) {
	return s.changeModule(ctx, user, id, func(p *Path) error {
		return s.planner.RemoveLink(p, id, check)
	})
}

// Done marks a module of the user's path done and says what comes next.
func (s *Service) Done(ctx context.Context, user string, id skillgraph.ID) (Outcome, error) {
	var out Outcome
	err := s.store.Update(ctx, user, func(l *Learner) error {
		var err error
		out, err = s.planner.Done(&l.Path, id)
		return err
	})
	return out, err
}

// changePath saves one change to a learner and returns the new path.
func (s *Service) changePath(ctx context.Context, user string, change func(*Learner) error) (PathView, error) {
	var view PathView
	err := s.store.Update(ctx, user, func(l *Learner) error {
		if err := change(l); err != nil {
			return err
		}
		view = s.view(*l)
		return nil
	})
	return view, err
}

// view works out the path of a learner for showing it, with their pace.
func (s *Service) view(l Learner) PathView {
	view := s.planner.View(l.Path)
	view.HoursPerWeek = l.HoursPerWeek
	return view
}

// changeModule saves one change to a module and returns the module.
func (s *Service) changeModule(ctx context.Context, user string, id skillgraph.ID, change func(*Path) error) (ModuleDetail, error) {
	var detail ModuleDetail
	err := s.store.Update(ctx, user, func(l *Learner) error {
		if err := change(&l.Path); err != nil {
			return err
		}
		var err error
		detail, err = s.planner.Module(l.Path, id)
		return err
	})
	return detail, err
}
