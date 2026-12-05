# Patchwork learning paths

A learning-path service. You store your skills and a goal, see which skills are missing, get a path of modules, track each module, and get help from an AI coach. The path still works when the AI does not.

Built for the "Go beyond your stack" hackathon.

## Stack

- **Go 1.27**: the whole backend. Skill profile, gap analysis, learning path, progress and the AI coach all live here. It uses the standard-library HTTP server, stores data in SQLite through a driver written in Go, and asks Claude through the official Go SDK.
- **React** in `web/` (not added yet): screens only. It shows what the Go API returns.

## Status

Work in progress.

- [x] Skill graph loader (`internal/skillgraph`)
- [x] Catalog of goal templates and module content (`internal/catalog`)
- [x] Rules: profile, gap, path, progress, profile change (`internal/learning`)
- [x] Storage in a SQLite file (`internal/sqlite`)
- [x] HTTP API (`internal/httpapi`) and the server program (`cmd/server`)
- [x] AI coach with a time limit, checked answers and a rule-based fallback (`internal/coach`)
- [ ] Screens

## Run it locally

You need [Go 1.27 or newer](https://go.dev/dl/). Nothing else: no database to install, no key, no C compiler.

From the folder of this repo:

```
go run ./cmd/server
```

The server listens on <http://localhost:8080> and keeps its data in the file `patchwork.db`, which it creates on the first start. Stop it with Ctrl+C. To check that it runs, open <http://localhost:8080/api/health> or <http://localhost:8080/api/goal-templates> in a browser.

Settings, all optional:

| Flag | Default | What it does |
|---|---|---|
| `-addr` | `localhost:8080` | address to listen on |
| `-db` | `patchwork.db` | path of the SQLite file |
| `-skills` | `skills.json` | path of the skill graph file |
| `-coach-model` | `claude-opus-5-5` | Claude model the AI coach asks, or `off` to run without AI |
| `-coach-timeout` | `20s` | time limit for one answer of the AI coach |
| `-demo` | off | adds a call that makes the next AI call fail, to show the fallback |

Run the tests with:

```
go test ./...
```

The tests need no key and no network: they talk to a stand-in for the Claude API.

## AI coach

The coach asks Claude for two things the rules cannot give:

- **Explain a module** with the skills you already have: what carries over, what is different, and what to do first.
- **Suggest one skill** to add to your path, with a reason that fits you.

The rules decide what is possible. Claude only picks and explains. Every call to Claude has a time limit, and Go checks every answer: for example, a suggested skill must be one the rules offered. An answer that fails the checks gets one more attempt.

**It works without AI.** When Claude is switched off, too slow, not reachable or wrong, the same call still answers with status 200. The answer is then a basic one made by the rules, and it says so:

```json
{
  "source": "rules",
  "problem": { "code": "timeout", "message": "The AI coach took too long to answer." },
  "summary": "Your goal needs Golang. The module covers 4 topics and is done when its 4 checks are ticked.",
  "bridges": [],
  "firstStep": "Work toward the first open check: \"I finished the official Tour of Go\"."
}
```

`source` is `ai` or `rules`. `problem` is `null` for an AI answer. Its codes are `off`, `timeout`, `unavailable` and `bad_answer`. To retry, send the same call again.

**To get AI answers**, sign in to Claude in your own terminal before you start the server: run `ant auth login`, or set the `ANTHROPIC_API_KEY` environment variable. The key is never a flag of this program, and it is never written to this repo, the database or the log. Without a key the server still starts, and the coach answers with rules.

**To see the fallback on purpose**, start the server with `-demo` and send `POST /api/debug/coach/fail-next`. The next call to Claude then fails.

## API

Everything is JSON. `{user}` is a short id you pick, for example `demo`: there is no login. `{skill}` is a skill id from the skill graph.

| Call | What it does |
|---|---|
| `GET /api/skills?q=` | search the skill graph (no `q`: every skill) |
| `GET /api/goal-templates` | ready-made goals: roles, projects, stacks |
| `GET /api/users/{user}/profile` | the saved skill profile |
| `PUT /api/users/{user}/profile` | save the profile; says what changed in the path |
| `POST /api/users/{user}/profile/preview` | what saving this profile would change; saves nothing |
| `GET /api/users/{user}/gap` | missing skills for the saved goal |
| `POST /api/users/{user}/gap` | missing skills for a profile that is not saved yet |
| `GET /api/users/{user}/path` | the path: modules, progress, what comes next |
| `PUT /api/users/{user}/path` | make the path from a list of skills |
| `POST /api/users/{user}/path/modules` | add a module |
| `DELETE /api/users/{user}/path/modules/{skill}` | remove a module (its ticks are kept) |
| `GET /api/users/{user}/path/modules/{skill}` | one module: what to learn and its checks |
| `POST /api/users/{user}/path/modules/{skill}/start` | start a module |
| `PUT /api/users/{user}/path/modules/{skill}/checks/{n}` | tick or untick check `n` |
| `POST /api/users/{user}/path/modules/{skill}/done` | mark a module done; says what opened up and what comes next |
| `POST /api/users/{user}/path/modules/{skill}/explain` | the coach explains a module with the skills you have |
| `POST /api/users/{user}/coach/suggestion` | the coach suggests one skill to add; the optional body `{"exclude": [1, 2]}` lists skills you said no to |
| `POST /api/debug/coach/fail-next` | only with `-demo`: makes the next AI call fail |

To take a suggestion, add it as a module with `{"skillId": 97, "source": "coach"}`.

A failed call answers with `{"error": {"code": "...", "message": "..."}}` and status 400 (bad input), 404 (not found) or 409 (the module still has open checks). The two coach calls do not fail when the AI does: see "AI coach" above.

## Layout

```
cmd/server/            start-up only
internal/skillgraph/   loads skills.json: look-ups, parents, children, search
internal/catalog/      hand-written content: goal templates, stages, checks
internal/learning/     the rules: profile, gap, path, progress
internal/coach/        AI coach: asks Claude, checks the answer, falls back to rules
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
