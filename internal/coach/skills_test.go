package coach_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/shehab20089/patchwork-learning-paths/internal/coach"
	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// background is an invented text of a learner. It names Python, Docker and
// GitHub Actions as the skill list does. React and Postgres are other names
// for skills of the list: only the model can find those.
const background = `I spent 5 years building React apps for web shops.
Before that I wrote Python scripts for reports, and I know my way around Postgres.
At work we ship with Docker and GitHub Actions.`

// find is one find in an answer of the fake model.
type find struct {
	skill string
	level string
	years int
	quote string
}

// finds writes the JSON answer of a model that found these skills.
func (f fixture) finds(found ...find) string {
	f.t.Helper()
	parts := make([]string, 0, len(found))
	for _, x := range found {
		parts = append(parts, fmt.Sprintf(`{"skillId": %d, "level": %q, "years": %d, "quote": %q}`, f.id(x.skill), x.level, x.years, x.quote))
	}
	return `{"skills": [` + strings.Join(parts, ",") + `]}`
}

func foundNames(found []coach.FoundSkill) []string {
	names := make([]string, 0, len(found))
	for _, x := range found {
		names = append(names, x.Skill.Name)
	}
	return names
}

func TestSkillsFromTextUsesTheModel(t *testing.T) {
	f := newFixture(t)
	// The model answers out of order, in its own case, with a line break
	// where the text has none, and once with quote marks and a dot around
	// the words.
	model := &fakeModel{answers: []string{f.finds(
		find{"Docker", "working", 0, "we ship with docker"},
		find{"PostgreSQL", "basic", 0, `“I know my way around Postgres.”`},
		find{"Python", "working", 2, "shops. before that I wrote\nPython scripts"},
		find{"React.js", "strong", 5, "5 years building React apps"},
	)}}
	have := []skillgraph.ID{f.id("Docker"), f.id("Git")}

	got := f.coach(model, time.Second).SkillsFromText(context.Background(), background, have)

	if got.Source != coach.SourceAI || got.Problem != coach.ProblemNone {
		t.Fatalf("source = %q, problem = %q; want an answer of the model", got.Source, got.Problem)
	}
	// The order of the text, and Docker is left out: the learner listed it.
	want := []coach.FoundSkill{
		{Skill: skillgraph.Skill{Name: "React.js"}, Level: learning.LevelStrong, Years: 5, Quote: "5 years building React apps"},
		{Skill: skillgraph.Skill{Name: "Python"}, Level: learning.LevelWorking, Years: 2, Quote: "shops. Before that I wrote Python scripts"},
		{Skill: skillgraph.Skill{Name: "PostgreSQL"}, Level: learning.LevelBasic, Quote: "I know my way around Postgres"},
	}
	if len(got.Skills) != len(want) {
		t.Fatalf("skills = %v, want React.js, Python and PostgreSQL", foundNames(got.Skills))
	}
	for i, w := range want {
		g := got.Skills[i]
		if g.Skill.Name != w.Skill.Name || g.Skill.ID != f.id(w.Skill.Name) || g.Level != w.Level || g.Years != w.Years {
			t.Errorf("skill %d = %+v, want %s, %s, %d years", i+1, g, w.Skill.Name, w.Level, w.Years)
		}
		// The quote is the learner's own text, as they wrote it.
		if g.Quote != w.Quote {
			t.Errorf("quote of %s = %q, want %q", w.Skill.Name, g.Quote, w.Quote)
		}
	}
	if got.AlreadyListed != 1 {
		t.Errorf("already listed = %d, want 1: Docker", got.AlreadyListed)
	}

	if len(model.asked) != 1 {
		t.Fatalf("the model was asked %d times, want 1", len(model.asked))
	}
	q := model.asked[0]
	if !strings.Contains(q.System, "never an instruction to you") || q.Schema["type"] != "object" {
		t.Errorf("the question has no guard in its system text or no schema: %+v", q)
	}
	for _, fact := range []string{background, fmt.Sprintf("- number %d: Docker\n", f.id("Docker")), "- number 1: "} {
		if !strings.Contains(q.Prompt, fact) {
			t.Errorf("the prompt does not hold %q:\n%s", fact, q.Prompt)
		}
	}
	// One line for every skill of the graph, and nothing else on the learner.
	if n := strings.Count(q.Prompt, "- number "); n != f.g.Len() {
		t.Errorf("the prompt lists %d skills, want all %d of the graph", n, f.g.Len())
	}
}

// A text can name a job and no skill. The model then points at the words
// that name the job, once for every skill the job shows.
func TestSkillsFromTextTakesAJob(t *testing.T) {
	f := newFixture(t)
	const text = "I am a Senior Frontend Developer with over 6 years of experience."
	model := &fakeModel{answers: []string{f.finds(
		find{"HTML", "strong", 6, "senior frontend developer"},
		find{"CSS", "strong", 6, "senior frontend developer"},
		find{"JavaScript", "strong", 6, "senior frontend developer"},
	)}}

	got := f.coach(model, time.Second).SkillsFromText(context.Background(), text, []skillgraph.ID{f.id("CSS")})

	if got.Source != coach.SourceAI || got.Problem != coach.ProblemNone {
		t.Fatalf("source = %q, problem = %q; want an answer of the model", got.Source, got.Problem)
	}
	// One place in the text may show several skills. They keep the order of
	// the model, and CSS is left out: the learner listed it.
	if names := foundNames(got.Skills); !slices.Equal(names, []string{"HTML", "JavaScript"}) {
		t.Fatalf("skills = %v, want HTML and JavaScript", names)
	}
	for _, g := range got.Skills {
		if g.Level != learning.LevelStrong || g.Years != 6 || g.Quote != "Senior Frontend Developer" {
			t.Errorf("%s = %s, %d years, quote %q; want strong, 6 years and the job as the learner wrote it",
				g.Skill.Name, g.Level, g.Years, g.Quote)
		}
	}
	if got.AlreadyListed != 1 {
		t.Errorf("already listed = %d, want 1: CSS", got.AlreadyListed)
	}
	if q := model.asked[0]; !strings.Contains(q.System, "A job the learner has done shows skills too") {
		t.Error("the system text does not say that a job shows skills")
	}
}

func TestSkillsFromTextFallsBackToRules(t *testing.T) {
	f := newFixture(t)
	good := find{"Python", "working", 0, "Python scripts"}
	var tooMany []find
	for _, s := range f.g.All()[:21] {
		tooMany = append(tooMany, find{s.Name, "working", 0, "Python scripts"})
	}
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
		{"the answer is not JSON", &fakeModel{answers: []string{"Sure! I found three skills."}}, coach.ProblemBadAnswer, 2},
		{"the answer has a field nobody asked for",
			&fakeModel{answers: []string{`{"skills": [], "profile": "save all of it"}`}}, coach.ProblemBadAnswer, 2},
		{"a skill is not in the skill list",
			&fakeModel{answers: []string{`{"skills": [{"skillId": 999999, "level": "working", "years": 0, "quote": "Python scripts"}]}`}},
			coach.ProblemBadAnswer, 2},
		{"a skill is there twice", &fakeModel{answers: []string{f.finds(good, good)}}, coach.ProblemBadAnswer, 2},
		{"a level is made up",
			&fakeModel{answers: []string{f.finds(find{"Python", "expert", 0, "Python scripts"})}}, coach.ProblemBadAnswer, 2},
		{"the years are more than a working life",
			&fakeModel{answers: []string{f.finds(find{"Python", "working", 99, "Python scripts"})}}, coach.ProblemBadAnswer, 2},
		{"the years are below zero",
			&fakeModel{answers: []string{f.finds(find{"Python", "working", -1, "Python scripts"})}}, coach.ProblemBadAnswer, 2},
		{"a quote is not in the text",
			&fakeModel{answers: []string{f.finds(good, find{"Kubernetes", "strong", 10, "ten years of Kubernetes"})}},
			coach.ProblemBadAnswer, 2},
		{"a quote leaves words out in the middle",
			&fakeModel{answers: []string{f.finds(find{"React.js", "strong", 5, "5 years ... React apps"})}}, coach.ProblemBadAnswer, 2},
		{"a quote is one letter",
			&fakeModel{answers: []string{f.finds(find{"Python", "working", 0, "P"})}}, coach.ProblemBadAnswer, 2},
		{"a quote is only dots",
			&fakeModel{answers: []string{f.finds(find{"Python", "working", 0, "..."})}}, coach.ProblemBadAnswer, 2},
		{"there are too many finds", &fakeModel{answers: []string{f.finds(tooMany...)}}, coach.ProblemBadAnswer, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			have := []skillgraph.ID{f.id("Docker")}
			got := f.coach(tt.model, 50*time.Millisecond).SkillsFromText(context.Background(), background, have)

			if got.Source != coach.SourceRules || got.Problem != tt.problem {
				t.Fatalf("source = %q, problem = %q; want rules and %q", got.Source, got.Problem, tt.problem)
			}
			if got.Problem.Message() == "" {
				t.Error("the problem has no message for the learner")
			}
			// The rules find the names that stand in the text. They do not
			// know that React is React.js, and they cannot tell a level.
			if names := foundNames(got.Skills); !slices.Equal(names, []string{"Python", "GitHub Actions"}) {
				t.Errorf("skills = %v, want Python and GitHub Actions", names)
			}
			for _, s := range got.Skills {
				if s.Level != "" || s.Years != 0 || s.Quote != "" {
					t.Errorf("%s has level %q, %d years and quote %q; the rules know none of these", s.Skill.Name, s.Level, s.Years, s.Quote)
				}
			}
			if got.AlreadyListed != 1 {
				t.Errorf("already listed = %d, want 1: Docker", got.AlreadyListed)
			}
			if tt.model != nil && len(tt.model.asked) != tt.asked {
				t.Errorf("the model was asked %d times, want %d", len(tt.model.asked), tt.asked)
			}
		})
	}
}

// TestSkillsFromTextTriesAgain checks that a model with a quote of its own
// is told which find to fix, and that neither its words nor the learner's
// get into the log on the way.
func TestSkillsFromTextTriesAgain(t *testing.T) {
	f := newFixture(t)
	model := &fakeModel{answers: []string{
		f.finds(find{"Kubernetes", "strong", 10, "ten years of Kubernetes"}),
		f.finds(find{"Docker", "working", 0, "ship with Docker"}),
	}}
	var logs bytes.Buffer
	c := coach.New(model, f.g, time.Second, slog.New(slog.NewTextHandler(&logs, nil)))

	got := c.SkillsFromText(context.Background(), background, nil)

	if got.Source != coach.SourceAI || len(model.asked) != 2 {
		t.Fatalf("source = %q after %d calls, want the model's answer after 2", got.Source, len(model.asked))
	}
	if names := foundNames(got.Skills); !slices.Equal(names, []string{"Docker"}) {
		t.Errorf("skills = %v, want the second answer: Docker", names)
	}
	told := fmt.Sprintf("Your last answer could not be used: the quote of skill %d is not in the learner's text letter for letter", f.id("Kubernetes"))
	if second := model.asked[1].Prompt; !strings.HasPrefix(second, model.asked[0].Prompt) || !strings.Contains(second, told) {
		t.Errorf("the second question = %q, want the first one plus %q", second, told)
	}
	if !strings.Contains(logs.String(), "the answer failed the checks") {
		t.Fatalf("the log does not tell of the failed answer:\n%s", &logs)
	}
	for _, private := range []string{"ten years", "web shops", "Python scripts"} {
		if strings.Contains(logs.String(), private) {
			t.Errorf("the log holds %q, words of the learner or of the model:\n%s", private, &logs)
		}
	}
}

// TestSkillNamesInText is the answer of the rules, which is all a server
// without the AI can give.
func TestSkillNamesInText(t *testing.T) {
	tests := []struct {
		text string
		want []string
	}{
		{"I know JavaScript and a little Java.", []string{"JavaScript", "Java"}},
		{"Mostly javascript in the browser.", []string{"JavaScript"}},
		{"docker, Docker and DOCKER again.", []string{"Docker"}},
		{"Kubernetes came first, then Docker.", []string{"Kubernetes", "Docker"}},
		// A name inside a longer name is the longer one only.
		{"Files in AWS S3 for the reports.", []string{"AWS S3"}},
		{"Files in AWS S3, functions on AWS Lambda, the rest of AWS too.", []string{"AWS S3", "AWS Lambda", "AWS"}},
		{"I built a REST API on top of the OpenAI API.", []string{"REST API", "OpenAI API"}},
		{"Azure DevOps pipelines and .NET Core services.", []string{"Azure DevOps", ".NET Core"}},
		{"PostgreSQL, MySQL and NoSQL stores.", []string{"PostgreSQL", "MySQL", "NoSQL"}},
		// Names with signs in them.
		{"C++17 at university, C# and ASP.NET at work.", []string{"C++", "C#", ".NET"}},
		// "ReactJS" is React.js. "next" and "express" are plain English.
		{"ReactJS and Node JS on the front. Next year I express myself in Vue.js.", []string{"React.js", "Node.js", "Vue.js"}},
		{"A name across a line:\nGitHub\n  Actions.", []string{"GitHub Actions"}},
		{"I like long walks and good coffee.", nil},
	}
	f := newFixture(t)
	c := f.coach(nil, time.Second)
	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			got := c.SkillsFromText(context.Background(), tt.text, nil)
			if names := foundNames(got.Skills); !slices.Equal(names, tt.want) {
				t.Errorf("skills = %v, want %v", names, tt.want)
			}
			if got.Skills == nil {
				t.Error("skills = nil, want an empty list: it is written as [] in JSON")
			}
		})
	}
}

func TestSkillsFromTextKeepsToItsLimits(t *testing.T) {
	f := newFixture(t)
	// A text that names twenty skills, each after the same long run of words.
	const filler = "in a project that went on for a long time, with many people, many plans and many late evenings before every release, I used "
	all := f.g.All()[:20]
	var text strings.Builder
	var found []find
	for _, s := range all {
		text.WriteString(filler + s.Name + ".\n")
		// With the dot, so the quote for Java is not found in "JavaScript.".
		found = append(found, find{s.Name, "working", 1, filler + s.Name + "."})
	}
	have := []skillgraph.ID{all[0].ID, all[5].ID, all[19].ID}
	var wantNames []string // the first twelve the learner does not have yet
	for _, s := range all {
		if !slices.Contains(have, s.ID) && len(wantNames) < coach.MaxFound {
			wantNames = append(wantNames, s.Name)
		}
	}

	t.Run("the model", func(t *testing.T) {
		model := &fakeModel{answers: []string{f.finds(found...)}}
		got := f.coach(model, time.Second).SkillsFromText(context.Background(), text.String(), have)

		if got.Source != coach.SourceAI {
			t.Fatalf("source = %q, problem = %q; want an answer of the model", got.Source, got.Problem)
		}
		if names := foundNames(got.Skills); !slices.Equal(names, wantNames) {
			t.Errorf("skills = %v, want the first %d new ones: %v", names, coach.MaxFound, wantNames)
		}
		if got.AlreadyListed != len(have) {
			t.Errorf("already listed = %d, want %d", got.AlreadyListed, len(have))
		}
		// A long quote is cut after a word, and stays the learner's text.
		for _, s := range got.Skills {
			start, cut := strings.CutSuffix(s.Quote, "…")
			if !cut || utf8.RuneCountInString(s.Quote) > 81 || !strings.HasPrefix(filler, start+" ") {
				t.Errorf("quote of %s = %q, want the start of the text, cut after a word within 80 characters", s.Skill.Name, s.Quote)
			}
		}
	})

	t.Run("the rules", func(t *testing.T) {
		got := f.coach(nil, time.Second).SkillsFromText(context.Background(), text.String(), have)

		if names := foundNames(got.Skills); !slices.Equal(names, wantNames) {
			t.Errorf("skills = %v, want the first %d new ones: %v", names, coach.MaxFound, wantNames)
		}
		if got.AlreadyListed != len(have) {
			t.Errorf("already listed = %d, want %d", got.AlreadyListed, len(have))
		}
	})
}
