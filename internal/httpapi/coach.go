package httpapi

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/shehab20089/patchwork-learning-paths/internal/coach"
	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// The coach routes answer with status 200 also when the AI model failed:
// the answer then comes from the rules, "source" says so, and "problem"
// says why. A screen shows the basic answer in the same place, with Retry
// when "canRetry" is true. Retry is the same call again.

// problemJSON says why a coach answer comes from the rules.
type problemJSON struct {
	Code    coach.Problem `json:"code"`
	Message string        `json:"message"`
	// CanRetry is false when the same call would fail the same way, so a
	// screen shows Retry only when it is true.
	CanRetry bool `json:"canRetry"`
}

// toProblem returns nil when there is no problem, which is null in JSON.
func toProblem(p coach.Problem) *problemJSON {
	if p == coach.ProblemNone {
		return nil
	}
	return &problemJSON{Code: p, Message: p.Message(), CanRetry: p.CanRetry()}
}

// explanationJSON tells a learner why a module matters and how to begin.
type explanationJSON struct {
	Source    coach.Source `json:"source"` // "ai" or "rules"
	Problem   *problemJSON `json:"problem"`
	Summary   string       `json:"summary"`
	Bridges   []bridgeJSON `json:"bridges"`
	FirstStep string       `json:"firstStep"`
}

// bridgeJSON ties a skill the learner has to the skill of the module.
type bridgeJSON struct {
	From skillJSON `json:"from"`
	Note string    `json:"note"`
}

// explainModule answers POST /api/users/{user}/path/modules/{skill}/explain.
func (a *API) explainModule(w http.ResponseWriter, r *http.Request) error {
	user, id, err := userAndSkill(r)
	if err != nil {
		return err
	}
	profile, err := a.service.Profile(r.Context(), user)
	if err != nil {
		return err
	}
	detail, err := a.service.Module(r.Context(), user, id)
	if err != nil {
		return err
	}

	e := a.coach.Explain(r.Context(), profile, detail)
	return writeJSON(w, http.StatusOK, explanationJSON{
		Source:  e.Source,
		Problem: toProblem(e.Problem),
		Summary: e.Summary,
		Bridges: mapSlice(e.Bridges, func(b coach.Bridge) bridgeJSON {
			return bridgeJSON{From: toSkill(b.From), Note: b.Note}
		}),
		FirstStep: e.FirstStep,
	})
}

// resourcesJSON are places on the web to learn the skill of a module.
type resourcesJSON struct {
	Source  coach.Source `json:"source"` // "ai" or "rules"
	Problem *problemJSON `json:"problem"`
	// Resources are links, the one to start with first. From the AI they are
	// pages that a web search found. From the rules they are ready-made web
	// searches, of kind "search".
	Resources []resourceJSON `json:"resources"`
}

type resourceJSON struct {
	Kind  coach.ResourceKind `json:"kind"`
	Title string             `json:"title"`
	URL   string             `json:"url"`
	Site  string             `json:"site"` // the host of the URL, for example "go.dev"
	Why   string             `json:"why"`
}

// Limits for the addresses in the body of the resources route.
const (
	maxShownLinks   = 30   // three links a search, so ten searches for one module
	maxShownLinkLen = 2048 // bytes
)

type resourcesRequest struct {
	// Exclude lists the addresses of links the learner already got for this
	// module.
	Exclude []string `json:"exclude"`
}

// findResources answers POST /api/users/{user}/path/modules/{skill}/resources.
// With the AI it can take two model calls and a web search, so it is slower
// than the other coach routes.
//
// The body is optional: {"exclude": ["https://go.dev/tour/"]} asks for other
// links than the ones the learner already got. When the search finds nothing
// new, the answer has "source": "ai" and no resources.
func (a *API) findResources(w http.ResponseWriter, r *http.Request) error {
	user, id, err := userAndSkill(r)
	if err != nil {
		return err
	}
	var req resourcesRequest
	if r.ContentLength != 0 { // the body may be left out
		if req, err = decode[resourcesRequest](w, r); err != nil {
			return err
		}
	}
	if len(req.Exclude) > maxShownLinks {
		return badRequestf("exclude holds %d addresses, and %d is the most", len(req.Exclude), maxShownLinks)
	}
	for i, link := range req.Exclude {
		if len(link) > maxShownLinkLen {
			return badRequestf("address %d in exclude is longer than %d bytes", i+1, maxShownLinkLen)
		}
	}
	profile, err := a.service.Profile(r.Context(), user)
	if err != nil {
		return err
	}
	detail, err := a.service.Module(r.Context(), user, id)
	if err != nil {
		return err
	}

	found := a.coach.FindResources(r.Context(), profile, detail, req.Exclude)
	return writeJSON(w, http.StatusOK, resourcesJSON{
		Source:  found.Source,
		Problem: toProblem(found.Problem),
		Resources: mapSlice(found.Links, func(link coach.Resource) resourceJSON {
			return resourceJSON{Kind: link.Kind, Title: link.Title, URL: link.URL, Site: link.Site, Why: link.Why}
		}),
	})
}

// suggestionJSON is one skill the learner could add to the path.
type suggestionJSON struct {
	Source  coach.Source `json:"source"` // "ai" or "rules"
	Problem *problemJSON `json:"problem"`
	// Idea is null when there is nothing to suggest.
	Idea *ideaJSON `json:"idea"`
}

type ideaJSON struct {
	Skill  skillJSON `json:"skill"`
	Stage  stageJSON `json:"stage"`
	Reason string    `json:"reason"`
	// Near is the module of the path the idea is tied to.
	Near skillJSON `json:"near"`
}

type suggestRequest struct {
	Exclude []skillgraph.ID `json:"exclude"`
}

// suggest answers POST /api/users/{user}/coach/suggestion. The body is
// optional: {"exclude": [1, 2]} lists skills the learner already said no to,
// so the next idea is a different one. To take the idea, add it to the path
// with "source": "coach".
func (a *API) suggest(w http.ResponseWriter, r *http.Request) error {
	user, err := userOf(r)
	if err != nil {
		return err
	}
	var req suggestRequest
	if r.ContentLength != 0 { // the body may be left out
		if req, err = decode[suggestRequest](w, r); err != nil {
			return err
		}
	}

	profile, err := a.service.Profile(r.Context(), user)
	if err != nil {
		return err
	}
	path, err := a.service.Path(r.Context(), user)
	if err != nil {
		return err
	}
	// The rules leave the declined skills out, so the coach never gets them.
	ideas, err := a.service.Ideas(r.Context(), user, req.Exclude)
	if err != nil {
		return err
	}

	s := a.coach.Suggest(r.Context(), profile, path, ideas)
	out := suggestionJSON{Source: s.Source, Problem: toProblem(s.Problem)}
	if s.Idea != nil {
		out.Idea = &ideaJSON{
			Skill:  toSkill(s.Idea.Skill),
			Stage:  a.stage(s.Idea.Stage),
			Reason: s.Reason,
			Near:   toSkill(s.Idea.Near),
		}
	}
	return writeJSON(w, http.StatusOK, out)
}

// foundSkillsJSON are the skills the coach found in a text of the learner.
type foundSkillsJSON struct {
	Source  coach.Source `json:"source"` // "ai" or "rules"
	Problem *problemJSON `json:"problem"`
	// Skills are in the order of the text, twelve at most, and none of them
	// is in "have".
	Skills []foundSkillJSON `json:"skills"`
	// AlreadyInList counts the finds left out because they are in "have".
	AlreadyInList int `json:"alreadyInList"`
}

type foundSkillJSON struct {
	Skill skillJSON `json:"skill"`
	// Level and Years are the guess of the AI. Both are null in an answer of
	// the rules, which cannot tell them.
	Level *learning.Level `json:"level"`
	Years *int            `json:"years"`
	// Quote is the part of the text that shows the skill. It is "" in an
	// answer of the rules.
	Quote string `json:"quote"`
}

type skillsFromTextRequest struct {
	// Text is what the learner wrote about their background. A pointer
	// tells a missing text from an empty one.
	Text *string `json:"text"`
	// Have lists the skills in the learner's list on the screen. That list
	// may not be saved yet, so the profile cannot tell.
	Have []skillgraph.ID `json:"have"`
}

// skillsFromText answers POST /api/users/{user}/coach/skills-from-text. The
// body is {"text": "...", "have": [1, 2]}. The coach reads the text and
// answers with the skills of the skill list it shows.
//
// The call reads nothing from the profile and saves nothing: the learner
// picks which finds to add, and saving the profile is another call. The
// text goes to the AI model only through this route, so only when the
// learner asks for it.
func (a *API) skillsFromText(w http.ResponseWriter, r *http.Request) error {
	if _, err := userOf(r); err != nil {
		return err
	}
	req, err := decode[skillsFromTextRequest](w, r)
	if err != nil {
		return err
	}
	if req.Text == nil {
		return badRequestf("text is missing")
	}
	text := strings.TrimSpace(*req.Text)
	switch n := utf8.RuneCountInString(text); {
	case n < coach.MinTextLen:
		return badRequestf("text has %d characters, and %d is the least", n, coach.MinTextLen)
	case n > coach.MaxTextLen:
		return badRequestf("text has %d characters, and %d is the most", n, coach.MaxTextLen)
	}
	if len(req.Have) > a.graph.Len() {
		return badRequestf("have holds %d skills, and the skill list has %d", len(req.Have), a.graph.Len())
	}

	found := a.coach.SkillsFromText(r.Context(), text, req.Have)
	return writeJSON(w, http.StatusOK, foundSkillsJSON{
		Source:  found.Source,
		Problem: toProblem(found.Problem),
		Skills: mapSlice(found.Skills, func(f coach.FoundSkill) foundSkillJSON {
			out := foundSkillJSON{Skill: toSkill(f.Skill), Quote: f.Quote}
			if found.Source == coach.SourceAI {
				out.Level, out.Years = &f.Level, &f.Years
			}
			return out
		}),
		AlreadyInList: found.AlreadyListed,
	})
}

// failNext answers POST /api/debug/coach/fail-next. The next call to the AI
// model then fails, so the fallback can be shown. The route exists only when
// the server was started for a demo.
func (a *API) failNext(w http.ResponseWriter, _ *http.Request) error {
	a.failSwitch.FailNext(1)
	return writeJSON(w, http.StatusOK, map[string]int{"failNext": 1})
}
