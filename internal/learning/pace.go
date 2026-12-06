package learning

import "time"

// MaxHoursPerWeek is the most hours a week a learner can plan to study.
const MaxHoursPerWeek = 80

// SetPace sets how many hours a week the learner plans to study. Zero takes
// the pace away.
func (l *Learner) SetPace(hoursPerWeek int) error {
	if hoursPerWeek < 0 || hoursPerWeek > MaxHoursPerWeek {
		return invalidf("the hours a week must be between 0 and %d", MaxHoursPerWeek)
	}
	l.HoursPerWeek = hoursPerWeek
	return nil
}

// viewOf works out the path of a learner for showing it, as View does, and
// adds their pace.
func (pl *Planner) viewOf(l Learner) PathView {
	view := pl.View(l.Path)
	view.HoursPerWeek = l.HoursPerWeek
	return view
}

// Pace says how long the rest of a path takes for a learner who studies the
// same number of hours every week.
type Pace struct {
	HoursPerWeek int
	// Weeks is how long the hours that are left take at this pace, rounded
	// up to whole weeks. It is 0 when nothing is left.
	Weeks int
	// FinishBy is the day those weeks end, counted from today.
	FinishBy time.Time
}

// Pace works out how long the rest of the path takes at the learner's pace,
// counted from today. It reports false when the learner set no pace.
//
// The hours of a path are estimates, so the weeks and the day are too.
func (v PathView) Pace(today time.Time) (Pace, bool) {
	if v.HoursPerWeek <= 0 {
		return Pace{}, false
	}
	// Dividing whole numbers rounds down. Adding almost one week of hours
	// first makes a part of a week count as a week.
	weeks := (v.HoursLeft + v.HoursPerWeek - 1) / v.HoursPerWeek
	return Pace{
		HoursPerWeek: v.HoursPerWeek,
		Weeks:        weeks,
		FinishBy:     today.AddDate(0, 0, 7*weeks),
	}, true
}
