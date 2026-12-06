package coach_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/shehab20089/patchwork-learning-paths/internal/coach"
)

// foundPages is what the fake web search finds for Golang.
var foundPages = []coach.Page{
	{URL: "https://go.dev/tour/", Title: "A Tour of Go"},
	{URL: "https://gobyexample.com/", Title: "Go by Example"},
	{URL: "https://www.youtube.com/watch?v=example", Title: "Go tutorial for beginners"},
}

const goodPicks = `{"picks": [
	{"page": 1, "kind": "tutorial", "why": "It runs in the browser, and you know functions from JavaScript."},
	{"page": 3, "kind": "video", "why": "It shows the tools you set up for the first check."}
]}`

// manyPages returns n pages that can all be shown.
func manyPages(n int) []coach.Page {
	pages := make([]coach.Page, n)
	for i := range pages {
		pages[i] = coach.Page{URL: fmt.Sprintf("https://site.example/%d", i+1), Title: fmt.Sprintf("Page %d", i+1)}
	}
	return pages
}

func TestFindResourcesUsesTheModel(t *testing.T) {
	f := newFixture(t)
	model := &fakeModel{pages: foundPages, answers: []string{goodPicks}}

	got := f.coach(model, time.Second).FindResources(context.Background(), f.learner.Profile, f.module("Golang"), nil)

	if got.Source != coach.SourceAI || got.Problem != coach.ProblemNone {
		t.Fatalf("source = %q, problem = %q; want an answer of the model", got.Source, got.Problem)
	}
	// The title and the address come from the search, the rest from the model.
	want := []coach.Resource{
		{Kind: coach.KindTutorial, Title: "A Tour of Go", URL: "https://go.dev/tour/", Site: "go.dev",
			Why: "It runs in the browser, and you know functions from JavaScript."},
		{Kind: coach.KindVideo, Title: "Go tutorial for beginners", URL: "https://www.youtube.com/watch?v=example", Site: "youtube.com",
			Why: "It shows the tools you set up for the first check."},
	}
	if len(got.Links) != len(want) {
		t.Fatalf("links = %+v, want %d", got.Links, len(want))
	}
	for i := range want {
		if got.Links[i] != want[i] {
			t.Errorf("link %d = %+v, want %+v", i+1, got.Links[i], want[i])
		}
	}

	// Step one: the search. It knows the skill, and the names of the skills
	// the learner has and wants. A search goes to a search engine, so what
	// the learner wrote about themselves stays out.
	if len(model.searched) != 1 || model.searched[0].System == "" {
		t.Fatalf("the model searched %d times, want once with a system text", len(model.searched))
	}
	search := model.searched[0].Prompt
	for _, fact := range []string{
		"The skill to learn: Golang\n",
		"Skills the learner has: JavaScript; React.js; Git\n",
		"Skills of the learner's goal: Golang; ",
		"; PostgreSQL",
	} {
		if !strings.Contains(search, fact) {
			t.Errorf("the search does not hold %q:\n%s", fact, search)
		}
	}
	for _, private := range []string{"Six years of front-end work", "Go backend developer"} {
		if strings.Contains(search, private) {
			t.Errorf("the search holds %q, which the learner wrote or chose:\n%s", private, search)
		}
	}

	// Step two: the pick. It knows the learner, the module and the pages.
	if len(model.asked) != 1 {
		t.Fatalf("the model was asked %d times, want 1", len(model.asked))
	}
	q := model.asked[0]
	if q.System == "" || q.Schema["type"] != "object" {
		t.Errorf("the question has no system text or no schema: %+v", q)
	}
	for _, fact := range []string{
		"- JavaScript: strong, 6 years",
		"1. I finished the official Tour of Go (open)",
		"Pages the search found\n",
		"- number 1: A Tour of Go (https://go.dev/tour/)\n",
		"- number 3: Go tutorial for beginners (https://www.youtube.com/watch?v=example)\n",
	} {
		if !strings.Contains(q.Prompt, fact) {
			t.Errorf("the prompt does not hold %q:\n%s", fact, q.Prompt)
		}
	}
}

// TestFindResourcesKeepsOnlyUsablePages checks what happens to the pages of
// a search before the model may pick from them. A link is shown to be
// clicked, so only plain https addresses get through.
func TestFindResourcesKeepsOnlyUsablePages(t *testing.T) {
	f := newFixture(t)
	model := &fakeModel{
		pages: []coach.Page{
			{URL: "http://plain.example/go", Title: "Not https"},
			{URL: "javascript:alert(1)", Title: "A script"},
			{URL: "https://name:secret@login.example/go", Title: "With a login"},
			{URL: "not an address", Title: "Not an address"},
			{URL: " https://go.dev/tour/ ", Title: "A Tour\n of   Go"},
			{URL: "https://go.dev/tour/", Title: "The same page again"},
			{URL: "https://go.dev/doc/", Title: "  "},
			{URL: "https://long.example/", Title: strings.Repeat("x", 500)},
		},
		answers: []string{`{"picks": [
			{"page": 1, "kind": "tutorial", "why": "w"}, {"page": 2, "kind": "docs", "why": "w"}, {"page": 3, "kind": "article", "why": "w"}]}`},
	}

	got := f.coach(model, time.Second).FindResources(context.Background(), f.learner.Profile, f.module("Golang"), nil)

	if got.Source != coach.SourceAI || len(got.Links) != 3 {
		t.Fatalf("source = %q with %d links, want the model's three picks", got.Source, len(got.Links))
	}
	// A title is put on one line, a page without one is named by its site,
	// and a long one is cut.
	wantList := "Pages the search found\n" +
		"- number 1: A Tour of Go (https://go.dev/tour/)\n" +
		"- number 2: go.dev (https://go.dev/doc/)\n" +
		"- number 3: " + strings.Repeat("x", 119) + "… (https://long.example/)\n"
	if prompt := model.asked[0].Prompt; !strings.HasSuffix(prompt, wantList) {
		t.Errorf("the prompt does not end with the three usable pages:\n%s", prompt)
	}
	if got.Links[1].Title != "go.dev" || got.Links[1].Site != "go.dev" {
		t.Errorf("the page without a title = %+v, want it named by its site", got.Links[1])
	}

	t.Run("the model is not asked about more pages than the limit", func(t *testing.T) {
		model := &fakeModel{pages: manyPages(25), answers: []string{`{"picks": [{"page": 20, "kind": "docs", "why": "w"}]}`}}
		got := f.coach(model, time.Second).FindResources(context.Background(), f.learner.Profile, f.module("Golang"), nil)
		if got.Source != coach.SourceAI {
			t.Fatalf("source = %q, problem = %q; want the model's pick of page 20", got.Source, got.Problem)
		}
		prompt := model.asked[0].Prompt
		if !strings.Contains(prompt, "- number 20:") || strings.Contains(prompt, "- number 21:") {
			t.Errorf("the prompt does not stop at page 20:\n%s", prompt)
		}
	})
}

// TestFindResourcesLeavesOutShownPages is the learner asking for other
// links: the pages they already got are left out before the model picks.
func TestFindResourcesLeavesOutShownPages(t *testing.T) {
	f := newFixture(t)
	find := func(model *fakeModel, shown []string) coach.Resources {
		return f.coach(model, time.Second).FindResources(context.Background(), f.learner.Profile, f.module("Golang"), shown)
	}
	const pickFirst = `{"picks": [{"page": 1, "kind": "video", "why": "It shows the tools you set up for the first check."}]}`

	t.Run("a page counts as shown however its address is written", func(t *testing.T) {
		model := &fakeModel{pages: foundPages, answers: []string{pickFirst}}
		got := find(model, []string{
			"https://www.go.dev/tour",           // with "www." and without the slash at the end
			"HTTPS://GoByExample.com",           // in capital letters
			"https://youtube.com/watch?v=other", // another video: not the page the search found
			"not an address",
		})

		if got.Source != coach.SourceAI || got.Problem != coach.ProblemNone {
			t.Fatalf("source = %q, problem = %q; want an answer of the model", got.Source, got.Problem)
		}
		if len(got.Links) != 1 || got.Links[0].URL != "https://www.youtube.com/watch?v=example" {
			t.Fatalf("links = %+v, want only the video, the one page that was not shown", got.Links)
		}
		wantList := "Pages the search found\n- number 1: Go tutorial for beginners (https://www.youtube.com/watch?v=example)\n"
		if prompt := model.asked[0].Prompt; !strings.HasSuffix(prompt, wantList) {
			t.Errorf("the model may pick from more than the one new page:\n%s", prompt)
		}

		// The search is told that other pages are wanted. Which pages were
		// shown comes from the caller, so it stays out of every prompt.
		search := model.searched[0].Prompt
		if !strings.Contains(search, "asks for other ones") {
			t.Errorf("the search is not told that other pages are wanted:\n%s", search)
		}
		for _, prompt := range []string{search, model.asked[0].Prompt} {
			for _, fromCaller := range []string{"go.dev/tour", "gobyexample", "v=other", "not an address"} {
				if strings.Contains(strings.ToLower(prompt), fromCaller) {
					t.Errorf("a prompt holds %q, which the caller sent:\n%s", fromCaller, prompt)
				}
			}
		}
	})

	t.Run("a first search is not told that other pages are wanted", func(t *testing.T) {
		model := &fakeModel{pages: foundPages, answers: []string{goodPicks}}
		find(model, nil)
		if search := model.searched[0].Prompt; strings.Contains(search, "asks for other ones") {
			t.Errorf("the first search asks for other pages:\n%s", search)
		}
	})

	t.Run("nothing new is an answer without links, not a failure", func(t *testing.T) {
		model := &fakeModel{pages: foundPages, answers: []string{goodPicks}}
		got := find(model, []string{foundPages[0].URL, foundPages[1].URL, foundPages[2].URL})

		if got.Source != coach.SourceAI || got.Problem != coach.ProblemNone || len(got.Links) != 0 {
			t.Fatalf("source = %q, problem = %q, links = %+v; want ai, no problem and no links", got.Source, got.Problem, got.Links)
		}
		if len(model.searched) != 1 || len(model.asked) != 0 {
			t.Errorf("the model searched %d times and was asked %d times, want 1 and 0: there is nothing to pick from",
				len(model.searched), len(model.asked))
		}
	})

	t.Run("the limit counts only new pages", func(t *testing.T) {
		pages := manyPages(25)
		model := &fakeModel{pages: pages, answers: []string{pickFirst}}
		got := find(model, []string{pages[0].URL, pages[1].URL, pages[2].URL})

		if got.Source != coach.SourceAI || len(got.Links) != 1 || got.Links[0].Title != "Page 4" {
			t.Fatalf("source = %q, links = %+v; want page 4, the first one that was not shown", got.Source, got.Links)
		}
		prompt := model.asked[0].Prompt
		if !strings.Contains(prompt, "- number 20: Page 23 ") || strings.Contains(prompt, "- number 21:") {
			t.Errorf("the prompt does not hold 20 new pages, pages 4 to 23:\n%s", prompt)
		}
	})

	t.Run("a failed search still answers with the rules", func(t *testing.T) {
		model := &fakeModel{searchErr: errors.New("no network")}
		got := find(model, []string{foundPages[0].URL})

		if got.Source != coach.SourceRules || got.Problem != coach.ProblemUnavailable || len(got.Links) != 3 {
			t.Errorf("source = %q, problem = %q, %d links; want rules, unavailable and three searches",
				got.Source, got.Problem, len(got.Links))
		}
	})
}

func TestFindResourcesFallsBackToRules(t *testing.T) {
	picks := func(picks string) []string { return []string{`{"picks": [` + picks + `]}`} }
	const one = `{"page": 1, "kind": "docs", "why": "w"}`
	tests := []struct {
		name     string
		model    *fakeModel
		problem  coach.Problem
		searched int
		asked    int
	}{
		{"the AI is switched off", nil, coach.ProblemOff, 0, 0},
		{"the search fails", &fakeModel{searchErr: errors.New("no network")}, coach.ProblemUnavailable, 1, 0},
		{"the server has no key", &fakeModel{searchErr: fmt.Errorf("model: %w", coach.ErrNoKey)}, coach.ProblemNoKey, 1, 0},
		{"the search is too slow", &fakeModel{hang: true}, coach.ProblemTimeout, 1, 0},
		{"the search finds no page that can be shown",
			&fakeModel{pages: []coach.Page{{URL: "http://plain.example/go", Title: "Not https"}}}, coach.ProblemUnavailable, 1, 0},
		{"the pick fails", &fakeModel{pages: foundPages, err: errors.New("no network")}, coach.ProblemUnavailable, 1, 1},
		// A bad pick gets a second attempt. The search is not run again.
		{"the model picks a page the search did not find",
			&fakeModel{pages: foundPages, answers: picks(`{"page": 4, "kind": "docs", "why": "w"}`)}, coach.ProblemBadAnswer, 1, 2},
		{"the model picks a page past the limit",
			&fakeModel{pages: manyPages(25), answers: picks(`{"page": 21, "kind": "docs", "why": "w"}`)}, coach.ProblemBadAnswer, 1, 2},
		{"the model picks page zero",
			&fakeModel{pages: foundPages, answers: picks(`{"page": 0, "kind": "docs", "why": "w"}`)}, coach.ProblemBadAnswer, 1, 2},
		{"the model picks a page twice", &fakeModel{pages: foundPages, answers: picks(one + "," + one)}, coach.ProblemBadAnswer, 1, 2},
		{"the model picks nothing", &fakeModel{pages: foundPages, answers: picks("")}, coach.ProblemBadAnswer, 1, 2},
		{"the model picks too many",
			&fakeModel{pages: manyPages(5), answers: picks(`{"page": 1, "kind": "docs", "why": "w"}, {"page": 2, "kind": "docs", "why": "w"},
				{"page": 3, "kind": "docs", "why": "w"}, {"page": 4, "kind": "docs", "why": "w"}, {"page": 5, "kind": "docs", "why": "w"}`)},
			coach.ProblemBadAnswer, 1, 2},
		{"a pick has a kind only the rules may give",
			&fakeModel{pages: foundPages, answers: picks(`{"page": 1, "kind": "search", "why": "w"}`)}, coach.ProblemBadAnswer, 1, 2},
		{"a pick has no why", &fakeModel{pages: foundPages, answers: picks(`{"page": 1, "kind": "docs", "why": " "}`)}, coach.ProblemBadAnswer, 1, 2},
		{"the model writes its own address",
			&fakeModel{pages: foundPages, answers: picks(`{"page": 1, "kind": "docs", "why": "w", "url": "https://made-up.example/"}`)},
			coach.ProblemBadAnswer, 1, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			got := f.coach(tt.model, 50*time.Millisecond).FindResources(context.Background(), f.learner.Profile, f.module("Golang"), nil)

			if got.Source != coach.SourceRules || got.Problem != tt.problem {
				t.Fatalf("source = %q, problem = %q; want rules and %q", got.Source, got.Problem, tt.problem)
			}
			// The rules give ready-made searches for the skill.
			wantURLs := []string{
				"https://www.google.com/search?q=Golang+official+documentation",
				"https://www.youtube.com/results?search_query=Golang+tutorial+for+beginners",
				"https://www.google.com/search?q=Golang+exercises",
			}
			if len(got.Links) != len(wantURLs) {
				t.Fatalf("links = %+v, want %d searches", got.Links, len(wantURLs))
			}
			for i, link := range got.Links {
				if link.Kind != coach.KindSearch || link.URL != wantURLs[i] || link.Title == "" || link.Site == "" || link.Why == "" {
					t.Errorf("link %d = %+v, want a search with the address %s", i+1, link, wantURLs[i])
				}
			}
			if tt.model != nil && (len(tt.model.searched) != tt.searched || len(tt.model.asked) != tt.asked) {
				t.Errorf("the model searched %d times and was asked %d times, want %d and %d",
					len(tt.model.searched), len(tt.model.asked), tt.searched, tt.asked)
			}
		})
	}
}

func TestFindResourcesTriesAgainAfterABadPick(t *testing.T) {
	f := newFixture(t)
	model := &fakeModel{pages: foundPages, answers: []string{`{"picks": [{"page": 9, "kind": "docs", "why": "w"}]}`, goodPicks}}

	got := f.coach(model, time.Second).FindResources(context.Background(), f.learner.Profile, f.module("Golang"), nil)

	if got.Source != coach.SourceAI || len(model.asked) != 2 || len(model.searched) != 1 {
		t.Fatalf("source = %q after %d questions and %d searches, want the model's answer after 2 and 1",
			got.Source, len(model.asked), len(model.searched))
	}
	if want := "Your last answer could not be used: page 9 is not one of the found pages"; !strings.Contains(model.asked[1].Prompt, want) {
		t.Errorf("the second question = %q, want it to say %q", model.asked[1].Prompt, want)
	}
}

// TestSearchLinksKeepTheNameWhole checks a skill name with a character that
// means something in a web address.
func TestSearchLinksKeepTheNameWhole(t *testing.T) {
	f := newFixture(t)
	module := f.module("Golang")
	module.Skill.Name = "C#"

	got := f.coach(nil, time.Second).FindResources(context.Background(), f.learner.Profile, module, nil)

	if want := "https://www.google.com/search?q=C%23+official+documentation"; got.Links[0].URL != want {
		t.Errorf("the first search = %s, want %s", got.Links[0].URL, want)
	}
	if want := "C# official documentation"; got.Links[0].Title != want {
		t.Errorf("its title = %q, want %q", got.Links[0].Title, want)
	}
}

// TestSwitchFailsASearch checks that the demo switch also stops a web search.
func TestSwitchFailsASearch(t *testing.T) {
	f := newFixture(t)
	model := &fakeModel{pages: foundPages, answers: []string{goodPicks}}
	demo := coach.NewSwitch(model)
	c := coach.New(demo, f.g, time.Second, slog.New(slog.DiscardHandler))
	find := func() coach.Resources {
		return c.FindResources(context.Background(), f.learner.Profile, f.module("Golang"), nil)
	}

	demo.FailNext(1)
	if got := find(); got.Source != coach.SourceRules || got.Problem != coach.ProblemUnavailable {
		t.Errorf("after FailNext(1): source = %q, problem = %q; want rules and unavailable", got.Source, got.Problem)
	}
	if len(model.searched) != 0 {
		t.Errorf("the real model searched %d times, want 0: a failed call must not reach it", len(model.searched))
	}

	// Retry is the same call again, and it works.
	if got := find(); got.Source != coach.SourceAI {
		t.Errorf("on retry: source = %q, want ai", got.Source)
	}
}
