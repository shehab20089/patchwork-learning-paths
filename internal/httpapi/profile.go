package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/shehab20089/patchwork-learning-paths/internal/catalog"
	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// profileRequest is the body of the calls that take a profile. Skills are
// given by id.
type profileRequest struct {
	Experience string              `json:"experience"`
	Skills     []knownSkillRequest `json:"skills"`
	// Goal is a pointer so that a body without a goal, or with "goal": null,
	// means "no goal picked yet".
	Goal *goalRequest `json:"goal"`
}

type knownSkillRequest struct {
	SkillID skillgraph.ID  `json:"skillId"`
	Level   learning.Level `json:"level"`
	Years   int            `json:"years"`
}

// goalRequest is a goal in a request. A goal that gives only a template id
// is filled in from the catalog. A goal in the learner's own words gives the
// kind, the title and the skill ids.
type goalRequest struct {
	Kind     catalog.GoalKind `json:"kind"`
	Title    string           `json:"title"`
	Template string           `json:"template"`
	SkillIDs []skillgraph.ID  `json:"skillIds"`
}

// profile turns the body of a request into a profile. It does not check the
// rules: the learning service does that.
func (a *API) profile(req profileRequest) (learning.Profile, error) {
	p := learning.Profile{Experience: req.Experience}
	for _, k := range req.Skills {
		p.Skills = append(p.Skills, learning.KnownSkill{Skill: k.SkillID, Level: k.Level, Years: k.Years})
	}
	if g := req.Goal; g != nil {
		if g.Template != "" && g.Kind == "" && g.Title == "" && len(g.SkillIDs) == 0 {
			goal, err := a.service.GoalFromTemplate(g.Template)
			if err != nil {
				return learning.Profile{}, err
			}
			p.Goal = goal
		} else {
			p.Goal = learning.Goal{Kind: g.Kind, Title: g.Title, Template: g.Template, Skills: g.SkillIDs}
		}
	}
	return p, nil
}

// profileJSON is a saved profile. Skills come with their names.
type profileJSON struct {
	Experience string           `json:"experience"`
	Skills     []knownSkillJSON `json:"skills"`
	// Goal is null while the learner has not picked one.
	Goal *goalJSON `json:"goal"`
}

type knownSkillJSON struct {
	Skill skillJSON      `json:"skill"`
	Level learning.Level `json:"level"`
	Years int            `json:"years"`
}

type goalJSON struct {
	Kind     catalog.GoalKind `json:"kind"`
	Title    string           `json:"title"`
	Template string           `json:"template,omitempty"`
	Skills   []skillJSON      `json:"skills"`
}

func (a *API) toProfile(p learning.Profile) profileJSON {
	out := profileJSON{
		Experience: p.Experience,
		Skills: mapSlice(p.Skills, func(k learning.KnownSkill) knownSkillJSON {
			return knownSkillJSON{Skill: a.skillByID(k.Skill), Level: k.Level, Years: k.Years}
		}),
	}
	if g := p.Goal; !g.IsZero() {
		out.Goal = &goalJSON{Kind: g.Kind, Title: g.Title, Template: g.Template, Skills: mapSlice(g.Skills, a.skillByID)}
	}
	return out
}

// changeJSON says what a new profile does to a path.
type changeJSON struct {
	Added   []moduleJSON `json:"added"`
	Removed []moduleJSON `json:"removed"`
	Kept    []moduleJSON `json:"kept"`
	// HoursLeft is the estimate for what is still to learn after the change.
	HoursLeft int `json:"hoursLeft"`
}

func (a *API) toChange(c learning.Change) changeJSON {
	return changeJSON{
		Added:     mapSlice(c.Added, a.toModule),
		Removed:   mapSlice(c.Removed, a.toModule),
		Kept:      mapSlice(c.Kept, a.toModule),
		HoursLeft: c.HoursLeft,
	}
}

// getProfile answers GET /api/users/{user}/profile. A user that is not known
// yet has an empty profile.
func (a *API) getProfile(w http.ResponseWriter, r *http.Request) error {
	user, err := userOf(r)
	if err != nil {
		return err
	}
	p, err := a.service.Profile(r.Context(), user)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, a.toProfile(p))
}

// startOver answers DELETE /api/users/{user}. It forgets the profile, the
// path and the progress of the user, so the next visit begins at the setup.
// The answer is 204: done, and there is nothing to send back.
func (a *API) startOver(w http.ResponseWriter, r *http.Request) error {
	user, err := userOf(r)
	if err != nil {
		return err
	}
	if err := a.service.StartOver(r.Context(), user); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// profileOf reads the user id and the profile of a request.
func (a *API) profileOf(w http.ResponseWriter, r *http.Request) (string, learning.Profile, error) {
	user, err := userOf(r)
	if err != nil {
		return "", learning.Profile{}, err
	}
	req, err := decode[profileRequest](w, r)
	if err != nil {
		return "", learning.Profile{}, err
	}
	p, err := a.profile(req)
	if err != nil {
		return "", learning.Profile{}, err
	}
	return user, p, nil
}

// putProfile answers PUT /api/users/{user}/profile. It saves the profile
// and, if the user has a path, pieces the path again. The answer holds the
// saved profile and what changed in the path.
func (a *API) putProfile(w http.ResponseWriter, r *http.Request) error {
	user, p, err := a.profileOf(w, r)
	if err != nil {
		return err
	}
	change, err := a.service.SaveProfile(r.Context(), user, p)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, struct {
		Profile profileJSON `json:"profile"`
		Change  changeJSON  `json:"change"`
	}{a.toProfile(p), a.toChange(change)})
}

// previewProfile answers POST /api/users/{user}/profile/preview. It says
// what saving the profile would do to the path, and saves nothing.
func (a *API) previewProfile(w http.ResponseWriter, r *http.Request) error {
	user, p, err := a.profileOf(w, r)
	if err != nil {
		return err
	}
	change, err := a.service.PreviewProfile(r.Context(), user, p)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, struct {
		Change changeJSON `json:"change"`
	}{a.toChange(change)})
}

// gapJSON is the result of comparing a profile with its goal.
type gapJSON struct {
	Missing []missingSkillJSON `json:"missing"`
	Have    []skillJSON        `json:"have"`
	// Hours is the estimate for all missing skills together.
	Hours int `json:"hours"`
	// ListHours is the estimate without the skills the request skips. It is
	// the same as Hours when nothing is skipped.
	ListHours int `json:"listHours"`
}

type missingSkillJSON struct {
	Skill  skillJSON       `json:"skill"`
	Stage  stageJSON       `json:"stage"`
	Reason learning.Reason `json:"reason"`
	// For is the goal skill that builds on this one, when the reason is
	// "parent".
	For *skillJSON `json:"for,omitempty"`
	Why string     `json:"why"`
	// Hours is the estimate for learning this skill.
	Hours int `json:"hours"`
}

// toGap turns a gap into JSON. skip lists the missing skills the learner
// left out of the list.
func (a *API) toGap(g learning.Gap, skip []skillgraph.ID) gapJSON {
	return gapJSON{
		Missing: mapSlice(g.Missing, func(m learning.MissingSkill) missingSkillJSON {
			out := missingSkillJSON{Skill: toSkill(m.Skill), Stage: a.stage(m.Stage), Reason: m.Reason, Why: m.Why(), Hours: m.Hours}
			if m.Reason == learning.ReasonParent {
				goalSkill := toSkill(m.For)
				out.For = &goalSkill
			}
			return out
		}),
		Have:      mapSlice(g.Have, toSkill),
		Hours:     g.Hours,
		ListHours: g.HoursWithout(skip),
	}
}

// skipOf reads the optional query "skip": the ids of the missing skills the
// learner left out, separated by commas.
func skipOf(r *http.Request) ([]skillgraph.ID, error) {
	raw := r.URL.Query().Get("skip")
	if raw == "" {
		return nil, nil
	}
	var skip []skillgraph.ID
	for part := range strings.SplitSeq(raw, ",") {
		id, err := strconv.Atoi(part)
		if err != nil {
			return nil, badRequestf("the skill id %q in skip is not a number", part)
		}
		skip = append(skip, skillgraph.ID(id))
	}
	return skip, nil
}

// getGap answers GET /api/users/{user}/gap: the gap of the saved profile.
// With ?skip=1,2 the answer also says how many hours the gap takes without
// those skills, so a screen can show what leaving a skill out saves.
func (a *API) getGap(w http.ResponseWriter, r *http.Request) error {
	user, err := userOf(r)
	if err != nil {
		return err
	}
	skip, err := skipOf(r)
	if err != nil {
		return err
	}
	gap, err := a.service.Gap(r.Context(), user)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, a.toGap(gap, skip))
}

// draftGap answers POST /api/users/{user}/gap: the gap of the profile in the
// body. It saves nothing, so a screen can show the gap while the learner is
// still editing.
func (a *API) draftGap(w http.ResponseWriter, r *http.Request) error {
	_, p, err := a.profileOf(w, r)
	if err != nil {
		return err
	}
	gap, err := a.service.GapFor(p)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, a.toGap(gap, nil))
}
