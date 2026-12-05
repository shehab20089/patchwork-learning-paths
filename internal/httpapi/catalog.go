package httpapi

import (
	"net/http"

	"github.com/shehab20089/patchwork-learning-paths/internal/catalog"
	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// The types that end in JSON are the shapes the API sends. They are kept
// here and not in package learning, so the rules do not depend on how the
// API spells its fields.

// skillJSON names one skill. The API always sends the name with the id, so a
// screen never has to look a skill up.
type skillJSON struct {
	ID   skillgraph.ID `json:"id"`
	Name string        `json:"name"`
}

func toSkill(s skillgraph.Skill) skillJSON {
	return skillJSON{ID: s.ID, Name: s.Name}
}

// skillByID names the skill with an id. An id that is not in the graph keeps
// its number and gets an empty name.
func (a *API) skillByID(id skillgraph.ID) skillJSON {
	s, _ := a.graph.Skill(id)
	return skillJSON{ID: id, Name: s.Name}
}

// stageJSON is one band of a path, such as "Foundations".
type stageJSON struct {
	Number int    `json:"number"`
	Name   string `json:"name"`
}

func (a *API) stage(number int) stageJSON {
	return stageJSON{Number: number, Name: a.stages[number]}
}

// listedSkillJSON is a skill in the search list, with its parent in the
// graph. A pointer field with omitempty is left out of the JSON when it is
// nil: root skills have no parent.
type listedSkillJSON struct {
	skillJSON
	Parent *skillJSON `json:"parent,omitempty"`
}

// listSkills answers GET /api/skills?q=text. Without q it lists every skill.
func (a *API) listSkills(w http.ResponseWriter, r *http.Request) error {
	found := a.graph.Search(r.URL.Query().Get("q"))
	skills := mapSlice(found, func(s skillgraph.Skill) listedSkillJSON {
		listed := listedSkillJSON{skillJSON: toSkill(s)}
		if parent, ok := a.graph.Parent(s.ID); ok {
			p := toSkill(parent)
			listed.Parent = &p
		}
		return listed
	})
	return writeJSON(w, http.StatusOK, map[string]any{"skills": skills})
}

// goalTemplateJSON is a ready-made goal a learner can pick.
type goalTemplateJSON struct {
	ID      string           `json:"id"`
	Kind    catalog.GoalKind `json:"kind"`
	Title   string           `json:"title"`
	Summary string           `json:"summary"`
	Skills  []skillJSON      `json:"skills"`
}

// listGoalTemplates answers GET /api/goal-templates.
func (a *API) listGoalTemplates(w http.ResponseWriter, _ *http.Request) error {
	templates := mapSlice(a.catalog.Goals(), func(t catalog.GoalTemplate) goalTemplateJSON {
		return goalTemplateJSON{
			ID:      t.ID,
			Kind:    t.Kind,
			Title:   t.Title,
			Summary: t.Summary,
			Skills:  mapSlice(t.Skills, a.skillByID),
		}
	})
	return writeJSON(w, http.StatusOK, map[string]any{"goalTemplates": templates})
}
