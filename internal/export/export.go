// Package export writes a learner's path as a text file to keep: the goal,
// the progress and every check.
//
// The file is Markdown. It reads well as plain text, and a program that
// knows Markdown shows it as a page with headings and tick boxes. It uses
// the numbers of the rules and the words of the screens.
package export

import (
	"fmt"
	"strings"
	"time"

	"github.com/shehab20089/patchwork-learning-paths/internal/catalog"
	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
)

// A pace says less about the day it ends on the further away that day is:
// the day up to weeksWithADay weeks, then the month up to weeksInAYear, then
// only the year.
const (
	weeksWithADay = 8
	weeksInAYear  = 52
)

// maxGoalInName is the most characters of the goal in the name of a file.
const maxGoalInName = 60

// Markdown returns the report as Markdown text. today is the day written on
// the file, and the day the pace of the learner is counted from.
func Markdown(r learning.Report, today time.Time) string {
	var b strings.Builder

	// A goal in the learner's own words can hold anything. It goes on one line.
	if goal := strings.Join(strings.Fields(r.Goal.Title), " "); goal != "" {
		fmt.Fprintf(&b, "# My path toward %s\n\n", goal)
	} else {
		b.WriteString("# My path\n\n")
	}
	fmt.Fprintf(&b, "%sSaved on %s.\n\n", kindWords(r.Goal.Kind), today.Format("2 January 2006"))

	b.WriteString("## Where I am\n\n")
	p := r.Path.Progress
	fmt.Fprintf(&b, "- %d of %d modules done, %d of %d checks ticked\n",
		p.ModulesDone, p.ModulesTotal, p.ChecksDone, p.ChecksTotal)
	if line := hoursWords(r.Path.HoursLeft, r.Path.HoursTotal); line != "" {
		fmt.Fprintf(&b, "- %s\n", line)
	}
	if pace, ok := r.Path.Pace(today); ok && r.Path.HoursLeft > 0 {
		fmt.Fprintf(&b, "- %s\n", paceWords(pace, today))
	}

	number := 0 // modules are numbered through the whole path
	for _, stage := range r.Stages {
		fmt.Fprintf(&b, "\n## Stage %d: %s\n", stage.Number, stage.Name)
		for _, m := range stage.Modules {
			number++
			fmt.Fprintf(&b, "\n### %d. %s (%s)\n\n", number, m.Skill.Name, statusWords(m.ModuleView))
			if line := moduleHoursWords(m.ModuleView); line != "" {
				fmt.Fprintf(&b, "%s\n\n", line)
			}
			for _, check := range m.Checks {
				box := " "
				if check.Ticked {
					box = "x"
				}
				fmt.Fprintf(&b, "- [%s] %s\n", box, check.Text)
				if check.Link != "" {
					fmt.Fprintf(&b, "  - Proof: %s\n", check.Link)
				}
			}
		}
	}
	return b.String()
}

// FileName returns the name for the file of a path toward a goal, made on
// the given day: "my-path-go-backend-developer-2026-12-06.md".
//
// Of the goal only plain letters and digits are kept, in lower case and with
// a dash for everything between them. That is safe in an HTTP header and on
// every disk. A goal with no such character is left out of the name.
func FileName(goal string, today time.Time) string {
	var b strings.Builder
	b.WriteString("my-path-")
	gap := false
	for _, r := range strings.ToLower(goal) {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			gap = true
			continue
		}
		if gap && b.Len() > len("my-path-") {
			b.WriteByte('-')
		}
		gap = false
		b.WriteRune(r)
	}
	name := b.String()
	if most := len("my-path-") + maxGoalInName; len(name) > most {
		name = name[:most]
	}
	// One dash before the day, also after a goal that was cut at a dash and
	// after no goal at all.
	return strings.TrimRight(name, "-") + "-" + today.Format(time.DateOnly) + ".md"
}

// kindWords says what kind of goal the path leads to, as a sentence with a
// space after it. A path without a goal gets no sentence.
func kindWords(kind catalog.GoalKind) string {
	switch kind {
	case catalog.KindRole:
		return "A role. "
	case catalog.KindProject:
		return "A project. "
	case catalog.KindStack:
		return "A stack. "
	default:
		return ""
	}
}

// statusWords names where a module stands, as the screens do.
func statusWords(m learning.ModuleView) string {
	switch {
	case m.Status == learning.StatusDone:
		return "Done"
	case m.Status == learning.StatusInProgress:
		return "In progress"
	case m.Ready:
		return "Ready next"
	default:
		return "Later"
	}
}

// hoursWords says how much of a path is left. It is "" when nothing is left.
func hoursWords(left, total int) string {
	switch {
	case left <= 0:
		return ""
	case left < total:
		return fmt.Sprintf("About %s to go, of about %d", count(left, "hour"), total)
	default:
		return fmt.Sprintf("About %s of learning", count(total, "hour"))
	}
}

// moduleHoursWords says how big a module is, and what is left of one that is
// in progress. It is "" for a module without an estimate.
func moduleHoursWords(m learning.ModuleView) string {
	switch {
	case m.Hours <= 0:
		return ""
	case m.Status != learning.StatusInProgress || m.HoursLeft <= 0:
		return fmt.Sprintf("About %s", count(m.Hours, "hour"))
	case m.HoursLeft < m.Hours:
		return fmt.Sprintf("About %s to go, of about %d", count(m.HoursLeft, "hour"), m.Hours)
	default:
		return fmt.Sprintf("About %s to go", count(m.HoursLeft, "hour"))
	}
}

// paceWords says when the path could be finished at the learner's pace. The
// hours are estimates, so the sentence ends by saying so.
func paceWords(p learning.Pace, today time.Time) string {
	span := "about " + count(p.Weeks, "week")
	finish := p.FinishBy.Format("2 January")
	switch {
	case p.Weeks > weeksInAYear:
		// Whole years that have surely passed by then.
		span = "more than " + count(p.Weeks/weeksInAYear, "year")
		finish = p.FinishBy.Format("2006")
	case p.Weeks > weeksWithADay:
		finish = p.FinishBy.Format("January 2006")
	case p.FinishBy.Year() != today.Year():
		finish = p.FinishBy.Format("2 January 2006")
	}
	return fmt.Sprintf("At %s a week you could finish in %s, around %s. A rough guide, not a deadline.",
		count(p.HoursPerWeek, "hour"), span, finish)
}

// count writes a number with its unit: "1 hour", "6 hours".
func count(n int, unit string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", unit)
	}
	return fmt.Sprintf("%d %ss", n, unit)
}
