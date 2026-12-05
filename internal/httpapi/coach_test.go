package httpapi_test

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/shehab20089/patchwork-learning-paths/internal/coach"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// fakeModel stands in for the AI model. It explains every module the same
// way, and for a suggestion it picks the last skill it is offered.
type fakeModel struct {
	picked  skillgraph.ID // the last skill it suggested
	prompts []string
}

var offeredSkill = regexp.MustCompile(`- number (\d+):`)

func (m *fakeModel) Ask(_ context.Context, q coach.Question) (string, error) {
	m.prompts = append(m.prompts, q.Prompt)
	if !strings.Contains(q.Prompt, "Skills you may suggest") {
		return `{
			"summary": "Go is the language of your goal.",
			"bridges": [{"from": "JavaScript", "note": "Functions carry over. Types are checked before the program runs."}],
			"firstStep": "Do the first three pages of the Tour of Go."
		}`, nil
	}
	offered := offeredSkill.FindAllStringSubmatch(q.Prompt, -1)
	id, _ := strconv.Atoi(offered[len(offered)-1][1])
	m.picked = skillgraph.ID(id)
	return fmt.Sprintf(`{"skillId": %d, "reason": "It fits the databases in your path."}`, id), nil
}

// The shapes the coach tests read from the answers.
type (
	problem struct {
		Code, Message string
		CanRetry      bool
	}

	explanation struct {
		Source  string
		Problem *problem
		Summary string
		Bridges []struct {
			From skill
			Note string
		}
		FirstStep string
	}
	suggestion struct {
		Source  string
		Problem *problem
		Idea    *struct {
			Skill  skill
			Stage  stage
			Reason string
			Near   skill
		}
	}
)

// withPath saves the demo profile and a path with the whole gap.
func (s server) withPath(user string) {
	s.t.Helper()
	s.do("PUT", user+"/profile", s.profileBody("go-backend-developer"), http.StatusOK, nil)
	var g gap
	s.do("GET", user+"/gap", "", http.StatusOK, &g)
	var ids []string
	for _, m := range g.Missing {
		ids = append(ids, fmt.Sprint(m.Skill.ID))
	}
	s.do("PUT", user+"/path", `{"skillIds": [`+strings.Join(ids, ",")+`]}`, http.StatusOK, nil)
}

func TestExplain(t *testing.T) {
	model := &fakeModel{}
	s := newServerWith(t, setup{model: model, demo: true})
	const user = "/api/users/demo"
	s.withPath(user)
	explain := fmt.Sprintf("%s/path/modules/%d/explain", user, s.id("Golang"))

	// The model answers.
	var e explanation
	s.do("POST", explain, "", http.StatusOK, &e)
	if e.Source != "ai" || e.Problem != nil {
		t.Fatalf("source = %q, problem = %+v; want ai and no problem", e.Source, e.Problem)
	}
	if e.Summary != "Go is the language of your goal." || !strings.HasPrefix(e.FirstStep, "Do the first three pages") {
		t.Errorf("explanation = %+v, want the model's texts", e)
	}
	if len(e.Bridges) != 1 || e.Bridges[0].From.Name != "JavaScript" || e.Bridges[0].From.ID != s.id("JavaScript") {
		t.Errorf("bridges = %+v, want one from the skill JavaScript", e.Bridges)
	}
	if !strings.Contains(model.prompts[0], "- JavaScript: strong, 6 years") {
		t.Errorf("the prompt does not hold the saved profile:\n%s", model.prompts[0])
	}

	// The model fails: same route, same status, a basic answer and the reason.
	s.do("POST", "/api/debug/coach/fail-next", "", http.StatusOK, nil)
	e = explanation{}
	s.do("POST", explain, "", http.StatusOK, &e)
	if e.Source != "rules" || e.Problem == nil || e.Problem.Code != "unavailable" || e.Problem.Message == "" {
		t.Fatalf("after fail-next: source = %q, problem = %+v; want rules and unavailable", e.Source, e.Problem)
	}
	if !e.Problem.CanRetry {
		t.Error("after fail-next: canRetry = false, want true: the next call can work")
	}
	if !strings.HasPrefix(e.Summary, "Your goal needs Golang.") || !strings.Contains(e.FirstStep, "Tour of Go") {
		t.Errorf("the basic explanation = %+v, want it made from the rules", e)
	}

	// Retry is the same call again.
	e = explanation{}
	s.do("POST", explain, "", http.StatusOK, &e)
	if e.Source != "ai" || e.Problem != nil {
		t.Errorf("on retry: source = %q, problem = %+v; want ai again", e.Source, e.Problem)
	}

	// A module that is not in the path cannot be explained.
	var apiErr apiError
	s.do("POST", fmt.Sprintf("%s/path/modules/%d/explain", user, s.id("Vue.js")), "", http.StatusNotFound, &apiErr)
	if apiErr.Error.Code != "not_found" {
		t.Errorf("explain a module that is not in the path: code = %q, want not_found", apiErr.Error.Code)
	}
}

func TestSuggest(t *testing.T) {
	model := &fakeModel{}
	s := newServerWith(t, setup{model: model})
	const user = "/api/users/demo"

	// Without a path there is nothing to suggest, and the model is not asked.
	body := s.send("POST", user+"/coach/suggestion", "").Body.String()
	if !strings.Contains(body, `"idea":null`) || !strings.Contains(body, `"problem":null`) {
		t.Fatalf("suggestion without a path = %s, want no idea and no problem", body)
	}
	if len(model.prompts) != 0 {
		t.Fatalf("the model was asked %d times without a path, want 0", len(model.prompts))
	}

	s.withPath(user)
	var first suggestion
	s.do("POST", user+"/coach/suggestion", "", http.StatusOK, &first)
	if first.Source != "ai" || first.Idea == nil || first.Idea.Skill.ID != model.picked {
		t.Fatalf("suggestion = %+v, want the model's pick %d", first, model.picked)
	}
	if first.Idea.Reason != "It fits the databases in your path." || first.Idea.Stage.Name == "" || first.Idea.Near.Name == "" {
		t.Errorf("idea = %+v, want the model's reason, a stage name and a neighbour", first.Idea)
	}

	// "Not this one": the next idea is another skill.
	var second suggestion
	s.do("POST", user+"/coach/suggestion", fmt.Sprintf(`{"exclude": [%d]}`, first.Idea.Skill.ID), http.StatusOK, &second)
	if second.Idea == nil || second.Idea.Skill.ID == first.Idea.Skill.ID {
		t.Fatalf("second suggestion = %+v, want a skill other than %s", second.Idea, first.Idea.Skill.Name)
	}

	// Taking an idea is adding a module that remembers where it came from.
	var pv path
	s.do("POST", user+"/path/modules", fmt.Sprintf(`{"skillId": %d, "source": "coach"}`, first.Idea.Skill.ID), http.StatusOK, &pv)
	added := slices.IndexFunc(pv.Modules, func(m module) bool { return m.Skill.ID == first.Idea.Skill.ID })
	if added < 0 || pv.Modules[added].Source != "coach" {
		t.Fatalf("%s is not in the path as a coach module: %+v", first.Idea.Skill.Name, pv.Modules)
	}
	// It is not suggested again.
	lastPrompt := func() string { return model.prompts[len(model.prompts)-1] }
	s.do("POST", user+"/coach/suggestion", "", http.StatusOK, nil)
	if strings.Contains(lastPrompt(), fmt.Sprintf("- number %d:", first.Idea.Skill.ID)) {
		t.Errorf("%s is offered again after it was added:\n%s", first.Idea.Skill.Name, lastPrompt())
	}

	var apiErr apiError
	s.do("POST", user+"/coach/suggestion", `{"exclude": "all"}`, http.StatusBadRequest, &apiErr)
	if apiErr.Error.Code != "bad_request" {
		t.Errorf("a body of the wrong shape: code = %q, want bad_request", apiErr.Error.Code)
	}
}

// TestCoachWithoutAModel is the service with the AI switched off. Every
// coach route still answers.
func TestCoachWithoutAModel(t *testing.T) {
	s := newServer(t)
	const user = "/api/users/demo"
	s.withPath(user)

	var e explanation
	s.do("POST", fmt.Sprintf("%s/path/modules/%d/explain", user, s.id("PostgreSQL")), "", http.StatusOK, &e)
	if e.Source != "rules" || e.Problem == nil || e.Problem.Code != "off" {
		t.Fatalf("source = %q, problem = %+v; want rules and off", e.Source, e.Problem)
	}
	if e.Problem.CanRetry {
		t.Error("canRetry = true, want false: a retry cannot switch the AI on")
	}
	if !strings.Contains(e.Summary, "It is easier after SQL.") || e.FirstStep == "" {
		t.Errorf("the basic explanation = %+v, want the advice of the rules", e)
	}

	var sg suggestion
	s.do("POST", user+"/coach/suggestion", "", http.StatusOK, &sg)
	if sg.Source != "rules" || sg.Problem == nil || sg.Problem.Code != "off" || sg.Idea == nil {
		t.Fatalf("suggestion = %+v, want an idea of the rules and the problem off", sg)
	}
	if !strings.HasPrefix(sg.Idea.Reason, "It builds on ") && !strings.HasPrefix(sg.Idea.Reason, "It is part of ") {
		t.Errorf("reason = %q, want the reason of the rules", sg.Idea.Reason)
	}

	// The demo switch is not there unless the server was started for a demo.
	var apiErr apiError
	s.do("POST", "/api/debug/coach/fail-next", "", http.StatusNotFound, &apiErr)
	if apiErr.Error.Code != "not_found" {
		t.Errorf("fail-next without the demo setting: code = %q, want not_found", apiErr.Error.Code)
	}
}
