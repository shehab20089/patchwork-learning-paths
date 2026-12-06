package httpapi_test

import (
	"fmt"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// download asks for the file of a learner's path. It is the one answer of
// the API that is not JSON, so it does not go through send.
func (s server) download(user string) *httptest.ResponseRecorder {
	s.t.Helper()
	rec := httptest.NewRecorder()
	s.h.ServeHTTP(rec, httptest.NewRequest("GET", user+"/path/export", nil))
	return rec
}

// TestExportPath downloads the path of the demo learner as a file. The
// server's clock stands still on Sunday 6 December 2026.
func TestExportPath(t *testing.T) {
	today := time.Date(2026, time.December, 6, 21, 15, 0, 0, time.UTC)
	s := newServerWith(t, setup{now: func() time.Time { return today }})
	const user = "/api/users/demo"

	// Without a path there is no file: not for a new user and not for one
	// with only a profile.
	var e apiError
	s.do("GET", user+"/path/export", "", http.StatusNotFound, &e)
	if e.Error.Code != "no_path" || e.Error.Message == "" {
		t.Errorf("the file of a new user: error = %+v, want the code no_path with a message", e.Error)
	}
	s.do("PUT", user+"/profile", s.profileBody("go-backend-developer"), http.StatusOK, nil)
	s.do("GET", user+"/path/export", "", http.StatusNotFound, &e)
	if e.Error.Code != "no_path" {
		t.Errorf("the file of a user without a path: code = %q, want no_path", e.Error.Code)
	}

	// A path with some work on it: Golang done with a link, SQL started.
	s.withPath(user)
	golang := fmt.Sprintf("%s/path/modules/%d", user, s.id("Golang"))
	var detail moduleDetail
	s.do("GET", golang, "", http.StatusOK, &detail)
	for _, check := range detail.Checks {
		s.do("PUT", fmt.Sprintf("%s/checks/%d", golang, check.Number), `{"ticked": true}`, http.StatusOK, nil)
	}
	s.do("POST", golang+"/done", "", http.StatusOK, nil)
	s.do("PUT", golang+"/checks/2/link", `{"url": "https://example.com/you/file-tool"}`, http.StatusOK, nil)
	s.do("PUT", fmt.Sprintf("%s/path/modules/%d/checks/1", user, s.id("SQL")), `{"ticked": true}`, http.StatusOK, nil)
	s.do("PUT", user+"/path/pace", `{"hoursPerWeek": 6}`, http.StatusOK, nil)
	var pv path
	s.do("GET", user+"/path", "", http.StatusOK, &pv)

	rec := s.download(user)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET the file = %d, want 200\nbody: %s", rec.Code, rec.Body)
	}

	// The headers make a browser save the answer as a Markdown file with a
	// name that says what it is and when it was made.
	if got := rec.Header().Get("Content-Type"); got != "text/markdown; charset=utf-8" {
		t.Errorf("Content-Type = %q, want Markdown in UTF-8", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
	kind, params, err := mime.ParseMediaType(rec.Header().Get("Content-Disposition"))
	if err != nil || kind != "attachment" || params["filename"] != "my-path-go-backend-developer-2026-12-06.md" {
		t.Errorf("Content-Disposition = %q (%v), want an attachment named my-path-go-backend-developer-2026-12-06.md",
			rec.Header().Get("Content-Disposition"), err)
	}

	// The file has the numbers of the path: the same ones GET .../path gives.
	body := rec.Body.String()
	pr := pv.Progress
	for _, want := range []string{
		"# My path toward Go backend developer\n\nA role. Saved on 6 December 2026.\n",
		fmt.Sprintf("- %d of %d modules done, %d of %d checks ticked\n", pr.ModulesDone, pr.ModulesTotal, pr.ChecksDone, pr.ChecksTotal),
		fmt.Sprintf("- About %d hours to go, of about %d\n", pv.HoursLeft, pv.HoursTotal),
		fmt.Sprintf("- At 6 hours a week you could finish in about %d weeks, around ", pv.Pace.Weeks),
		"## Stage 1: Foundations\n\n### 1. Golang (Done)\n\nAbout 40 hours\n\n- [x] " + detail.Checks[0].Text + "\n",
		"- [x] " + detail.Checks[1].Text + "\n  - Proof: https://example.com/you/file-tool\n",
		"(In progress)\n",
		"(Ready next)\n",
		"(Later)\n",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the file does not have %q:\n%s", want, body)
		}
	}
	if pr.ModulesDone != 1 || pv.HoursLeft >= pv.HoursTotal {
		t.Errorf("the path has %d modules done and %d of %d hours left, want one done module and fewer hours left", pr.ModulesDone, pv.HoursLeft, pv.HoursTotal)
	}

	// Every module of the path has a heading, in path order, and every check
	// has a line.
	at := 0
	for i, m := range pv.Modules {
		heading := fmt.Sprintf("\n### %d. %s (", i+1, m.Skill.Name)
		next := strings.Index(body[at:], heading)
		if next < 0 {
			t.Fatalf("the heading %q is missing after the one before it:\n%s", heading, body)
		}
		at += next
	}
	if got := strings.Count(body, "\n- [x] ") + strings.Count(body, "\n- [ ] "); got != pr.ChecksTotal {
		t.Errorf("the file has %d checks, want all %d", got, pr.ChecksTotal)
	}
	if got := strings.Count(body, "\n- [x] "); got != pr.ChecksDone {
		t.Errorf("the file has %d ticked checks, want %d", got, pr.ChecksDone)
	}

	// Downloading changes nothing.
	var after path
	s.do("GET", user+"/path", "", http.StatusOK, &after)
	if after.Progress != pv.Progress || after.HoursLeft != pv.HoursLeft || len(after.Proof) != 1 {
		t.Errorf("after the download the path is %+v with %d hours left, want it unchanged", after.Progress, after.HoursLeft)
	}

	// A bad user id is refused like everywhere else.
	s.do("GET", "/api/users/Not_A_User/path/export", "", http.StatusBadRequest, &e)
	if e.Error.Code != "bad_request" {
		t.Errorf("a bad user id: code = %q, want bad_request", e.Error.Code)
	}

	// Starting over leaves nothing to download.
	s.do("DELETE", user, "", http.StatusNoContent, nil)
	if rec := s.download(user); rec.Code != http.StatusNotFound {
		t.Errorf("the file after starting over = %d, want 404", rec.Code)
	}
}

// TestExportNamesTheFileSafely gives the path a goal in the learner's own
// words. Whatever the title holds, the name of the file stays plain and the
// title is one line of the file.
func TestExportNamesTheFileSafely(t *testing.T) {
	today := time.Date(2027, time.January, 2, 8, 0, 0, 0, time.UTC)
	s := newServerWith(t, setup{now: func() time.Time { return today }})
	const user = "/api/users/demo"

	profile := fmt.Sprintf(`{
		"experience": "",
		"skills": [],
		"goal": {"kind": "project", "title": "A \"shop\"; for\r\nmy/team: C# & Go", "skillIds": [%d]}
	}`, s.id("Golang"))
	s.do("PUT", user+"/profile", profile, http.StatusOK, nil)
	s.do("PUT", user+"/path", fmt.Sprintf(`{"skillIds": [%d]}`, s.id("Golang")), http.StatusOK, nil)

	rec := s.download(user)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET the file = %d, want 200\nbody: %s", rec.Code, rec.Body)
	}
	disposition := rec.Header().Get("Content-Disposition")
	_, params, err := mime.ParseMediaType(disposition)
	if err != nil || params["filename"] != "my-path-a-shop-for-my-team-c-go-2027-01-02.md" {
		t.Errorf("Content-Disposition = %q (%v), want the name my-path-a-shop-for-my-team-c-go-2027-01-02.md", disposition, err)
	}
	if strings.ContainsAny(disposition, "\r\n\"/\\") {
		t.Errorf("Content-Disposition = %q, want no quote, slash or line break from the title", disposition)
	}
	if want := "# My path toward A \"shop\"; for my/team: C# & Go\n\nA project. Saved on 2 January 2027.\n"; !strings.HasPrefix(rec.Body.String(), want) {
		t.Errorf("the file starts with:\n%.120s\nwant:\n%s", rec.Body, want)
	}
}
