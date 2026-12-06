package httpapi_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
)

// TestProofLinks follows the links of one learner through the API: a link on
// a check, the list of them on the path, and what Go refuses.
func TestProofLinks(t *testing.T) {
	s := newServer(t)
	const user = "/api/users/demo"
	s.withPath(user)
	golang := fmt.Sprintf("%s/path/modules/%d", user, s.id("Golang"))
	docker := fmt.Sprintf("%s/path/modules/%d", user, s.id("Docker"))

	// linkOf returns the link of one check of a module, or "" for none.
	linkOf := func(d moduleDetail, check int) string {
		t.Helper()
		if link := d.Checks[check-1].Link; link != nil {
			return *link
		}
		return ""
	}

	// Without links every check says "link": null and the path has an empty
	// list, not null.
	var detail moduleDetail
	s.do("GET", golang, "", http.StatusOK, &detail)
	for _, check := range detail.Checks {
		if check.Link != nil {
			t.Errorf("check %d of a new module has the link %q, want none", check.Number, *check.Link)
		}
	}
	if body := s.send("GET", golang, "").Body.String(); strings.Count(body, `"link":null`) != len(detail.Checks) {
		t.Errorf("a module without links does not say \"link\": null on each of its %d checks: %s", len(detail.Checks), body)
	}
	if body := s.send("GET", user+"/path", "").Body.String(); !strings.Contains(body, `"proof":[]`) {
		t.Errorf("a path without links does not say \"proof\": []: %s", body)
	}

	// A link goes on a check that is not ticked. The answer is the module,
	// and nothing else about it changed.
	s.do("PUT", golang+"/checks/2/link", `{"url": "  https://example.com/tool "}`, http.StatusOK, &detail)
	if got := linkOf(detail, 2); got != "https://example.com/tool" {
		t.Fatalf("the link of check 2 = %q, want the saved link without the spaces around it", got)
	}
	if detail.Skill.Name != "Golang" || detail.Status != "not_started" || detail.ChecksDone != 0 || detail.Checks[1].Ticked {
		t.Errorf("after a link: %s is %s with %d checks ticked, want Golang untouched", detail.Skill.Name, detail.Status, detail.ChecksDone)
	}

	// The path lists the links in path order, each with its module and the
	// words of its check.
	s.do("PUT", docker+"/checks/1/link", `{"url": "https://example.com/image"}`, http.StatusOK, nil)
	s.do("PUT", golang+"/checks/1/link", `{"url": "https://example.com/tour"}`, http.StatusOK, nil)
	var pv path
	s.do("GET", user+"/path", "", http.StatusOK, &pv)
	want := []proof{
		{ModuleID: s.id("Golang"), ModuleName: "Golang", Check: 1, Text: detail.Checks[0].Text, URL: "https://example.com/tour"},
		{ModuleID: s.id("Golang"), ModuleName: "Golang", Check: 2, Text: detail.Checks[1].Text, URL: "https://example.com/tool"},
		{ModuleID: s.id("Docker"), ModuleName: "Docker", Check: 1, URL: "https://example.com/image"},
	}
	if len(pv.Proof) != len(want) {
		t.Fatalf("the path has the proof %+v, want %d links", pv.Proof, len(want))
	}
	for i, w := range want {
		got := pv.Proof[i]
		if w.Text == "" {
			w.Text = got.Text // the words of the Docker check are not known here
		}
		if got != w || got.Text == "" {
			t.Errorf("proof %d = %+v, want %+v with the words of the check", i, got, w)
		}
	}

	// A new link replaces the old one. Ticking and unticking keep it.
	s.do("PUT", golang+"/checks/2/link", `{"url": "https://example.org/better"}`, http.StatusOK, nil)
	s.do("PUT", golang+"/checks/2", `{"ticked": true}`, http.StatusOK, nil)
	s.do("PUT", golang+"/checks/2", `{"ticked": false}`, http.StatusOK, &detail)
	if got := linkOf(detail, 2); got != "https://example.org/better" {
		t.Errorf("after a new link, a tick and an untick the link is %q, want the new link", got)
	}

	// What Go refuses, and why. A screen explains the reasons it knows.
	long := "https://example.com/" + strings.Repeat("a", learning.MaxLinkLen)
	for _, tt := range []struct{ name, body, code, reason string }{
		{"an empty link", `{"url": ""}`, "bad_link", "empty"},
		{"only spaces", `{"url": "   "}`, "bad_link", "empty"},
		{"no http", `{"url": "example.com/tool"}`, "bad_link", "not_web"},
		{"a script", `{"url": "javascript:alert(1)"}`, "bad_link", "not_web"},
		{"too long", `{"url": "` + long + `"}`, "bad_link", "too_long"},
		{"a space inside", `{"url": "https://example.com/my work"}`, "bad_link", ""},
		{"a password", `{"url": "https://you:hunter2@example.com/"}`, "bad_link", ""},
		{"a host without a dot", `{"url": "http://localhost:8080/"}`, "bad_link", ""},
		{"a number", `{"url": 7}`, "bad_request", ""},
		{"null", `{"url": null}`, "bad_request", ""},
		{"no field", `{}`, "bad_request", ""},
		{"an unknown field", `{"url": "https://example.com", "title": "My tool"}`, "bad_request", ""},
		{"no body", ``, "bad_request", ""},
	} {
		rec := s.send("PUT", golang+"/checks/2/link", tt.body)
		var e apiError
		s.do("PUT", golang+"/checks/2/link", tt.body, http.StatusBadRequest, &e)
		if e.Error.Code != tt.code || e.Error.Reason != tt.reason || e.Error.Message == "" {
			t.Errorf("%s: error = %+v, want the code %q and the reason %q with a message", tt.name, e.Error, tt.code, tt.reason)
		}
		// An error without a reason has no "reason" field at all.
		if hasField := strings.Contains(rec.Body.String(), `"reason"`); hasField != (tt.reason != "") {
			t.Errorf("%s: the answer has a \"reason\" field = %v: %s", tt.name, hasField, rec.Body)
		}
		// The address is the learner's. An error does not repeat it, so it
		// does not end up in a log either.
		if strings.Contains(rec.Body.String(), "hunter2") {
			t.Errorf("%s: the error repeats the link: %s", tt.name, rec.Body)
		}
	}
	for _, tt := range []struct {
		name, method, path, body string
		status                   int
		code                     string
	}{
		{"a check the module does not have", "PUT", golang + "/checks/99/link", `{"url": "https://example.com"}`, http.StatusNotFound, "not_found"},
		{"check 0", "DELETE", golang + "/checks/0/link", ``, http.StatusNotFound, "not_found"},
		{"a check that is not a number", "PUT", golang + "/checks/two/link", `{"url": "https://example.com"}`, http.StatusBadRequest, "bad_request"},
		{"a module that is not in the path", "PUT", fmt.Sprintf("%s/path/modules/%d/checks/1/link", user, s.id("Vue.js")), `{"url": "https://example.com"}`, http.StatusNotFound, "not_found"},
		{"reading a link on its own", "GET", golang + "/checks/2/link", ``, http.StatusMethodNotAllowed, "method_not_allowed"},
	} {
		var e apiError
		s.do(tt.method, tt.path, tt.body, tt.status, &e)
		if e.Error.Code != tt.code {
			t.Errorf("%s: code = %q, want %q", tt.name, e.Error.Code, tt.code)
		}
	}
	s.do("GET", golang, "", http.StatusOK, &detail)
	if got := linkOf(detail, 2); got != "https://example.org/better" {
		t.Errorf("after refused links the link is %q, want the old one", got)
	}

	// A browser on another site cannot put a link on a check.
	rec := s.sendWith("PUT", golang+"/checks/3/link", `{"url": "https://example.com"}`, "Sec-Fetch-Site", "cross-site")
	if rec.Code != http.StatusForbidden {
		t.Errorf("a link from a page of another site = %d, want 403", rec.Code)
	}

	// A module that is removed and added again brings its links back.
	s.do("DELETE", docker, "", http.StatusOK, &pv)
	if len(pv.Proof) != 2 {
		t.Errorf("without Docker the path has %d links, want the 2 of Golang", len(pv.Proof))
	}
	s.do("POST", user+"/path/modules", fmt.Sprintf(`{"skillId": %d}`, s.id("Docker")), http.StatusOK, &pv)
	if len(pv.Proof) != 3 || pv.Proof[2].URL != "https://example.com/image" {
		t.Errorf("after Docker came back the proof is %+v, want its link back", pv.Proof)
	}

	// Taking a link away answers with the module. Doing it again is fine.
	for range 2 {
		s.do("DELETE", golang+"/checks/2/link", "", http.StatusOK, &detail)
		if got := linkOf(detail, 2); got != "" || linkOf(detail, 1) != "https://example.com/tour" {
			t.Errorf("after taking the link of check 2 away: check 2 has %q and check 1 has %q, want none and the tour", got, linkOf(detail, 1))
		}
	}

	// Starting over forgets the links with everything else.
	s.do("DELETE", user, "", http.StatusNoContent, nil)
	s.withPath(user)
	s.do("GET", user+"/path", "", http.StatusOK, &pv)
	if len(pv.Proof) != 0 {
		t.Errorf("after starting over the proof is %+v, want none", pv.Proof)
	}
}

// TestTheCoachNeverSeesALink asks the coach for everything it can do, about
// a module with a link. No prompt and no web search holds the address.
func TestTheCoachNeverSeesALink(t *testing.T) {
	model := &fakeModel{}
	s := newServerWith(t, setup{model: model})
	const user = "/api/users/demo"
	s.withPath(user)
	golang := fmt.Sprintf("%s/path/modules/%d", user, s.id("Golang"))

	const link = "https://private.example.com/my-unfinished-work"
	s.do("PUT", golang+"/checks/1/link", `{"url": "`+link+`"}`, http.StatusOK, nil)
	s.do("PUT", golang+"/checks/1", `{"ticked": true}`, http.StatusOK, nil)

	s.do("POST", golang+"/explain", "", http.StatusOK, nil)
	s.do("POST", golang+"/resources", "", http.StatusOK, nil)
	s.do("POST", user+"/coach/suggestion", "", http.StatusOK, nil)

	asked := append(model.prompts, model.searches...)
	if len(model.prompts) < 3 || len(model.searches) < 1 {
		t.Fatalf("the model got %d prompts and %d searches, want every coach call to reach it", len(model.prompts), len(model.searches))
	}
	for _, prompt := range asked {
		if strings.Contains(prompt, "private.example.com") {
			t.Errorf("a prompt holds the learner's link:\n%s", prompt)
		}
	}
}
