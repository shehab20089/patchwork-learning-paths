# Work log

Record the decisions that shaped your solution, and why you made them. Pick real choices you had to weigh, not every small step. Judges and reviewers read this alongside your code, demo and agent files.

Keep it short: a few lines per field is enough. Don't put your name or other personal details in this file.

## Linking decisions to your git history

Every decision must be traceable in your commits. Follow these three rules:

1. **Give each decision an ID**: `D1`, `D2`, `D3`, and so on, in the order you make them.
2. **Log it when you make it.** Add the entry to this file in the same commit as the first code that carries the decision out, or in an earlier commit. Don't write the log at the end.
3. **Tag every commit that carries the decision out** with a trailer on the last line of the commit message:

   ```
   Add retry wrapper for outbound HTTP calls

   Decision: D4
   ```

   A commit that carries out more than one decision gets one trailer line per decision.

Don't squash, rebase or force-push your history, because that removes the link between this log and your code.

Check your links before you submit:

```
git log --grep="Decision: D4" --oneline
git log --oneline -- .worklog/README.md
```

The first command should list the commits for that decision. The second should show this file growing over the five days, not appearing in one commit at the end.

## About your build

| | |
|---|---|
| Stack you built in | Go 1.27 (standard-library HTTP server) |
| Interface (API, CLI, UI, other) | JSON API, with React screens on top (planned) |
| Coding agent(s) and model(s) | Claude Code with Claude Sonnet 5.5 and Claude Fable 5.2 |
| LLM used in the agent feature | Not built yet. Planned: Claude through the official Go SDK |
| Extensions built, if any | None yet |

## Decisions

### D1. Build the backend in Go

- **When:** day 1
- **Area:** architecture
- **Context:** my home stack is front-end (React and TypeScript). The stacks open to me were Java, Kotlin and Go. I had not built a backend in any of them, and I had under five days.
- **Options considered:** Java with Spring Boot; Kotlin with Ktor or Spring; Go with its standard library.
- **Choice:** Go.
- **Why:** it is a small language, so I can learn enough of it in the time. The formatter and the code checker come with it, which helps me write it the Go way. The HTTP server and the test tools are in the standard library, so there is no framework to learn. Timeouts and errors are written out in the code, which fits the scored part about a failing LLM call. Trade-offs: no classes, repeated error checks, and a real risk that I write TypeScript in Go.
- **Agent's role:** I asked the agent to compare the three stacks for my case. It recommended Go, and I agreed after reading the trade-offs. The agent guide (`AGENTS.md`) now has a rule against TypeScript habits in Go.
- **Commits:** added in the next commit
- **Looking back:** answered at the end

### D2. Group the Go code by job, and use the standard-library router

- **When:** day 2
- **Area:** architecture
- **Context:** I needed a structure that Go developers call normal, and that I could follow coming from React projects grouped by feature.
- **Options considered:** one package for everything; layers by type (controllers, services, repositories); one folder per feature, as in my React projects; full hexagonal layers; packages by job under `internal/`. For HTTP: the Gin framework or the standard library.
- **Choice:** `cmd/server` plus `internal/` packages by job: `skillgraph`, `catalog`, `learning` (the rules), `coach`, `sqlite`, `httpapi`. Files inside a package are named by feature. Routing uses the standard library.
- **Why:** this is the layout in Go's own guide, and the compiler keeps `internal/` private. The rules package imports none of the others, so it can be tested alone. The standard router matches methods and path parts since Go 1.22, which is enough for about 20 routes. I did not take feature folders because the features change each other (profile, then path, then progress), and Go does not compile two packages that import each other. Trade-off: one feature is spread over three packages.
- **Agent's role:** I asked the agent to research layouts that are popular in Go and to recommend one. Its first explanations were too abstract for me, so I made it explain again with pictures and a walk-through until I could follow one request from start to end. Then I challenged it: my React code is grouped by feature, so why not here? It compared both, and I decided to keep packages by job.
- **Commits:** added in the next commit
- **Looking back:** answered at the end

## Anything else

Optional: known limitations, shortcuts you took because of the five-day window, or what you'd build next.
