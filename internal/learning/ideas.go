package learning

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/shehab20089/patchwork-learning-paths/internal/skillgraph"
)

// maxIdeas is how many ideas Ideas returns at most.
const maxIdeas = 12

// IdeaLink says how an idea is tied to a path.
type IdeaLink string

// The ways an idea can be tied to a path.
const (
	LinkBuildsOn IdeaLink = "builds_on" // it is better learned after a module of the path
	LinkNextTo   IdeaLink = "next_to"   // it is in the same group as a module of the path
)

// Idea is a skill that could be added to a path. The rules find the ideas.
// The AI coach may pick one of them and say why it fits the learner, but it
// cannot suggest a skill that is not an idea.
type Idea struct {
	Skill skillgraph.Skill
	Stage int
	Link  IdeaLink
	// Near is the module of the path the idea is tied to.
	Near skillgraph.Skill
	// Group is the group that Skill and Near are both in, such as DevOps.
	// It is set only when Link is LinkNextTo.
	Group skillgraph.Skill
}

// Why says in one sentence why the rules list the idea.
func (i Idea) Why() string {
	if i.Link == LinkNextTo {
		return fmt.Sprintf("It is part of %s, like %s in your path.", i.Group.Name, i.Near.Name)
	}
	return fmt.Sprintf("It builds on %s, which is in your path.", i.Near.Name)
}

// Ideas lists skills that could be added to the learner's path, best first.
//
// A skill is an idea if the catalog says it is better learned after a module
// of the path, or if it is in the same group as one (Terraform and
// Kubernetes are both DevOps). Skills the learner has, skills that are in
// the path and skills the learner removed by hand are never ideas. Neither
// are the declined ones: ideas the learner already said no to. They are left
// out before the list is cut to its limit, so saying no to every idea that
// is shown still brings the next ones. Ideas tied to a module the learner
// has worked on come first.
func (pl *Planner) Ideas(l Learner, declined []skillgraph.ID) []Idea {
	view := pl.View(l.Path)
	if len(view.Modules) == 0 {
		return nil
	}

	// place is the rank of each module of the path as a neighbour: done
	// modules first, then the ones in progress, then the rest, each in path
	// order.
	place := make(map[skillgraph.ID]int, len(view.Modules))
	inPath := make(map[skillgraph.ID]skillgraph.Skill, len(view.Modules))
	for i, mv := range view.Modules {
		inPath[mv.Skill.ID] = mv.Skill
		switch mv.Status {
		case StatusDone:
			place[mv.Skill.ID] = i
		case StatusInProgress:
			place[mv.Skill.ID] = i + len(view.Modules)
		default:
			place[mv.Skill.ID] = i + 2*len(view.Modules)
		}
	}
	// nearest returns the best-placed module of the path among ids.
	nearest := func(ids []skillgraph.ID) (skillgraph.Skill, bool) {
		var best skillgraph.Skill
		found := false
		for _, id := range ids {
			if skill, ok := inPath[id]; ok && (!found || place[id] < place[best.ID]) {
				best, found = skill, true
			}
		}
		return best, found
	}

	known := pl.known(l.Profile)
	refused := make(map[skillgraph.ID]bool)
	for _, m := range l.Path.Modules {
		if m.Aside == AsideByYou {
			refused[m.Skill] = true
		}
	}

	var ideas []Idea
	for _, skill := range pl.graph.All() {
		id := skill.ID
		if _, ok := inPath[id]; ok || known[id] || refused[id] || pl.catalog.IsUmbrella(id) {
			continue
		}
		if slices.Contains(declined, id) {
			continue
		}
		content, _ := pl.catalog.Module(id)
		if near, ok := nearest(content.Before()); ok {
			ideas = append(ideas, Idea{Skill: skill, Stage: content.Stage, Link: LinkBuildsOn, Near: near})
			continue
		}
		group, ok := pl.graph.Parent(id)
		if !ok || !pl.catalog.IsUmbrella(group.ID) {
			continue
		}
		var siblings []skillgraph.ID
		for _, sibling := range pl.graph.Children(group.ID) {
			siblings = append(siblings, sibling.ID)
		}
		if near, ok := nearest(siblings); ok {
			ideas = append(ideas, Idea{Skill: skill, Stage: content.Stage, Link: LinkNextTo, Near: near, Group: group})
		}
	}

	slices.SortFunc(ideas, func(a, b Idea) int {
		return cmp.Or(
			cmp.Compare(linkRank(a.Link), linkRank(b.Link)),
			cmp.Compare(place[a.Near.ID], place[b.Near.ID]),
			cmp.Compare(strings.ToLower(a.Skill.Name), strings.ToLower(b.Skill.Name)),
		)
	})
	if len(ideas) > maxIdeas {
		ideas = ideas[:maxIdeas]
	}
	return ideas
}

// linkRank puts ideas that build on a module before ideas from its group.
func linkRank(l IdeaLink) int {
	if l == LinkBuildsOn {
		return 0
	}
	return 1
}
