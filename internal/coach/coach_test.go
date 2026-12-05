package coach_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/shehab20089/patchwork-learning-paths/internal/catalog"
	"github.com/shehab20089/patchwork-learning-paths/internal/coach"
	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// fakeModel is a Model for tests. It gives one canned answer per call (the
// last one again when it runs out) and remembers what it was asked.
type fakeModel struct {
	answers []string
	err     error // if set, every call fails with it
	hang    bool  // if set, every call waits until the time limit ends it
	asked   []coach.Question

	pages     []coach.Page // what a web search finds
	searchErr error        // if set, every web search fails with it
	searched  []coach.Question
}

func (f *fakeModel) Ask(ctx context.Context, q coach.Question) (string, error) {
	f.asked = append(f.asked, q)
	if f.hang {
		<-ctx.Done()
		return "", ctx.Err()
	}
	if f.err != nil {
		return "", f.err
	}
	return f.answers[min(len(f.asked), len(f.answers))-1], nil
}

func (f *fakeModel) Search(ctx context.Context, q coach.Question) ([]coach.Page, error) {
	f.searched = append(f.searched, q)
	if f.hang {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if f.searchErr != nil {
		return nil, f.searchErr
	}
	return f.pages, nil
}

// fixture holds an invented learner on the real skill graph and catalog: a
// front-end developer on the way to Go backend developer.
type fixture struct {
	t       *testing.T
	g       *skillgraph.Graph
	pl      *learning.Planner
	learner learning.Learner
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	g, err := skillgraph.Load("../../skills.json")
	if err != nil {
		t.Fatalf("load the skill graph: %v", err)
	}
	c, err := catalog.Default(g)
	if err != nil {
		t.Fatalf("load the catalog: %v", err)
	}
	f := fixture{t: t, g: g, pl: learning.NewPlanner(g, c)}

	goal, err := f.pl.GoalFromTemplate("go-backend-developer")
	if err != nil {
		t.Fatalf("GoalFromTemplate: %v", err)
	}
	f.learner.Profile = learning.Profile{
		Experience: "Six years of front-end work on web shops.",
		Skills: []learning.KnownSkill{
			{Skill: f.id("JavaScript"), Level: learning.LevelStrong, Years: 6},
			{Skill: f.id("React.js"), Level: learning.LevelStrong, Years: 5},
			{Skill: f.id("Git"), Level: learning.LevelWorking},
		},
		Goal: goal,
	}
	var wanted []skillgraph.ID
	for _, missing := range f.pl.Gap(f.learner.Profile).Missing {
		wanted = append(wanted, missing.Skill.ID)
	}
	if err := f.pl.SetPath(&f.learner, wanted); err != nil {
		t.Fatalf("SetPath: %v", err)
	}
	return f
}

func (f fixture) id(name string) skillgraph.ID {
	f.t.Helper()
	s, ok := f.g.ByName(name)
	if !ok {
		f.t.Fatalf("skill %q is not in the graph", name)
	}
	return s.ID
}

func (f fixture) module(name string) learning.ModuleDetail {
	f.t.Helper()
	detail, err := f.pl.Module(f.learner.Path, f.id(name))
	if err != nil {
		f.t.Fatalf("Module(%s): %v", name, err)
	}
	return detail
}

// coach returns a coach on a model. A nil *fakeModel switches the AI off.
func (f fixture) coach(model *fakeModel, timeout time.Duration) *coach.Coach {
	log := slog.New(slog.DiscardHandler)
	if model == nil {
		return coach.New(nil, f.g, timeout, log)
	}
	return coach.New(model, f.g, timeout, log)
}

const goodExplanation = `{
	"summary": "Go is the language of your goal. Everything else in your path is used from Go code.",
	"bridges": [
		{"from": "javascript", "note": "Functions and closures work the same way. Types are checked before the program runs."},
		{"from": "Git", "note": "You keep using it as before."}
	],
	"firstStep": "Open the Tour of Go and do the first three pages."
}`

func TestExplainUsesTheModel(t *testing.T) {
	f := newFixture(t)
	model := &fakeModel{answers: []string{goodExplanation}}

	got := f.coach(model, time.Second).Explain(context.Background(), f.learner.Profile, f.module("Golang"))

	if got.Source != coach.SourceAI || got.Problem != coach.ProblemNone {
		t.Fatalf("source = %q, problem = %q; want an answer of the model", got.Source, got.Problem)
	}
	if !strings.HasPrefix(got.Summary, "Go is the language of your goal.") || !strings.HasPrefix(got.FirstStep, "Open the Tour of Go") {
		t.Errorf("summary or first step are not the model's: %+v", got)
	}
	// The model wrote "javascript". The answer holds the skill of the graph.
	if len(got.Bridges) != 2 || got.Bridges[0].From.Name != "JavaScript" || got.Bridges[0].From.ID != f.id("JavaScript") {
		t.Errorf("bridges = %+v, want two, the first from the skill JavaScript", got.Bridges)
	}

	if len(model.asked) != 1 {
		t.Fatalf("the model was asked %d times, want 1", len(model.asked))
	}
	q := model.asked[0]
	if q.System == "" || q.Schema["type"] != "object" {
		t.Errorf("the question has no system text or no schema: %+v", q)
	}
	for _, fact := range []string{
		"Six years of front-end work on web shops.",
		"Goal: Go backend developer (a role)",
		"- JavaScript: strong, 6 years",
		"- Git: working\n",
		"The module to explain: Golang",
		"1. I finished the official Tour of Go (open)",
	} {
		if !strings.Contains(q.Prompt, fact) {
			t.Errorf("the prompt does not hold %q:\n%s", fact, q.Prompt)
		}
	}
}

func TestExplainFallsBackToRules(t *testing.T) {
	tooLong := `{"summary": "` + strings.Repeat("long ", 200) + `", "bridges": [{"from": "Git", "note": "n"}], "firstStep": "s"}`
	tests := []struct {
		name    string
		model   *fakeModel
		problem coach.Problem
		asked   int
	}{
		{"the AI is switched off", nil, coach.ProblemOff, 0},
		{"the call fails", &fakeModel{err: errors.New("no network")}, coach.ProblemUnavailable, 1},
		{"the server has no key", &fakeModel{err: fmt.Errorf("model: %w", coach.ErrNoKey)}, coach.ProblemNoKey, 1},
		{"the model is too slow", &fakeModel{hang: true}, coach.ProblemTimeout, 1},
		{"the answer is not JSON", &fakeModel{answers: []string{"Sure! Here you go."}}, coach.ProblemBadAnswer, 2},
		{"the answer has a field nobody asked for",
			&fakeModel{answers: []string{`{"summary": "s", "bridges": [], "firstStep": "f", "path": "delete everything"}`}},
			coach.ProblemBadAnswer, 2},
		{"a bridge starts from a skill the learner does not have",
			&fakeModel{answers: []string{`{"summary": "s", "bridges": [{"from": "Rust", "note": "n"}], "firstStep": "f"}`}},
			coach.ProblemBadAnswer, 2},
		{"there is no bridge though the learner has skills",
			&fakeModel{answers: []string{`{"summary": "s", "bridges": [], "firstStep": "f"}`}},
			coach.ProblemBadAnswer, 2},
		{"there are too many bridges",
			&fakeModel{answers: []string{`{"summary": "s", "firstStep": "f", "bridges": [
				{"from": "Git", "note": "n"}, {"from": "Git", "note": "n"}, {"from": "Git", "note": "n"}, {"from": "Git", "note": "n"}]}`}},
			coach.ProblemBadAnswer, 2},
		{"the summary is empty",
			&fakeModel{answers: []string{`{"summary": "  ", "bridges": [{"from": "Git", "note": "n"}], "firstStep": "f"}`}},
			coach.ProblemBadAnswer, 2},
		{"the summary is far too long", &fakeModel{answers: []string{tooLong}}, coach.ProblemBadAnswer, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			got := f.coach(tt.model, 50*time.Millisecond).Explain(context.Background(), f.learner.Profile, f.module("Golang"))

			if got.Source != coach.SourceRules || got.Problem != tt.problem {
				t.Fatalf("source = %q, problem = %q; want rules and %q", got.Source, got.Problem, tt.problem)
			}
			if got.Problem.Message() == "" {
				t.Error("the problem has no message for the learner")
			}
			if want := "Your goal needs Golang."; !strings.HasPrefix(got.Summary, want) {
				t.Errorf("summary = %q, want it to start with %q", got.Summary, want)
			}
			if want := `Work toward the first open check: "I finished the official Tour of Go".`; got.FirstStep != want {
				t.Errorf("first step = %q, want %q", got.FirstStep, want)
			}
			if tt.model != nil && len(tt.model.asked) != tt.asked {
				t.Errorf("the model was asked %d times, want %d", len(tt.model.asked), tt.asked)
			}
		})
	}
}

func TestExplainTriesAgainAfterABadAnswer(t *testing.T) {
	f := newFixture(t)
	model := &fakeModel{answers: []string{"not json", goodExplanation}}

	got := f.coach(model, time.Second).Explain(context.Background(), f.learner.Profile, f.module("Golang"))

	if got.Source != coach.SourceAI || len(model.asked) != 2 {
		t.Fatalf("source = %q after %d calls, want the model's answer after 2", got.Source, len(model.asked))
	}
	// The second attempt is the same question, plus what was wrong.
	first, second := model.asked[0].Prompt, model.asked[1].Prompt
	const told = "Your last answer could not be used: the answer is not the JSON that was asked for"
	if strings.Contains(first, "could not be used") {
		t.Errorf("the first question already speaks of a bad answer:\n%s", first)
	}
	if !strings.HasPrefix(second, first) || !strings.Contains(second, told) {
		t.Errorf("the second question = %q, want the first one plus what was wrong", second)
	}
}

// TestExplainSaysWhichLimitWasBroken checks that a model that wrote too much
// is told so, with the numbers, before its second attempt.
func TestExplainSaysWhichLimitWasBroken(t *testing.T) {
	f := newFixture(t)
	tooLong := `{"summary": "s", "bridges": [{"from": "Git", "note": "n"}], "firstStep": "` + strings.Repeat("x", 301) + `"}`
	model := &fakeModel{answers: []string{tooLong, goodExplanation}}

	got := f.coach(model, time.Second).Explain(context.Background(), f.learner.Profile, f.module("Golang"))

	if got.Source != coach.SourceAI || len(model.asked) != 2 {
		t.Fatalf("source = %q after %d calls, want the model's answer after 2", got.Source, len(model.asked))
	}
	if want := "firstStep has 301 characters, the limit is 300"; !strings.Contains(model.asked[1].Prompt, want) {
		t.Errorf("the second question = %q, want it to say %q", model.asked[1].Prompt, want)
	}
}

func TestExplainByRules(t *testing.T) {
	f := newFixture(t)
	off := f.coach(nil, time.Second)

	t.Run("bridges come from the skill graph", func(t *testing.T) {
		// This learner has SQL and MySQL. PostgreSQL is a part of SQL, and
		// MySQL has the same parent.
		p := f.learner.Profile
		p.Skills = []learning.KnownSkill{
			{Skill: f.id("SQL"), Level: learning.LevelWorking, Years: 2},
			{Skill: f.id("MySQL"), Level: learning.LevelWorking, Years: 2},
			{Skill: f.id("Git"), Level: learning.LevelWorking},
		}
		got := off.Explain(context.Background(), p, f.module("PostgreSQL"))
		if len(got.Bridges) != 2 {
			t.Fatalf("bridges = %+v, want two (from SQL and from MySQL)", got.Bridges)
		}
		if want := "PostgreSQL is a part of SQL, which you already know."; got.Bridges[0].Note != want {
			t.Errorf("first bridge = %q, want %q", got.Bridges[0].Note, want)
		}
		if want := "PostgreSQL and MySQL are both a part of SQL, so some ideas carry over."; got.Bridges[1].Note != want {
			t.Errorf("second bridge = %q, want %q", got.Bridges[1].Note, want)
		}
	})

	t.Run("the summary names what is better done first", func(t *testing.T) {
		got := off.Explain(context.Background(), f.learner.Profile, f.module("PostgreSQL"))
		if !strings.Contains(got.Summary, "It is easier after SQL.") {
			t.Errorf("summary = %q, want it to say that SQL comes first", got.Summary)
		}
	})

	t.Run("a module with every check ticked", func(t *testing.T) {
		detail := f.module("Golang")
		for i := range detail.Checks {
			detail.Checks[i].Ticked = true
		}
		got := off.Explain(context.Background(), f.learner.Profile, detail)
		if want := "Every check is ticked. You can mark the module as done."; got.FirstStep != want {
			t.Errorf("first step = %q, want %q", got.FirstStep, want)
		}
	})
}

func TestSuggest(t *testing.T) {
	f := newFixture(t)
	ideas := f.pl.Ideas(f.learner, nil)
	if len(ideas) < 2 {
		t.Fatalf("the fixture has %d ideas, the test needs 2", len(ideas))
	}
	view := f.pl.View(f.learner.Path)
	second := ideas[1]
	// pick is the answer of a model that picks the skill with the given id.
	pick := func(id skillgraph.ID) string {
		return fmt.Sprintf(`{"skillId": %d, "reason": "It is the next step for the databases in your path."}`, id)
	}

	t.Run("the model picks one of the ideas", func(t *testing.T) {
		model := &fakeModel{answers: []string{pick(second.Skill.ID)}}
		got := f.coach(model, time.Second).Suggest(context.Background(), f.learner.Profile, view, ideas)

		if got.Source != coach.SourceAI || got.Idea == nil || got.Idea.Skill.ID != second.Skill.ID {
			t.Fatalf("suggestion = %+v, want the model's pick %s", got, second.Skill.Name)
		}
		if got.Reason != "It is the next step for the databases in your path." {
			t.Errorf("reason = %q, want the model's", got.Reason)
		}
		prompt := model.asked[0].Prompt
		for _, fact := range []string{
			"Their path\n",
			"- Golang: not started\n",
			"Skills you may suggest\n",
			fmt.Sprintf("- number %d: %s. %s", second.Skill.ID, second.Skill.Name, second.Why()),
		} {
			if !strings.Contains(prompt, fact) {
				t.Errorf("the prompt does not hold %q:\n%s", fact, prompt)
			}
		}
	})

	fallbacks := []struct {
		name    string
		model   *fakeModel
		problem coach.Problem
	}{
		{"the model picks a skill that is not an idea", &fakeModel{answers: []string{pick(f.id("Golang"))}}, coach.ProblemBadAnswer},
		{"the model picks a skill that does not exist", &fakeModel{answers: []string{pick(9999)}}, coach.ProblemBadAnswer},
		{"the model gives no reason",
			&fakeModel{answers: []string{fmt.Sprintf(`{"skillId": %d, "reason": ""}`, second.Skill.ID)}}, coach.ProblemBadAnswer},
		{"the call fails", &fakeModel{err: errors.New("no network")}, coach.ProblemUnavailable},
		{"the AI is switched off", nil, coach.ProblemOff},
	}
	for _, tt := range fallbacks {
		t.Run(tt.name, func(t *testing.T) {
			got := f.coach(tt.model, time.Second).Suggest(context.Background(), f.learner.Profile, view, ideas)
			if got.Source != coach.SourceRules || got.Problem != tt.problem {
				t.Fatalf("source = %q, problem = %q; want rules and %q", got.Source, got.Problem, tt.problem)
			}
			// The rules suggest their best idea, with their own reason.
			if got.Idea == nil || got.Idea.Skill.ID != ideas[0].Skill.ID || got.Reason != ideas[0].Why() {
				t.Errorf("suggestion = %+v, want the first idea %s with its reason", got, ideas[0].Skill.Name)
			}
		})
	}

	t.Run("nothing to suggest", func(t *testing.T) {
		model := &fakeModel{answers: []string{pick(second.Skill.ID)}}
		got := f.coach(model, time.Second).Suggest(context.Background(), f.learner.Profile, view, nil)
		if got.Idea != nil || got.Source != coach.SourceRules || got.Problem != coach.ProblemNone {
			t.Errorf("suggestion = %+v, want none and no problem", got)
		}
		if len(model.asked) != 0 {
			t.Errorf("the model was asked %d times, want 0", len(model.asked))
		}
	})
}

func TestSwitch(t *testing.T) {
	f := newFixture(t)
	model := &fakeModel{answers: []string{goodExplanation}}
	demo := coach.NewSwitch(model)
	c := coach.New(demo, f.g, time.Second, slog.New(slog.DiscardHandler))
	explain := func() coach.Explanation {
		return c.Explain(context.Background(), f.learner.Profile, f.module("Golang"))
	}

	if got := explain(); got.Source != coach.SourceAI {
		t.Fatalf("before the switch: source = %q, want ai", got.Source)
	}

	demo.FailNext(1)
	if got := explain(); got.Source != coach.SourceRules || got.Problem != coach.ProblemUnavailable {
		t.Errorf("after FailNext(1): source = %q, problem = %q; want rules and unavailable", got.Source, got.Problem)
	}
	if len(model.asked) != 1 {
		t.Errorf("the real model was asked %d times, want 1: a failed call must not reach it", len(model.asked))
	}

	// Retry is the same call again, and it works.
	if got := explain(); got.Source != coach.SourceAI {
		t.Errorf("on retry: source = %q, want ai", got.Source)
	}

	demo.FailNext(-3)
	if _, err := demo.Ask(context.Background(), coach.Question{}); err != nil {
		t.Errorf("after FailNext(-3): Ask = %v, want no failure", err)
	}
}

func TestProblemMessages(t *testing.T) {
	if got := coach.ProblemNone.Message(); got != "" {
		t.Errorf("no problem has the message %q, want none", got)
	}
	for _, p := range []coach.Problem{
		coach.ProblemOff, coach.ProblemNoKey, coach.ProblemTimeout, coach.ProblemUnavailable, coach.ProblemBadAnswer,
	} {
		if p.Message() == "" {
			t.Errorf("problem %q has no message", p)
		}
	}
}

// TestProblemCanRetry checks which problems a second try can solve. A screen
// offers Retry only for those.
func TestProblemCanRetry(t *testing.T) {
	tests := []struct {
		problem coach.Problem
		want    bool
	}{
		{coach.ProblemTimeout, true},
		{coach.ProblemUnavailable, true},
		{coach.ProblemBadAnswer, true},
		// These stay until someone starts the server again.
		{coach.ProblemOff, false},
		{coach.ProblemNoKey, false},
		{coach.ProblemNone, false},
	}
	for _, tt := range tests {
		if got := tt.problem.CanRetry(); got != tt.want {
			t.Errorf("problem %q: CanRetry = %t, want %t", tt.problem, got, tt.want)
		}
	}
}

// TestExplainRefusesTextAfterTheAnswer is a model that writes more after its
// JSON answer. The answer is not used, and the model is told why.
func TestExplainRefusesTextAfterTheAnswer(t *testing.T) {
	tests := []struct {
		name  string
		extra string
	}{
		{"a stray brace", "}"},
		{"a stray bracket", " ]"},
		{"a second answer", ` {"summary": "again"}`},
		{"a sentence", " Hope this helps!"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			model := &fakeModel{answers: []string{goodExplanation + tt.extra, goodExplanation}}

			got := f.coach(model, time.Second).Explain(context.Background(), f.learner.Profile, f.module("Golang"))

			if got.Source != coach.SourceAI || len(model.asked) != 2 {
				t.Fatalf("source = %q after %d calls, want the model's answer after 2", got.Source, len(model.asked))
			}
			if want := "the answer has text after its JSON value"; !strings.Contains(model.asked[1].Prompt, want) {
				t.Errorf("the second question = %q, want it to say %q", model.asked[1].Prompt, want)
			}
		})
	}
}
