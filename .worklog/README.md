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
- **Commits:** `e1bac00`
- **Looking back:** answered at the end

### D2. Group the Go code by job, and use the standard-library router

- **When:** day 2
- **Area:** architecture
- **Context:** I needed a structure that Go developers call normal, and that I could follow coming from React projects grouped by feature.
- **Options considered:** one package for everything; layers by type (controllers, services, repositories); one folder per feature, as in my React projects; full hexagonal layers; packages by job under `internal/`. For HTTP: the Gin framework or the standard library.
- **Choice:** `cmd/server` plus `internal/` packages by job: `skillgraph`, `catalog`, `learning` (the rules), `coach`, `sqlite`, `httpapi`. Files inside a package are named by feature. Routing uses the standard library.
- **Why:** this is the layout in Go's own guide, and the compiler keeps `internal/` private. The rules package imports none of the others, so it can be tested alone. The standard router matches methods and path parts since Go 1.22, which is enough for about 20 routes. I did not take feature folders because the features change each other (profile, then path, then progress), and Go does not compile two packages that import each other. Trade-off: one feature is spread over three packages.
- **Agent's role:** I asked the agent to research layouts that are popular in Go and to recommend one. Its first explanations were too abstract for me, so I made it explain again with pictures and a walk-through until I could follow one request from start to end. Then I challenged it: my React code is grouped by feature, so why not here? It compared both, and I decided to keep packages by job.
- **Commits:** `e1bac00`
- **Looking back:** answered at the end

### D3. Write a small catalog by hand for what the skill graph lacks

- **When:** day 2
- **Area:** data
- **Context:** the given skill graph has only an id, a name and a parent for each skill. A learning path also needs an order, stages, what to learn, and a way to tell that a step is done.
- **Options considered:** let the LLM write the module content when it is asked for; use only the parent links of the graph; write a catalog file by hand for the common skills and give every other skill a general module.
- **Choice:** a hand-written `catalog.json` that is built into the binary: 8 goal templates and 21 modules. It uses skill names, not ids, so people can read it. Every other skill gets a general module made from its name. A parent in the graph becomes a "learn this first" link, except for group labels such as DevOps.
- **Why:** the path must work with no AI at all, because the failing LLM call is scored and a judge may run the service without a key. Fixed content is also easy to test. Trade-offs: the 79 skills without an entry get thin content, and the catalog is one opinion, not a standard.
- **Agent's role:** the agent proposed the file format and drafted the entries. The checks sit on each module because I had told it earlier that progress belongs to the module, not to a page of its own. The loader checks every name against the graph and refuses loops in the order, so a typo fails the tests.
- **Commits:** `06a966e`
- **Looking back:** answered at the end

### D4. Progress belongs to each module, and the order is advice

- **When:** day 2
- **Area:** rules
- **Context:** the first designs had one page each for profile, gaps, path and progress, and one "current step". I study several things at once, and progress on a page of its own made no sense to me.
- **Options considered:** a line of steps with one current step and locked later steps; a strict graph where a module opens only when the ones before it are done; a status on every module, with "better after X" shown as advice.
- **Choice:** every module has its own status (not started, in progress, done) and its own checks. Any number can be in progress. "Ready" and "waits for" are worked out from the catalog and shown as advice: nothing is locked. A module can be marked done only when all its checks are ticked, and the reply says what opened up and what to do next.
- **Why:** this is how people really learn, and a lock would only make them lie to the tool. Trade-off: "what comes next" is a list and not one answer, so the rules give it an order: modules in progress first, then the ones that just opened.
- **Agent's role:** the agent's first designs all used the four requirements as navigation pages. I rejected that and described the model I wanted. The agent repeated it back and I confirmed it. Here it turned the model into rules and tests, with one test that walks through the whole demo story.
- **Commits:** added in the next commit
- **Looking back:** answered at the end

### D5. A profile change re-pieces the path, with a preview first

- **When:** day 2
- **Area:** rules
- **Context:** the brief asks what happens if the path changes. A learner can change the goal, learn a skill somewhere else, or remove a module.
- **Options considered:** build the path from zero on every change; never touch a path once it exists; compare the old and the new path skill by skill and keep the progress.
- **Choice:** work out the new gap and compare by skill. Done modules stay. Modules the learner added by hand or took from the coach stay. Modules the learner removed stay out until they add them again. Anything else that is no longer needed is set aside, not deleted, so its ticks come back if it returns. The learner sees New, Out and Stays before anything is saved.
- **Why:** losing ticks after a goal change is the fastest way to lose trust, and the learner's own choices should win over the planner. Trade-off: a path can hold done modules that the new goal does not need.
- **Agent's role:** "finished blocks stay" and "preview first" come from the design I chose. The agent filled in the edge cases, for example that a module removed by hand stays out even when a new goal needs it.
- **Commits:** added in the next commit
- **Looking back:** answered at the end

## Anything else

Optional: known limitations, shortcuts you took because of the five-day window, or what you'd build next.
