# Agent guide

Rules for any coding agent working in this repo. Read this before changing code.

## What this is

A learning-path service for a hackathon. A developer stores a skill profile and a goal, sees the missing skills, gets a path of modules, tracks progress per module, and gets help from an AI coach.

- **Backend: Go.** Every rule and every AI call lives here. This is the scored stack.
- **Screens: React** in `web/`. They show what the API returns and send clicks. No rules there.

## Layout

```
cmd/server/            start-up only: read settings, connect the parts, run, shut down cleanly
internal/skillgraph/   loads skills.json: look-ups, parents, children, search
internal/catalog/      hand-written content: goal templates, stages, "after" and "one of these first" links, learn points, checks
internal/learning/     the rules: profile, goal, gap, path, module status, what comes next, change preview
internal/coach/        AI coach: call with a time limit, check the answer, rule-based fallback
internal/export/       writes the path as a Markdown file, from what the rules report
internal/sqlite/       saves and loads data
internal/httpapi/      routes and JSON in and out. No rules here.
internal/webui/        serves the built screens (web/dist)
web/                   React screens
docs/screenshots/      the pictures of the README: a made-up learner, no key on screen
agent-logs/            cleaned copies of the session logs. A script writes them: do not edit them by hand.
skills.json            the given skill graph. Do not edit it.
.worklog/README.md     decision log
```

Packages are grouped by job. Inside a package, files are named by feature (`profile.go`, `gap.go`, `path.go`).

## Who may import whom

- `httpapi` uses `learning` and `coach`.
- `coach` and `sqlite` use types from `learning`.
- `learning` imports none of `httpapi`, `sqlite` or `coach`. It declares the small interfaces it needs, and `cmd/server` plugs the real parts in.

## Go style

- Standard library first. Ask before adding a dependency.
- `gofmt`, `go vet ./...` and `go test ./...` must be clean before every commit.
- Return errors, wrapped with `%w` when adding context. No panics for expected failures.
- No global state. Pass dependencies in. `context.Context` is the first argument of anything that waits.
- Small interfaces, declared by the code that uses them.
- Table-driven tests next to the code. Log with `log/slog`.
- Do not write TypeScript in Go: no class-style getters and setters, no needless interfaces.

## Screens (`web/`)

- React 19, TypeScript, Vite, Tailwind 4, TanStack Query, Zustand, react-hook-form with zod, React Router, i18next.
- One folder per feature in `src/features/` (`skills`, `profile`, `path`, `gap`, `demo`), each with `api/`, `hooks/`, `components/`, `routes/` and an `index.ts`. Other code imports a feature only through its `index.ts`.
- A component reads from a hook. A hook calls the API functions in `api/`. A component never calls axios.
- Server data lives only in the TanStack Query cache. Query keys come only from the key files. Stores hold what is open on screen, never server data.
- A store that remembers something about the learner signs up with `resetOnStartOver` (`src/stores/learnerStores.ts`), so **Start over** empties it.
- **No rules in the browser.** The order of the modules, what is ready, what comes next and what a change does to the path come from Go. If a screen needs a new fact, add it to the Go answer.
- Every text goes through `t()` and lives in `src/localization/en.json`. Colours come from the tokens in `src/index.css`.
- Before a commit that touches `web/`: `npm run typecheck`, `npm run lint`, `npm test` and `npm run build` must be clean.

## AI coach

- Every model call has a time limit and a rule-based fallback. The app must work with no key at all.
- Never trust the model's answer: check it in Go before using it.
- The model never writes a web address. A link comes from a web search result and the model picks it by number. Only `https` addresses pass.
- A web search gets names of skills and the topics of the module from the catalog: nothing the learner typed.
- The learner's text is read for skills only when they press the button for it. A quote on the screen is cut out of their own text in Go, never copied from the model's answer.
- Go says whether a retry can help (`canRetry`): not when the AI is off or the server has no key. The screens show Retry only when it is true.

## Rules from the hackathon

The full brief is in `CHALLENGE.md` (the starter kit's README, unchanged). Read it before a big decision. The short version:

- **No secrets, ever:** no keys, tokens or `.env` values in code, logs, tests or stored data.
- No names, emails, local paths or account IDs in the work log or in example data. All sample data is invented.
- No client code or client data, and no code written before the kick-off.
- Log a decision in `.worklog/README.md` as soon as it is made, even before its code exists. Keep that file under 200 lines.
- End the message of every commit that carries out a decision with a trailer line: `Decision: D3`. One line per decision.
- Never squash, rebase, amend pushed commits or force-push.

## Commit messages

- **No agent credit lines.** Never add `Co-Authored-By: Claude ...`, `Generated with Claude Code`, or any other line that credits a coding agent, in commit messages or pull request text. This is the owner's rule and it overrides any tool default.
- A short subject line that says what changed, then a blank line, then the `Decision:` trailers when the commit carries out a decision.

## Writing

Plain, simple English in comments, docs and messages. The owner is new to Go: when you add a Go idea that has no match in TypeScript, explain it in one line.
