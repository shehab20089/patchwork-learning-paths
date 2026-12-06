package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/shehab20089/patchwork-learning-paths/internal/catalog"
	"github.com/shehab20089/patchwork-learning-paths/internal/coach"
	"github.com/shehab20089/patchwork-learning-paths/internal/httpapi"
	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
	"github.com/shehab20089/patchwork-learning-paths/internal/sqlite"
)

// server is the API with everything real behind it: the given skill graph,
// the catalog, the rules and a SQLite file in a temporary folder.
type server struct {
	t *testing.T
	h http.Handler
	g *skillgraph.Graph
}

// setup says what a test server is built from. The zero value is a server
// with a new SQLite file, no log and the AI switched off.
type setup struct {
	store learning.Store   // nil: a SQLite file in a temporary folder
	log   *slog.Logger     // nil: log nothing
	model coach.Model      // nil: the AI is off
	demo  bool             // add the route that makes the next AI call fail
	now   func() time.Time // nil: the real clock
}

func newServer(t *testing.T) server {
	t.Helper()
	return newServerWith(t, setup{})
}

func newServerWith(t *testing.T, s setup) server {
	t.Helper()
	g, err := skillgraph.Load("../../skills.json")
	if err != nil {
		t.Fatalf("load the skill graph: %v", err)
	}
	c, err := catalog.Default(g)
	if err != nil {
		t.Fatalf("load the catalog: %v", err)
	}
	if s.store == nil {
		store, err := sqlite.Open(context.Background(), filepath.Join(t.TempDir(), "test.db"))
		if err != nil {
			t.Fatalf("open the store: %v", err)
		}
		t.Cleanup(func() { store.Close() })
		s.store = store
	}
	if s.log == nil {
		s.log = slog.New(slog.DiscardHandler)
	}

	cfg := httpapi.Config{
		Graph:   g,
		Catalog: c,
		Service: learning.NewService(learning.NewPlanner(g, c), s.store),
		Log:     s.log,
		Now:     s.now,
	}
	model := s.model
	if s.demo {
		cfg.FailSwitch = coach.NewSwitch(s.model)
		model = cfg.FailSwitch
	}
	cfg.Coach = coach.New(model, g, time.Second, s.log)
	return server{t: t, h: httpapi.New(cfg).Handler(), g: g}
}

// send sends one request and returns the answer. body is JSON text, or ""
// for a request without a body.
func (s server) send(method, path, body string) *httptest.ResponseRecorder {
	s.t.Helper()
	return s.sendWith(method, path, body, "", "")
}

// sendWith is send with one more header, unless header is "". A browser adds
// headers that say where a request comes from, and a program does not.
func (s server) sendWith(method, path, body, header, value string) *httptest.ResponseRecorder {
	s.t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if header != "" {
		req.Header.Set(header, value)
	}
	rec := httptest.NewRecorder()
	s.h.ServeHTTP(rec, req)
	// Every answer is JSON, except 204: that one has no body at all.
	if got := rec.Header().Get("Content-Type"); rec.Code != http.StatusNoContent && !strings.HasPrefix(got, "application/json") {
		s.t.Errorf("%s %s: Content-Type = %q, want JSON", method, path, got)
	}
	return rec
}

// do sends one request, fails the test if the status is not want, and
// decodes the answer into out unless out is nil.
func (s server) do(method, path, body string, want int, out any) {
	s.t.Helper()
	rec := s.send(method, path, body)
	if rec.Code != want {
		s.t.Fatalf("%s %s = %d, want %d\nbody: %s", method, path, rec.Code, want, rec.Body)
	}
	if out == nil {
		return
	}
	if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
		s.t.Fatalf("%s %s: the answer is not the JSON the test expects: %v\nbody: %s", method, path, err, rec.Body)
	}
}

func (s server) id(name string) skillgraph.ID {
	s.t.Helper()
	skill, ok := s.g.ByName(name)
	if !ok {
		s.t.Fatalf("skill %q is not in the graph", name)
	}
	return skill.ID
}

// profileBody is the profile of an invented front-end developer who picks a
// goal template.
func (s server) profileBody(template string) string {
	return fmt.Sprintf(`{
		"experience": "Six years of front-end work on web shops.",
		"skills": [
			{"skillId": %d, "level": "strong", "years": 6},
			{"skillId": %d, "level": "strong", "years": 4},
			{"skillId": %d, "level": "strong", "years": 5},
			{"skillId": %d, "level": "strong", "years": 6},
			{"skillId": %d, "level": "working", "years": 6},
			{"skillId": %d, "level": "working", "years": 6}
		],
		"goal": {"template": %q}
	}`, s.id("JavaScript"), s.id("TypeScript"), s.id("React.js"), s.id("HTML"), s.id("CSS"), s.id("Git"), template)
}

// The shapes the tests read from the answers. Decoding ignores the case of
// field names, so ChecksDone reads "checksDone".
type (
	skill struct {
		ID   skillgraph.ID
		Name string
	}
	stage struct {
		Number int
		Name   string
	}
	module struct {
		Skill       skill
		Stage       stage
		Status      string
		Source      string
		ChecksDone  int
		ChecksTotal int
		Hours       int
		HoursLeft   int
		Ready       bool
		WaitsFor    []skill
	}
	progress struct {
		ModulesDone, ModulesTotal, ChecksDone, ChecksTotal int
	}
	nextStep struct {
		Module  module
		Because string
	}
	pace struct {
		HoursPerWeek int
		Weeks        int
		FinishBy     string
	}
	path struct {
		Progress   progress
		HoursTotal int
		HoursLeft  int
		Modules    []module
		Next       []nextStep
		Done       bool
		Pace       *pace // nil when the learner set no pace
		Proof      []proof
	}
	proof struct {
		ModuleID   skillgraph.ID
		ModuleName string
		Check      int
		Text       string
		URL        string
	}
	moduleDetail struct {
		module
		Learn  []string
		Checks []struct {
			Number int
			Text   string
			Ticked bool
			Link   *string // nil when the check has no link
		}
		General bool
	}
	change struct {
		Added, Removed, Kept []module
		HoursLeft            int
	}
	gap struct {
		Hours     int
		ListHours int
		Missing   []struct {
			Skill  skill
			Stage  stage
			Hours  int
			Reason string
			For    *skill
			Why    string
		}
		Have []skill
	}
	profile struct {
		Experience string
		Skills     []struct {
			Skill skill
			Level string
			Years int
		}
		Goal *struct {
			Kind, Title, Template string
			Skills                []skill
		}
	}
	apiError struct {
		Error struct{ Code, Message, Reason string }
	}
)

func names(modules []module) []string {
	out := make([]string, 0, len(modules))
	for _, m := range modules {
		out = append(out, m.Skill.Name)
	}
	return out
}

func wantNames(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("%s:\n got  %v\n want %v", what, got, want)
	}
}

func TestHealth(t *testing.T) {
	type health struct {
		Status string
		Demo   bool
	}

	var got health
	newServer(t).do("GET", "/api/health", "", http.StatusOK, &got)
	if want := (health{Status: "ok"}); got != want {
		t.Errorf("health = %+v, want %+v", got, want)
	}

	// A server started for a demo says so: the screens then show the button
	// that makes the next AI call fail.
	demo := newServerWith(t, setup{model: &fakeModel{}, demo: true})
	demo.do("GET", "/api/health", "", http.StatusOK, &got)
	if want := (health{Status: "ok", Demo: true}); got != want {
		t.Errorf("health of a demo server = %+v, want %+v", got, want)
	}
}

func TestListSkills(t *testing.T) {
	s := newServer(t)
	type listed struct {
		skill
		Parent *skill
	}
	var all, found struct{ Skills []listed }

	s.do("GET", "/api/skills", "", http.StatusOK, &all)
	if len(all.Skills) != s.g.Len() {
		t.Errorf("GET /api/skills lists %d skills, want %d", len(all.Skills), s.g.Len())
	}

	s.do("GET", "/api/skills?q=postgres", "", http.StatusOK, &found)
	if len(found.Skills) != 1 || found.Skills[0].Name != "PostgreSQL" {
		t.Fatalf("search for postgres = %+v, want only PostgreSQL", found.Skills)
	}
	if p := found.Skills[0].Parent; p == nil || p.Name != "SQL" {
		t.Errorf("parent of PostgreSQL = %+v, want SQL", p)
	}

	s.do("GET", "/api/skills?q=no-such-skill", "", http.StatusOK, &found)
	if len(found.Skills) != 0 {
		t.Errorf("search for nothing = %+v, want no skills", found.Skills)
	}
}

func TestListGoalTemplates(t *testing.T) {
	s := newServer(t)
	var got struct {
		GoalTemplates []struct {
			ID, Kind, Title, Summary string
			Skills                   []skill
		}
	}
	s.do("GET", "/api/goal-templates", "", http.StatusOK, &got)
	if len(got.GoalTemplates) != 8 {
		t.Fatalf("%d goal templates, want 8", len(got.GoalTemplates))
	}
	for _, tpl := range got.GoalTemplates {
		if tpl.ID == "" || tpl.Kind == "" || tpl.Title == "" || tpl.Summary == "" || len(tpl.Skills) == 0 {
			t.Errorf("goal template %+v has an empty field", tpl)
		}
		for _, sk := range tpl.Skills {
			if sk.Name == "" {
				t.Errorf("goal template %s has a skill without a name: %+v", tpl.ID, sk)
			}
		}
	}
}

// TestDemoStory walks through the five capabilities the way a screen would,
// with one request per click.
func TestDemoStory(t *testing.T) {
	s := newServer(t)
	const user = "/api/users/demo"

	// A user that is not known yet has an empty profile and an empty path.
	var p profile
	s.do("GET", user+"/profile", "", http.StatusOK, &p)
	if p.Experience != "" || len(p.Skills) != 0 || p.Goal != nil {
		t.Fatalf("profile of a new user = %+v, want an empty one", p)
	}

	// 1. Skill profile. The gap can be shown before anything is saved.
	var g gap
	s.do("POST", user+"/gap", s.profileBody("go-backend-developer"), http.StatusOK, &g)
	if len(g.Missing) != 10 || g.Hours != 176 || g.Missing[0].Hours != 40 {
		t.Fatalf("draft gap = %d missing and %d hours, want 10 and 176, with 40 for Golang", len(g.Missing), g.Hours)
	}
	s.do("GET", user+"/profile", "", http.StatusOK, &p)
	if p.Goal != nil {
		t.Fatalf("the draft gap saved the profile: %+v", p)
	}

	var saved struct {
		Profile profile
		Change  change
	}
	s.do("PUT", user+"/profile", s.profileBody("go-backend-developer"), http.StatusOK, &saved)
	if saved.Profile.Goal == nil || saved.Profile.Goal.Title != "Go backend developer" || len(saved.Profile.Skills) != 6 {
		t.Fatalf("saved profile = %+v, want the Go backend goal and 6 skills", saved.Profile)
	}
	if saved.Profile.Skills[0].Skill.Name != "JavaScript" {
		t.Errorf("first skill = %+v, want JavaScript with its name", saved.Profile.Skills[0])
	}
	if n := len(saved.Change.Added) + len(saved.Change.Removed) + len(saved.Change.Kept); n != 0 {
		t.Errorf("saving a profile without a path changed %d modules, want 0", n)
	}

	// 2. Gap analysis of the saved profile.
	s.do("GET", user+"/gap", "", http.StatusOK, &g)
	if len(g.Missing) != 10 || len(g.Have) != 0 || g.ListHours != 176 {
		t.Fatalf("gap = %d missing, %d have and %d hours for the list, want 10, 0 and 176", len(g.Missing), len(g.Have), g.ListHours)
	}
	// Leaving Microservices and Redis out takes 20 and 8 hours off the list.
	var shorter gap
	s.do("GET", fmt.Sprintf("%s/gap?skip=%d,%d", user, s.id("Microservices"), s.id("Redis")), "", http.StatusOK, &shorter)
	if shorter.Hours != 176 || shorter.ListHours != 148 || len(shorter.Missing) != 10 {
		t.Errorf("gap with two skills skipped = %d hours, %d for the list and %d missing; want 176, 148 and 10", shorter.Hours, shorter.ListHours, len(shorter.Missing))
	}
	var wanted []string
	for _, m := range g.Missing {
		if m.Stage.Name == "" || m.Why == "" {
			t.Errorf("missing skill %s has no stage name or no reason: %+v", m.Skill.Name, m)
		}
		if (m.Reason == "parent") != (m.For != nil) {
			t.Errorf("missing skill %s: reason %q does not fit for = %+v", m.Skill.Name, m.Reason, m.For)
		}
		if m.Skill.Name != "Microservices" {
			wanted = append(wanted, fmt.Sprint(m.Skill.ID))
		}
	}

	// 3. Learning path: the gap without Microservices, plus JWT by hand.
	var pv path
	s.do("PUT", user+"/path", `{"skillIds": [`+strings.Join(wanted, ",")+`]}`, http.StatusOK, &pv)
	if pv.Progress.ModulesTotal != 9 {
		t.Fatalf("new path has %d modules, want 9", pv.Progress.ModulesTotal)
	}
	s.do("POST", user+"/path/modules", fmt.Sprintf(`{"skillId": %d}`, s.id("JWT")), http.StatusOK, &pv)
	if want := (progress{ModulesTotal: 10, ChecksTotal: 34}); pv.Progress != want {
		t.Fatalf("progress after adding JWT = %+v, want %+v", pv.Progress, want)
	}
	if pv.HoursTotal != 161 || pv.HoursLeft != 161 {
		t.Errorf("a new path has %d of %d hours left, want 161 of 161", pv.HoursLeft, pv.HoursTotal)
	}
	if len(pv.Next) == 0 || pv.Next[0].Because != "ready" {
		t.Errorf("next on a fresh path = %+v, want the modules that are ready", pv.Next)
	}

	// 4. Progress: two modules at once, then Golang gets done.
	golang := fmt.Sprintf("%s/path/modules/%d", user, s.id("Golang"))
	sql := fmt.Sprintf("%s/path/modules/%d", user, s.id("SQL"))

	var detail moduleDetail
	s.do("POST", golang+"/start", "", http.StatusOK, &detail)
	if detail.Status != "in_progress" || len(detail.Learn) == 0 || len(detail.Checks) != detail.ChecksTotal {
		t.Fatalf("Golang after start = %+v, want in progress with content", detail)
	}
	s.do("PUT", sql+"/checks/1", `{"ticked": true}`, http.StatusOK, &detail)
	if detail.Status != "in_progress" || detail.ChecksDone != 1 || !detail.Checks[0].Ticked {
		t.Errorf("SQL after its first tick = %+v, want in progress with 1 tick", detail)
	}

	var apiErr apiError
	s.do("POST", golang+"/done", "", http.StatusConflict, &apiErr)
	if apiErr.Error.Code != "checks_open" {
		t.Errorf("done with open checks: code = %q, want checks_open", apiErr.Error.Code)
	}

	s.do("GET", golang, "", http.StatusOK, &detail)
	for n := 1; n <= detail.ChecksTotal; n++ {
		s.do("PUT", fmt.Sprintf("%s/checks/%d", golang, n), `{"ticked": true}`, http.StatusOK, nil)
	}
	var out struct {
		Module   module
		Progress progress
		Unlocked []module
		Next     []nextStep
		PathDone bool
	}
	s.do("POST", golang+"/done", "", http.StatusOK, &out)
	if out.Module.Skill.Name != "Golang" || out.Module.Status != "done" || out.PathDone {
		t.Errorf("outcome = %+v, want Golang done and the path not done", out)
	}
	if out.Module.Hours != 40 || out.Module.HoursLeft != 0 {
		t.Errorf("Golang when done = %d of %d hours left, want 0 of 40", out.Module.HoursLeft, out.Module.Hours)
	}
	wantNames(t, "opened up by Golang", names(out.Unlocked), "Redis", "REST API")
	if want := (progress{ModulesDone: 1, ModulesTotal: 10, ChecksDone: 5, ChecksTotal: 34}); out.Progress != want {
		t.Errorf("progress after Golang = %+v, want %+v", out.Progress, want)
	}
	if len(out.Next) != 3 || out.Next[0].Module.Skill.Name != "SQL" || out.Next[0].Because != "in_progress" {
		t.Errorf("next = %+v, want SQL (in progress) first, then the two unlocked modules", out.Next)
	}

	// 5. The path changes: preview a new goal, then apply it.
	var preview struct{ Change change }
	s.do("POST", user+"/profile/preview", s.profileBody("serverless-backend"), http.StatusOK, &preview)
	wantNames(t, "preview: new", names(preview.Change.Added), "MongoDB", "AWS", "AWS S3", "AWS Lambda")
	wantNames(t, "preview: out", names(preview.Change.Removed), "Linux", "SQL", "PostgreSQL", "Redis", "Docker", "Kubernetes")
	wantNames(t, "preview: stays", names(preview.Change.Kept), "Golang", "REST API", "JWT", "GitHub Actions")
	// MongoDB 12, REST API 15, JWT 5, AWS 20, GitHub Actions 6, AWS S3 5 and
	// AWS Lambda 8. Golang is done.
	if preview.Change.HoursLeft != 71 {
		t.Errorf("preview: %d hours left after the change, want 71", preview.Change.HoursLeft)
	}
	s.do("GET", user+"/path", "", http.StatusOK, &pv)
	if pv.Progress.ModulesTotal != 10 {
		t.Fatalf("the preview changed the path: %d modules, want 10", pv.Progress.ModulesTotal)
	}
	// Golang is done (40 hours) and SQL has 1 of its 4 checks (5 of 20 hours).
	if pv.HoursTotal != 161 || pv.HoursLeft != 116 {
		t.Errorf("the path has %d of %d hours left, want 116 of 161", pv.HoursLeft, pv.HoursTotal)
	}

	s.do("PUT", user+"/profile", s.profileBody("serverless-backend"), http.StatusOK, &saved)
	wantNames(t, "applied: new", names(saved.Change.Added), names(preview.Change.Added)...)
	s.do("GET", user+"/path", "", http.StatusOK, &pv)
	wantNames(t, "path after the goal change", names(pv.Modules),
		"Golang", "MongoDB", "REST API", "JWT", "AWS", "GitHub Actions", "AWS S3", "AWS Lambda")
	if pv.Modules[0].Status != "done" || pv.Modules[0].Stage.Name != "Foundations" {
		t.Errorf("Golang after the goal change = %+v, want done in Foundations", pv.Modules[0])
	}

	// A module can be removed by hand, and it is gone from the path.
	s.do("DELETE", fmt.Sprintf("%s/path/modules/%d", user, s.id("MongoDB")), "", http.StatusOK, &pv)
	if slices.Contains(names(pv.Modules), "MongoDB") {
		t.Errorf("MongoDB is still in the path after removing it: %v", names(pv.Modules))
	}

	// Another user sees none of this.
	s.do("GET", "/api/users/someone-else/path", "", http.StatusOK, &pv)
	if len(pv.Modules) != 0 {
		t.Errorf("another user has %d modules, want 0", len(pv.Modules))
	}
}

// The screens show a finished path in another way, so the path says itself
// when it is done.
func TestAFinishedPathSaysDone(t *testing.T) {
	s := newServer(t)
	const user = "/api/users/finisher"
	jwt := fmt.Sprintf("%s/path/modules/%d", user, s.id("JWT"))

	var pv path
	s.do("PUT", user+"/path", fmt.Sprintf(`{"skillIds": [%d]}`, s.id("JWT")), http.StatusOK, &pv)
	if pv.Done {
		t.Fatalf("a new path is done, want not done")
	}
	for n := 1; n <= pv.Modules[0].ChecksTotal; n++ {
		s.do("PUT", fmt.Sprintf("%s/checks/%d", jwt, n), `{"ticked": true}`, http.StatusOK, nil)
	}
	s.do("POST", jwt+"/done", "", http.StatusOK, nil)

	s.do("GET", user+"/path", "", http.StatusOK, &pv)
	if !pv.Done {
		t.Errorf("the path with its only module done is not done: %+v", pv)
	}

	// Unticking a check opens the module, and with it the path.
	s.do("PUT", jwt+"/checks/1", `{"ticked": false}`, http.StatusOK, nil)
	s.do("GET", user+"/path", "", http.StatusOK, &pv)
	if pv.Done {
		t.Errorf("the path is still done after a check was unticked")
	}
}

func TestErrors(t *testing.T) {
	s := newServer(t)
	const user = "/api/users/demo"
	s.do("PUT", user+"/profile", s.profileBody("go-backend-developer"), http.StatusOK, nil)
	s.do("PUT", user+"/path", fmt.Sprintf(`{"skillIds": [%d]}`, s.id("Golang")), http.StatusOK, nil)
	golang := fmt.Sprintf("%s/path/modules/%d", user, s.id("Golang"))
	docker := fmt.Sprintf("%s/path/modules/%d", user, s.id("Docker"))

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		status int
		code   string
	}{
		{"user id with a capital letter", "GET", "/api/users/Demo/profile", "", 400, "bad_request"},
		{"user id that is too long", "GET", "/api/users/" + strings.Repeat("a", 41) + "/path", "", 400, "bad_request"},
		{"body is not JSON", "PUT", user + "/profile", `{"experience": `, 400, "bad_request"},
		{"body is missing", "PUT", user + "/profile", "", 400, "bad_request"},
		{"body has a field the API does not know", "PUT", user + "/profile", `{"expereince": "typo"}`, 400, "bad_request"},
		{"body has two JSON values", "PUT", user + "/path", `{"skillIds": [1]} {"skillIds": [2]}`, 400, "bad_request"},
		{"body is null", "PUT", user + "/profile", `null`, 400, "bad_request"},
		{"tick with a null body", "PUT", golang + "/checks/1", `null`, 400, "bad_request"},
		{"body with a stray brace after it", "PUT", user + "/path", `{"skillIds": [1]}}`, 400, "bad_request"},
		{"body is too large", "PUT", user + "/profile", `{"experience": "` + strings.Repeat("x", 2<<20) + `"}`, 400, "bad_request"},
		{"skill id is not a number", "GET", user + "/path/modules/golang", "", 400, "bad_request"},
		{"check number is not a number", "PUT", golang + "/checks/one", `{"ticked": true}`, 400, "bad_request"},
		{"tick without saying ticked", "PUT", golang + "/checks/1", `{}`, 400, "bad_request"},
		{"skipped skill id is not a number", "GET", user + "/gap?skip=12,docker", "", 400, "bad_request"},

		{"profile with a skill that does not exist", "PUT", user + "/profile",
			`{"skills": [{"skillId": 9999, "level": "basic", "years": 1}]}`, 400, "invalid"},
		{"profile with an unknown level", "PUT", user + "/profile",
			fmt.Sprintf(`{"skills": [{"skillId": %d, "level": "wizard", "years": 1}]}`, s.id("Git")), 400, "invalid"},
		{"goal template that does not exist", "PUT", user + "/profile", `{"goal": {"template": "nope"}}`, 400, "invalid"},
		{"draft gap for a goal without skills", "POST", user + "/gap", `{"goal": {"kind": "role", "title": "My goal"}}`, 400, "invalid"},
		{"path without skills", "PUT", user + "/path", `{"skillIds": []}`, 400, "invalid"},
		{"add a skill that does not exist", "POST", user + "/path/modules", `{"skillId": 9999}`, 400, "invalid"},
		{"add a module with a source the caller may not use", "POST", user + "/path/modules",
			fmt.Sprintf(`{"skillId": %d, "source": "goal"}`, s.id("JWT")), 400, "invalid"},

		{"module that is not in the path", "GET", docker, "", 404, "not_found"},
		{"start a module that is not in the path", "POST", docker + "/start", "", 404, "not_found"},
		{"remove a module that is not in the path", "DELETE", docker, "", 404, "not_found"},
		{"check that does not exist", "PUT", golang + "/checks/99", `{"ticked": true}`, 404, "not_found"},
		{"route that does not exist", "GET", "/api/nope", "", 404, "not_found"},
		{"method the route does not have", "DELETE", "/api/health", "", 405, "method_not_allowed"},

		{"done with open checks", "POST", golang + "/done", "", 409, "checks_open"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got apiError
			server{t: t, h: s.h, g: s.g}.do(tt.method, tt.path, tt.body, tt.status, &got)
			if got.Error.Code != tt.code {
				t.Errorf("code = %q, want %q", got.Error.Code, tt.code)
			}
			if got.Error.Message == "" {
				t.Error("the error has no message")
			}
		})
	}

	// None of the failed calls changed what is saved.
	var pv path
	s.do("GET", user+"/path", "", http.StatusOK, &pv)
	if want := (progress{ModulesTotal: 1, ChecksTotal: pv.Progress.ChecksTotal}); pv.Progress != want {
		t.Errorf("progress after the failed calls = %+v, want %+v", pv.Progress, want)
	}
}

// TestAWrongMethodNamesTheRightOnes checks the Allow header: a path that
// exists says which methods it takes, and a path that does not exist has none.
func TestAWrongMethodNamesTheRightOnes(t *testing.T) {
	s := newServer(t)

	tests := []struct {
		name, method, path string
		status             int
		allow              string
	}{
		{"path with two methods", "PATCH", "/api/users/demo/profile", 405, "GET, PUT"},
		{"path with one method", "GET", "/api/users/demo/coach/suggestion", 405, "POST"},
		{"path that takes a link", "POST", "/api/users/demo/path/modules/1/checks/1/link", 405, "PUT, DELETE"},
		{"HEAD on a path without GET", "HEAD", "/api/users/demo/path/pace", 405, "PUT"},
		{"path that does not exist", "PATCH", "/api/nope", 404, ""},
		{"demo route when the demo is off", "GET", "/api/debug/coach/fail-next", 404, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := server{t: t, h: s.h, g: s.g}.send(tt.method, tt.path, "")
			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d\nbody: %s", rec.Code, tt.status, rec.Body)
			}
			if got := rec.Header().Get("Allow"); got != tt.allow {
				t.Errorf("Allow = %q, want %q", got, tt.allow)
			}
		})
	}
}

// TestCallsFromAnotherSiteAreRefused is the guard for a server without a
// login: a page of another site could make the learner's browser send a call
// that changes or deletes what is saved. A browser says where a request comes
// from, and the server refuses the changing ones from elsewhere.
func TestCallsFromAnotherSiteAreRefused(t *testing.T) {
	s := newServer(t)
	const user = "/api/users/demo"
	profileBody := s.profileBody("go-backend-developer")
	s.do("PUT", user+"/profile", profileBody, http.StatusOK, nil)
	pathBody := fmt.Sprintf(`{"skillIds": [%d]}`, s.id("Golang"))

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		header string // what the browser adds
		value  string
		status int
	}{
		{"a page of another site", "PUT", user + "/path", pathBody, "Sec-Fetch-Site", "cross-site", 403},
		{"a page of another site, in a browser that only names the origin", "PUT", user + "/path", pathBody, "Origin", "https://other.example", 403},
		{"another site starts the learner over", "DELETE", user, "", "Sec-Fetch-Site", "cross-site", 403},
		// Reading changes nothing, and a browser does not show the answer to
		// a page of another site.
		{"another site reads", "GET", user + "/profile", "", "Sec-Fetch-Site", "cross-site", 200},
		{"a page of this server", "PUT", user + "/profile", profileBody, "Sec-Fetch-Site", "same-origin", 200},
		{"a page of this server, named by its origin", "PUT", user + "/profile", profileBody, "Origin", "http://example.com", 200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := server{t: t, h: s.h, g: s.g}.sendWith(tt.method, tt.path, tt.body, tt.header, tt.value)
			if rec.Code != tt.status {
				t.Fatalf("%s %s = %d, want %d\nbody: %s", tt.method, tt.path, rec.Code, tt.status, rec.Body)
			}
			if tt.status != http.StatusForbidden {
				return
			}
			var got apiError
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("the answer is not a JSON error: %v\nbody: %s", err, rec.Body)
			}
			if got.Error.Code != "cross_origin" || got.Error.Message == "" {
				t.Errorf("error = %+v, want the code cross_origin and a message", got.Error)
			}
		})
	}

	// The refused calls changed nothing: the profile is there, and no path.
	var p profile
	s.do("GET", user+"/profile", "", http.StatusOK, &p)
	if p.Goal == nil {
		t.Error("the profile has no goal after a refused DELETE, want it untouched")
	}
	var pv path
	s.do("GET", user+"/path", "", http.StatusOK, &pv)
	if pv.Progress.ModulesTotal != 0 {
		t.Errorf("the path has %d modules after a refused PUT, want none", pv.Progress.ModulesTotal)
	}
}

func TestGoalInTheLearnersOwnWords(t *testing.T) {
	s := newServer(t)
	body := fmt.Sprintf(`{"goal": {"kind": "project", "title": "A small shop API", "skillIds": [%d, %d]}}`,
		s.id("Golang"), s.id("PostgreSQL"))

	var saved struct{ Profile profile }
	s.do("PUT", "/api/users/demo/profile", body, http.StatusOK, &saved)
	goal := saved.Profile.Goal
	if goal == nil || goal.Kind != "project" || goal.Title != "A small shop API" || goal.Template != "" || len(goal.Skills) != 2 {
		t.Fatalf("saved goal = %+v, want the project with 2 skills and no template", goal)
	}

	var g gap
	s.do("GET", "/api/users/demo/gap", "", http.StatusOK, &g)
	var missing []string
	for _, m := range g.Missing {
		missing = append(missing, m.Skill.Name)
	}
	wantNames(t, "gap", missing, "Golang", "SQL", "PostgreSQL")
}

// TestEmptyListsAreNotNull checks the raw JSON: a screen can loop over a
// list without testing for null first.
func TestEmptyListsAreNotNull(t *testing.T) {
	s := newServer(t)
	tests := []struct {
		path string
		want []string
	}{
		{"/api/users/new/path", []string{`"modules":[]`, `"next":[]`, `"done":false`, `"hoursTotal":0`, `"hoursLeft":0`}},
		{"/api/users/new/gap", []string{`"missing":[]`, `"have":[]`, `"hours":0`}},
		{"/api/users/new/profile", []string{`"skills":[]`, `"goal":null`}},
		{"/api/skills?q=no-such-skill", []string{`"skills":[]`}},
	}
	for _, tt := range tests {
		body := s.send("GET", tt.path, "").Body.String()
		for _, want := range tt.want {
			if !strings.Contains(body, want) {
				t.Errorf("GET %s: the answer has no %s\nbody: %s", tt.path, want, body)
			}
		}
	}
}

// brokenStore is a store that always fails.
type brokenStore struct{ err error }

func (b brokenStore) Learner(context.Context, string) (learning.Learner, error) {
	return learning.Learner{}, b.err
}

func (b brokenStore) Update(context.Context, string, func(*learning.Learner) error) error {
	return b.err
}

func TestAServerErrorKeepsItsDetailsInTheLog(t *testing.T) {
	var logs bytes.Buffer
	failure := errors.New("the disk is full at a private place")
	s := newServerWith(t, setup{store: brokenStore{failure}, log: slog.New(slog.NewTextHandler(&logs, nil))})

	for _, call := range []struct{ method, path, body string }{
		{"GET", "/api/users/demo/profile", ""},
		{"PUT", "/api/users/demo/profile", `{}`},
		{"GET", "/api/users/demo/path", ""},
	} {
		logs.Reset()
		rec := s.send(call.method, call.path, call.body)
		if rec.Code != http.StatusInternalServerError {
			t.Errorf("%s %s = %d, want 500", call.method, call.path, rec.Code)
		}
		if body := rec.Body.String(); !strings.Contains(body, `"code":"internal"`) || strings.Contains(body, "private place") {
			t.Errorf("%s %s: the answer should say internal and hide the details: %s", call.method, call.path, body)
		}
		if !strings.Contains(logs.String(), "private place") {
			t.Errorf("%s %s: the log does not hold the details: %s", call.method, call.path, &logs)
		}
	}
}

// TestStartOver checks that DELETE on a user forgets the profile, the path
// and the progress: the user then gets the same answers as one that was
// never seen. The test runs on the real SQLite store.
func TestStartOver(t *testing.T) {
	s := newServer(t)
	const user, nobody = "/api/users/demo", "/api/users/nobody"
	s.withPath(user)
	s.do("PUT", fmt.Sprintf("%s/path/modules/%d/checks/1", user, s.id("Golang")), `{"ticked": true}`, http.StatusOK, nil)

	rec := s.send("DELETE", user, "")
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("DELETE = %d %q, want 204 with no body", rec.Code, rec.Body.String())
	}
	for _, page := range []string{"/profile", "/path", "/gap"} {
		got, want := s.send("GET", user+page, ""), s.send("GET", nobody+page, "")
		if got.Code != want.Code || got.Body.String() != want.Body.String() {
			t.Errorf("GET %s after starting over = %d %s, want what a new user gets: %d %s",
				page, got.Code, got.Body.String(), want.Code, want.Body.String())
		}
	}

	// Starting over twice, or as a user that was never seen, is fine too.
	for _, who := range []string{user, "/api/users/never-seen"} {
		if rec := s.send("DELETE", who, ""); rec.Code != http.StatusNoContent {
			t.Errorf("DELETE %s = %d %s, want 204", who, rec.Code, rec.Body.String())
		}
	}

	// The setup works again after it.
	s.withPath(user)
}
