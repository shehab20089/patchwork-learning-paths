package httpapi_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// TestPace follows the hours a week of one learner through the API. The
// server's clock stands still on Monday 7 December 2026, so the test knows
// the day each pace ends on.
func TestPace(t *testing.T) {
	today := time.Date(2026, time.December, 7, 9, 0, 0, 0, time.UTC)
	s := newServerWith(t, setup{now: func() time.Time { return today }})
	const user = "/api/users/demo"
	s.withPath(user)

	// A new path has no pace.
	var pv path
	s.do("GET", user+"/path", "", http.StatusOK, &pv)
	if pv.Pace != nil || pv.HoursLeft != 176 {
		t.Fatalf("a new path has pace %+v and %d hours left, want no pace and 176 hours", pv.Pace, pv.HoursLeft)
	}
	if body := s.send("GET", user+"/path", "").Body.String(); !strings.Contains(body, `"pace":null`) {
		t.Errorf("a path without a pace does not say \"pace\": null: %s", body)
	}

	// 176 hours at 6 a week are 29 weeks and a bit: 30 weeks, which end on
	// Monday 5 July 2027. The answer is the whole path.
	s.do("PUT", user+"/path/pace", `{"hoursPerWeek": 6}`, http.StatusOK, &pv)
	if pv.Pace == nil || *pv.Pace != (pace{HoursPerWeek: 6, Weeks: 30, FinishBy: "2027-07-05"}) {
		t.Fatalf("pace = %+v, want 6 hours a week, 30 weeks, until 2027-07-05", pv.Pace)
	}
	if len(pv.Modules) != 10 || pv.HoursLeft != 176 {
		t.Errorf("the answer has %d modules and %d hours left, want the path: 10 and 176", len(pv.Modules), pv.HoursLeft)
	}

	// The pace is worked out again with every answer: a ticked check leaves
	// fewer hours, and fewer hours end sooner.
	s.do("PUT", fmt.Sprintf("%s/path/modules/%d/checks/1", user, s.id("Golang")), `{"ticked": true}`, http.StatusOK, nil)
	s.do("PUT", fmt.Sprintf("%s/path/modules/%d/checks/2", user, s.id("Golang")), `{"ticked": true}`, http.StatusOK, nil)
	s.do("GET", user+"/path", "", http.StatusOK, &pv)
	if pv.HoursLeft >= 176 {
		t.Fatalf("two ticked checks leave %d hours, want fewer than 176", pv.HoursLeft)
	}
	wantWeeks := (pv.HoursLeft + 5) / 6
	wantDay := today.AddDate(0, 0, 7*wantWeeks).Format(time.DateOnly)
	if pv.Pace == nil || pv.Pace.Weeks != wantWeeks || pv.Pace.FinishBy != wantDay || wantWeeks >= 30 {
		t.Errorf("with %d hours left the pace is %+v, want %d weeks until %s", pv.HoursLeft, pv.Pace, wantWeeks, wantDay)
	}

	// A new pace replaces the old one.
	s.do("PUT", user+"/path/pace", `{"hoursPerWeek": 80}`, http.StatusOK, &pv)
	if pv.Pace == nil || pv.Pace.HoursPerWeek != 80 || pv.Pace.Weeks != (pv.HoursLeft+79)/80 {
		t.Errorf("pace = %+v with %d hours left, want 80 hours a week", pv.Pace, pv.HoursLeft)
	}

	// The pace is not part of the profile: a new goal keeps it.
	s.do("PUT", user+"/profile", s.profileBody("devops-engineer"), http.StatusOK, nil)
	s.do("GET", user+"/path", "", http.StatusOK, &pv)
	if pv.Pace == nil || pv.Pace.HoursPerWeek != 80 {
		t.Errorf("after a new goal the pace is %+v, want 80 hours a week", pv.Pace)
	}

	// What Go refuses, and why. A refused pace changes nothing.
	for _, tt := range []struct{ name, body, code string }{
		{"more hours than a week of study has", `{"hoursPerWeek": 81}`, "invalid"},
		{"fewer than none", `{"hoursPerWeek": -1}`, "invalid"},
		{"half hours", `{"hoursPerWeek": 2.5}`, "bad_request"},
		{"words", `{"hoursPerWeek": "six"}`, "bad_request"},
		{"null", `{"hoursPerWeek": null}`, "bad_request"},
		{"no field", `{}`, "bad_request"},
		{"an unknown field", `{"hoursPerWeek": 6, "days": 3}`, "bad_request"},
		{"no body", ``, "bad_request"},
	} {
		var e apiError
		s.do("PUT", user+"/path/pace", tt.body, http.StatusBadRequest, &e)
		if e.Error.Code != tt.code || e.Error.Message == "" {
			t.Errorf("%s: error = %+v, want code %q with a message", tt.name, e.Error, tt.code)
		}
	}
	s.do("GET", user+"/path", "", http.StatusOK, &pv)
	if pv.Pace == nil || pv.Pace.HoursPerWeek != 80 {
		t.Errorf("after refused paces the pace is %+v, want the old 80 hours a week", pv.Pace)
	}

	// Zero takes the pace away.
	s.do("PUT", user+"/path/pace", `{"hoursPerWeek": 0}`, http.StatusOK, &pv)
	if pv.Pace != nil || len(pv.Modules) == 0 {
		t.Errorf("after taking the pace away: pace %+v and %d modules, want no pace and the path", pv.Pace, len(pv.Modules))
	}

	// Starting over forgets the pace with everything else.
	s.do("PUT", user+"/path/pace", `{"hoursPerWeek": 10}`, http.StatusOK, nil)
	s.do("DELETE", user, "", http.StatusNoContent, nil)
	s.do("GET", user+"/path", "", http.StatusOK, &pv)
	if pv.Pace != nil {
		t.Errorf("after starting over the pace is %+v, want none", pv.Pace)
	}
}

// TestPaceUsesTheRealClock runs without a clock for the test: the day a pace
// ends on is then counted from today.
func TestPaceUsesTheRealClock(t *testing.T) {
	s := newServer(t)
	const user = "/api/users/demo"
	s.withPath(user)

	before := time.Now()
	var pv path
	s.do("PUT", user+"/path/pace", `{"hoursPerWeek": 8}`, http.StatusOK, &pv)
	after := time.Now()

	// 176 hours at 8 a week are 22 weeks. The day is between the two clock
	// readings, in case the test runs over midnight.
	if pv.Pace == nil || pv.Pace.Weeks != 22 {
		t.Fatalf("pace = %+v, want 22 weeks", pv.Pace)
	}
	first := before.AddDate(0, 0, 7*22).Format(time.DateOnly)
	last := after.AddDate(0, 0, 7*22).Format(time.DateOnly)
	if got := pv.Pace.FinishBy; got != first && got != last {
		t.Errorf("finishBy = %s, want %s (22 weeks from today)", got, first)
	}
}

func TestCompareGoals(t *testing.T) {
	s := newServer(t)
	type fit struct {
		Template      string
		Hours         int
		Missing, Have int
		Closest       bool
	}
	compare := func(body string) []fit {
		t.Helper()
		var got struct{ Goals []fit }
		s.do("POST", "/api/goal-templates/compare", body, http.StatusOK, &got)
		return got.Goals
	}

	// The kind of each ready-made goal, in the order of the catalog.
	var catalog struct {
		GoalTemplates []struct{ ID, Kind string }
	}
	s.do("GET", "/api/goal-templates", "", http.StatusOK, &catalog)

	// The front-end developer of the demo.
	frontEnd := fmt.Sprintf(`{"skillIds": [%d, %d, %d, %d, %d, %d]}`,
		s.id("JavaScript"), s.id("TypeScript"), s.id("React.js"), s.id("HTML"), s.id("CSS"), s.id("Git"))
	fits := compare(frontEnd)
	if len(fits) != len(catalog.GoalTemplates) {
		t.Fatalf("%d goals compared, want all %d of the catalog", len(fits), len(catalog.GoalTemplates))
	}

	// The numbers are the ones the gap analysis gives for the same profile.
	const user = "/api/users/demo"
	s.do("PUT", user+"/profile", s.profileBody("go-backend-developer"), http.StatusOK, nil)
	var g gap
	s.do("GET", user+"/gap", "", http.StatusOK, &g)
	want := fit{Template: "go-backend-developer", Hours: g.Hours, Missing: len(g.Missing), Have: len(g.Have)}
	if fits[0] != want || want.Hours != 176 || want.Missing != 10 {
		t.Errorf("the first goal = %+v, want what the gap says: %+v (176 hours, 10 skills)", fits[0], want)
	}

	// The goals keep the order of the catalog. Of each kind, one goal is the
	// closest: the one with the fewest hours.
	fewest := make(map[string]int)
	closest := make(map[string][]fit)
	for i, f := range fits {
		tpl := catalog.GoalTemplates[i]
		if f.Template != tpl.ID {
			t.Fatalf("goal %d = %s, want %s: the order of the catalog", i, f.Template, tpl.ID)
		}
		if hours, seen := fewest[tpl.Kind]; !seen || f.Hours < hours {
			fewest[tpl.Kind] = f.Hours
		}
		if f.Closest {
			closest[tpl.Kind] = append(closest[tpl.Kind], f)
		}
	}
	if len(fewest) != 3 {
		t.Errorf("the catalog has %d kinds of goal, want 3", len(fewest))
	}
	for kind, hours := range fewest {
		if got := closest[kind]; len(got) != 1 || got[0].Hours != hours {
			t.Errorf("kind %s: the closest goals are %+v, want one goal with %d hours", kind, got, hours)
		}
	}

	// A learner without skills gets every goal in full, with or without the
	// list in the body.
	for _, body := range []string{`{"skillIds": []}`, `{}`} {
		for _, f := range compare(body) {
			if f.Have != 0 || f.Hours == 0 || f.Missing == 0 {
				t.Errorf("%s: %+v, want a goal with everything still to learn", body, f)
			}
		}
	}

	// A learner who has more skills is never further from a goal.
	none := compare(`{}`)
	for i, f := range fits {
		if f.Hours > none[i].Hours {
			t.Errorf("%s takes %d hours with skills and %d without, want no more with skills", f.Template, f.Hours, none[i].Hours)
		}
	}

	// What Go refuses.
	for _, tt := range []struct{ name, body, code string }{
		{"a skill that is not in the skill graph", `{"skillIds": [999999]}`, "invalid"},
		{"words for a skill", `{"skillIds": ["Golang"]}`, "bad_request"},
		{"an unknown field", `{"skills": [1]}`, "bad_request"},
		{"no body", ``, "bad_request"},
	} {
		var e apiError
		s.do("POST", "/api/goal-templates/compare", tt.body, http.StatusBadRequest, &e)
		if e.Error.Code != tt.code || e.Error.Message == "" {
			t.Errorf("%s: error = %+v, want code %q with a message", tt.name, e.Error, tt.code)
		}
	}
}
