# Patchwork learning paths

A learning-path service. You store your skills and a goal, see which skills are missing, get a path of modules, track each module, and get help from an AI coach. The path still works when the AI does not.

Built for the "Go beyond your stack" hackathon.

## Stack

- **Go 1.27**: the whole backend. Skill profile, gap analysis, learning path, progress and the AI coach all live here. It uses the standard-library HTTP server.
- **React** in `web/` (not added yet): screens only. It shows what the Go API returns.

## Status

Work in progress.

- [x] Skill graph loader (`internal/skillgraph`)
- [x] Catalog of goal templates and module content (`internal/catalog`)
- [x] Rules: profile, gap, path, progress, profile change (`internal/learning`)
- [ ] HTTP API and storage
- [ ] AI coach with a fallback
- [ ] Screens

## Run it locally

You need [Go 1.27 or newer](https://go.dev/dl/).

There is no server yet. For now you can run the tests:

```
go test ./...
```

This section is updated as soon as the server exists.

## Layout

```
cmd/server/            start-up only
internal/skillgraph/   loads skills.json: look-ups, parents, children, search
internal/catalog/      hand-written content: goal templates, stages, checks
internal/learning/     the rules: profile, gap, path, progress
internal/coach/        AI coach with a time limit and a rule-based fallback
internal/sqlite/       saves and loads data
internal/httpapi/      routes and JSON in and out
web/                   React screens
skills.json            the given skill graph, unchanged
STACK_TIERS.md         the given stack tiers table, unchanged
CHALLENGE.md           the challenge brief (the starter kit's README, unchanged)
.worklog/README.md     decision log
AGENTS.md              rules for the coding agent
```

Folders that do not exist yet are added as the work reaches them.
