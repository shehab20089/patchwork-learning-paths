package httpapi

import (
	"cmp"
	"io"
	"mime"
	"net/http"
	"time"

	"github.com/shehab20089/patchwork-learning-paths/internal/export"
	"github.com/shehab20089/patchwork-learning-paths/internal/learning"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// moduleJSON is one module of a path, as a block on the screen needs it.
type moduleJSON struct {
	Skill       skillJSON       `json:"skill"`
	Stage       stageJSON       `json:"stage"`
	Status      learning.Status `json:"status"`
	Source      learning.Source `json:"source"`
	ChecksDone  int             `json:"checksDone"`
	ChecksTotal int             `json:"checksTotal"`
	// Hours is the estimate for the whole module. HoursLeft is what remains
	// of it: less for every ticked check, and 0 once the module is done.
	Hours     int `json:"hours"`
	HoursLeft int `json:"hoursLeft"`
	// Ready is true for a module that is not started and waits for nothing.
	Ready bool `json:"ready"`
	// WaitsFor is advice: the modules this one is better learned after.
	WaitsFor []skillJSON `json:"waitsFor"`
}

func (a *API) toModule(m learning.ModuleView) moduleJSON {
	return moduleJSON{
		Skill:       toSkill(m.Skill),
		Stage:       a.stage(m.Stage),
		Status:      m.Status,
		Source:      m.Source,
		ChecksDone:  m.ChecksDone,
		ChecksTotal: m.ChecksTotal,
		Hours:       m.Hours,
		HoursLeft:   m.HoursLeft,
		Ready:       m.Ready,
		WaitsFor:    mapSlice(m.WaitsFor, toSkill),
	}
}

type progressJSON struct {
	ModulesDone  int `json:"modulesDone"`
	ModulesTotal int `json:"modulesTotal"`
	ChecksDone   int `json:"checksDone"`
	ChecksTotal  int `json:"checksTotal"`
}

func toProgress(p learning.Progress) progressJSON {
	return progressJSON{
		ModulesDone:  p.ModulesDone,
		ModulesTotal: p.ModulesTotal,
		ChecksDone:   p.ChecksDone,
		ChecksTotal:  p.ChecksTotal,
	}
}

// nextStepJSON is one suggestion for what to do now, and why.
type nextStepJSON struct {
	Module  moduleJSON          `json:"module"`
	Because learning.NextReason `json:"because"`
}

func (a *API) toNextStep(n learning.NextStep) nextStepJSON {
	return nextStepJSON{Module: a.toModule(n.Module), Because: n.Because}
}

// pathJSON is a whole path. A user without a path has no modules.
type pathJSON struct {
	Progress progressJSON   `json:"progress"`
	Modules  []moduleJSON   `json:"modules"`
	Next     []nextStepJSON `json:"next"`
	// Done is true when there are modules and every one of them is done.
	Done bool `json:"done"`
	// HoursTotal and HoursLeft add up the estimates of the modules.
	HoursTotal int `json:"hoursTotal"`
	HoursLeft  int `json:"hoursLeft"`
	// Pace is null when the learner did not say how many hours a week they
	// study.
	Pace *paceJSON `json:"pace"`
	// Proof lists the checks the learner put a link on, in path order.
	Proof []proofJSON `json:"proof"`
}

// proofJSON is one check with a link: the learner's own proof of the work.
type proofJSON struct {
	ModuleID   skillgraph.ID `json:"moduleId"`
	ModuleName string        `json:"moduleName"`
	Check      int           `json:"check"`
	Text       string        `json:"text"`
	URL        string        `json:"url"`
}

func toProof(p learning.Proof) proofJSON {
	return proofJSON{ModuleID: p.Module.ID, ModuleName: p.Module.Name, Check: p.Check, Text: p.Text, URL: p.URL}
}

// paceJSON says how long the rest of the path takes at the learner's pace.
type paceJSON struct {
	HoursPerWeek int `json:"hoursPerWeek"`
	// Weeks is the time for the hours that are left, rounded up to whole
	// weeks. FinishBy is the day those weeks end, counted from today, as
	// "2027-01-31".
	Weeks    int    `json:"weeks"`
	FinishBy string `json:"finishBy"`
}

func (a *API) toPath(v learning.PathView) pathJSON {
	out := pathJSON{
		Progress:   toProgress(v.Progress),
		Modules:    mapSlice(v.Modules, a.toModule),
		Next:       mapSlice(v.Next, a.toNextStep),
		Done:       v.Done,
		HoursTotal: v.HoursTotal,
		HoursLeft:  v.HoursLeft,
		Proof:      mapSlice(v.Proof, toProof),
	}
	if pace, ok := v.Pace(a.now()); ok {
		out.Pace = &paceJSON{
			HoursPerWeek: pace.HoursPerWeek,
			Weeks:        pace.Weeks,
			FinishBy:     pace.FinishBy.Format(time.DateOnly),
		}
	}
	return out
}

// moduleDetailJSON is one module with what to learn and its checks. The
// embedded moduleJSON puts the fields of the module on the same level.
type moduleDetailJSON struct {
	moduleJSON
	Learn  []string    `json:"learn"`
	Checks []checkJSON `json:"checks"`
	// General is true when the content was made from the skill's name.
	General bool `json:"general"`
}

type checkJSON struct {
	Number int    `json:"number"`
	Text   string `json:"text"`
	Ticked bool   `json:"ticked"`
	// Link is the link the learner put on the check, or null.
	Link *string `json:"link"`
}

func toCheck(c learning.Check) checkJSON {
	out := checkJSON{Number: c.Number, Text: c.Text, Ticked: c.Ticked}
	if c.Link != "" {
		out.Link = &c.Link
	}
	return out
}

func (a *API) toModuleDetail(d learning.ModuleDetail) moduleDetailJSON {
	return moduleDetailJSON{
		moduleJSON: a.toModule(d.ModuleView),
		Learn:      d.Learn,
		Checks:     mapSlice(d.Checks, toCheck),
		General:    d.General,
	}
}

// outcomeJSON is the answer to marking a module done: what opened up and
// what to do next.
type outcomeJSON struct {
	Module   moduleJSON     `json:"module"`
	Progress progressJSON   `json:"progress"`
	Unlocked []moduleJSON   `json:"unlocked"`
	Next     []nextStepJSON `json:"next"`
	PathDone bool           `json:"pathDone"`
}

func (a *API) toOutcome(o learning.Outcome) outcomeJSON {
	return outcomeJSON{
		Module:   a.toModule(o.Module),
		Progress: toProgress(o.Progress),
		Unlocked: mapSlice(o.Unlocked, a.toModule),
		Next:     mapSlice(o.Next, a.toNextStep),
		PathDone: o.PathDone,
	}
}

// getPath answers GET /api/users/{user}/path.
func (a *API) getPath(w http.ResponseWriter, r *http.Request) error {
	user, err := userOf(r)
	if err != nil {
		return err
	}
	view, err := a.service.Path(r.Context(), user)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, a.toPath(view))
}

// exportPath answers GET /api/users/{user}/path/export with the whole path as
// a Markdown file to download: the goal, the progress and every check. It is
// the one answer of the API that is not JSON. A user without a path gets 404
// with the code "no_path".
func (a *API) exportPath(w http.ResponseWriter, r *http.Request) error {
	user, err := userOf(r)
	if err != nil {
		return err
	}
	report, err := a.service.Report(r.Context(), user)
	if err != nil {
		return err
	}
	// One reading of the clock, for the day in the file and in its name.
	today := a.now()
	name := export.FileName(report.Goal.Title, today)

	h := w.Header()
	h.Set("Content-Type", "text/markdown; charset=utf-8")
	// "attachment" makes a browser save the answer instead of showing it.
	h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	// The file shows the path as it is now. An older copy is of no use.
	h.Set("Cache-Control", "no-store")
	// A failed write means the caller went away. There is nobody to tell.
	_, _ = io.WriteString(w, export.Markdown(report, today))
	return nil
}

// putPath answers PUT /api/users/{user}/path with the body
// {"skillIds": [1, 2]}. The path then holds exactly these skills. Progress
// on a skill that was already a module is kept.
func (a *API) putPath(w http.ResponseWriter, r *http.Request) error {
	user, err := userOf(r)
	if err != nil {
		return err
	}
	req, err := decode[struct {
		SkillIDs []skillgraph.ID `json:"skillIds"`
	}](w, r)
	if err != nil {
		return err
	}
	view, err := a.service.CreatePath(r.Context(), user, req.SkillIDs)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, a.toPath(view))
}

// addModule answers POST /api/users/{user}/path/modules with the body
// {"skillId": 1}. The optional "source" says who asked for the module:
// "added" (the learner, the default) or "coach".
func (a *API) addModule(w http.ResponseWriter, r *http.Request) error {
	user, err := userOf(r)
	if err != nil {
		return err
	}
	req, err := decode[struct {
		SkillID skillgraph.ID   `json:"skillId"`
		Source  learning.Source `json:"source"`
	}](w, r)
	if err != nil {
		return err
	}
	// cmp.Or returns its first argument that is not empty.
	source := cmp.Or(req.Source, learning.SourceAdded)
	view, err := a.service.AddModule(r.Context(), user, req.SkillID, source)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, a.toPath(view))
}

// removeModule answers DELETE /api/users/{user}/path/modules/{skill}. The
// ticks of the module are kept in case it is added again.
func (a *API) removeModule(w http.ResponseWriter, r *http.Request) error {
	user, id, err := userAndSkill(r)
	if err != nil {
		return err
	}
	view, err := a.service.RemoveModule(r.Context(), user, id)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, a.toPath(view))
}

// setPace answers PUT /api/users/{user}/path/pace. The body says how many
// hours a week the learner studies: {"hoursPerWeek": 6}. Zero takes the pace
// away. The answer is the path, which then says how many weeks the rest of
// it takes and on which day they end.
func (a *API) setPace(w http.ResponseWriter, r *http.Request) error {
	user, err := userOf(r)
	if err != nil {
		return err
	}
	// A pointer tells "hoursPerWeek": 0 from a body without it.
	req, err := decode[struct {
		HoursPerWeek *int `json:"hoursPerWeek"`
	}](w, r)
	if err != nil {
		return err
	}
	if req.HoursPerWeek == nil {
		return badRequestf(`the body needs "hoursPerWeek": a whole number`)
	}
	view, err := a.service.SetPace(r.Context(), user, *req.HoursPerWeek)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, a.toPath(view))
}

// getModule answers GET /api/users/{user}/path/modules/{skill}.
func (a *API) getModule(w http.ResponseWriter, r *http.Request) error {
	user, id, err := userAndSkill(r)
	if err != nil {
		return err
	}
	detail, err := a.service.Module(r.Context(), user, id)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, a.toModuleDetail(detail))
}

// startModule answers POST /api/users/{user}/path/modules/{skill}/start.
func (a *API) startModule(w http.ResponseWriter, r *http.Request) error {
	user, id, err := userAndSkill(r)
	if err != nil {
		return err
	}
	detail, err := a.service.Start(r.Context(), user, id)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, a.toModuleDetail(detail))
}

// setCheck answers PUT /api/users/{user}/path/modules/{skill}/checks/{check}
// with the body {"ticked": true}. Checks count from 1.
func (a *API) setCheck(w http.ResponseWriter, r *http.Request) error {
	user, id, err := userAndSkill(r)
	if err != nil {
		return err
	}
	check, err := checkOf(r)
	if err != nil {
		return err
	}
	// Ticked is a pointer to tell "ticked": false from a body without it.
	req, err := decode[struct {
		Ticked *bool `json:"ticked"`
	}](w, r)
	if err != nil {
		return err
	}
	if req.Ticked == nil {
		return badRequestf(`the body needs "ticked": true or false`)
	}
	detail, err := a.service.SetCheck(r.Context(), user, id, check, *req.Ticked)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, a.toModuleDetail(detail))
}

// setLink answers PUT /api/users/{user}/path/modules/{skill}/checks/{check}/link
// with the body {"url": "https://example.com/my-work"}. The link is the
// learner's proof of the work the check asks for. It is saved as it is:
// nothing here opens it, and the coach never sees it.
//
// A link the rules refuse fails with 400 and the code "bad_link". The answer
// then has a "reason" too, if the rules know one: "empty", "not_web" or
// "too_long".
func (a *API) setLink(w http.ResponseWriter, r *http.Request) error {
	user, id, err := userAndSkill(r)
	if err != nil {
		return err
	}
	check, err := checkOf(r)
	if err != nil {
		return err
	}
	// A pointer tells "url": "" from a body without it.
	req, err := decode[struct {
		URL *string `json:"url"`
	}](w, r)
	if err != nil {
		return err
	}
	if req.URL == nil {
		return badRequestf(`the body needs "url": a web address`)
	}
	detail, err := a.service.SetLink(r.Context(), user, id, check, *req.URL)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, a.toModuleDetail(detail))
}

// removeLink answers DELETE /api/users/{user}/path/modules/{skill}/checks/{check}/link.
// Removing the link of a check that has none changes nothing.
func (a *API) removeLink(w http.ResponseWriter, r *http.Request) error {
	user, id, err := userAndSkill(r)
	if err != nil {
		return err
	}
	check, err := checkOf(r)
	if err != nil {
		return err
	}
	detail, err := a.service.RemoveLink(r.Context(), user, id, check)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, a.toModuleDetail(detail))
}

// finishModule answers POST /api/users/{user}/path/modules/{skill}/done. It
// fails with 409 while a check of the module is not ticked.
func (a *API) finishModule(w http.ResponseWriter, r *http.Request) error {
	user, id, err := userAndSkill(r)
	if err != nil {
		return err
	}
	out, err := a.service.Done(r.Context(), user, id)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, a.toOutcome(out))
}
