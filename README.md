<div align="center">

<img src="web/public/favicon.svg" width="72" height="72" alt="">

# Patchwork learning paths

**Your skills and a goal become a learning path that you follow square by square.**<br>
A Go backend holds every rule and every AI call. The path still works when the AI does not.

**[▶ Watch the demo video on YouTube (2:53)](https://youtu.be/wGJeBZGmnNk)**

![Go 1.27](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
![React 19](https://img.shields.io/badge/React-19-20232A?logo=react&logoColor=61DAFB)
![SQLite](https://img.shields.io/badge/SQLite-one_file-003B57?logo=sqlite&logoColor=white)
![AI coach: Claude](https://img.shields.io/badge/AI_coach-Claude-D97757)
![Works without a key](https://img.shields.io/badge/works-without_a_key-2EA44F)

[Run it](#run-it-locally) · [Screens](#screens) · [AI coach](#ai-coach) · [API](#api) · [Tests](#tests-and-checks) · [Layout](#layout)

</div>

![My path: one square per module, in order, with what is done, in progress, ready and later](docs/screenshots/my-path.png)

A learning-path service. You store your skills and a goal, see which skills are missing, get a path of modules, track each module, and get help from an AI coach.

Built for the "Go beyond your stack" hackathon.

## The five core capabilities

All five work end to end, on screen and over the API.

| # | Capability | What you do on screen | Where the rule lives in Go |
|---|---|---|---|
| 1 | **Skill profile** | List your skills with a level and years, write your background, and pick a goal: a role, a project or a new stack | `internal/learning/profile.go` |
| 2 | **Gap analysis** | See the missing skills from the skill graph, with about how many hours they take. Remove skills or add your own | `internal/learning/gap.go` |
| 3 | **Learning path** | Get the modules in the suggested order, each with its hours, and the hours left on the whole path | `internal/learning/path.go`, `change.go` |
| 4 | **Progress check** | Tick the checks of a module and mark it done: the page says what opens up and what comes next. Change your goal and see what it does to the path before anything is saved | `internal/learning/progress.go`, `change.go` |
| 5 | **Agent feature** | The AI coach explains a module, suggests a skill, finds pages to learn from and finds the skills in your text. Every call has a time limit, a checked answer and a rule-based fallback | `internal/coach` |

## Stack

- **Go 1.27**: the whole backend. Skill profile, gap analysis, learning path, progress and the AI coach all live here. It uses the standard-library HTTP server, stores data in SQLite through a driver written in Go, and asks Claude through the official Go SDK.
- **React 19** with TypeScript and Vite in `web/`: screens only. They show what the Go API returns and send clicks. No rule lives in the browser. The Go server serves the built screens, so everything runs on one address.

```mermaid
flowchart LR
    browser["Browser<br/>React screens"]
    claude["Claude"]
    subgraph server["Go server, one address"]
        api["httpapi<br/>routes, JSON in and out"]
        webui["webui<br/>serves the built screens"]
        coach["coach<br/>asks, checks, falls back"]
        rules["learning<br/>the rules"]
        content["skillgraph and catalog<br/>skills.json, module content"]
        db[("sqlite<br/>patchwork.db")]
    end

    browser -->|"/api"| api
    browser --> webui
    api --> coach
    api --> rules
    coach -->|"with a time limit"| claude
    rules --> content
    rules --> db
```

When Claude is switched off, has no key, is too slow, not reachable or wrong, `coach` answers from rules instead and says so.

## Run it locally

### 1. What you need

| Tool | Version | Why |
|---|---|---|
| [Go](https://go.dev/dl/) | 1.27.4 or newer | runs the server |
| [Node.js](https://nodejs.org/) | 22.22 or newer (24 works too) | only to build the screens |

Nothing else: no database to install, no key, no C compiler.

### 2. Get the code

```sh
git clone https://github.com/shehab20089/patchwork-learning-paths.git
cd patchwork-learning-paths
```

### 3. Build the screens, once

```sh
cd web
npm ci
npm run build
cd ..
```

### 4. Start the server

```sh
go run ./cmd/server
```

Open <http://localhost:8080>. The first visit starts the setup: your skills, your goal, then your path.

> [!TIP]
> You do not need a key. Without one everything still works, and the coach then answers with rules and says so.

The server keeps its data in the file `patchwork.db`, which it creates on the first start. Delete that file to start again from an empty profile. Stop the server with Ctrl+C.

### AI answers (optional)

| Variable | Needed? | What it is for |
|---|---|---|
| `ANTHROPIC_API_KEY` | no | A Claude key. With it the AI coach asks Claude for the four things listed under [AI coach](#ai-coach). Without it the coach answers with rules |

Give the server the key before you start it. In the terminal that starts the server, on Windows (PowerShell):

```powershell
$env:ANTHROPIC_API_KEY = "your-key"
go run ./cmd/server
```

On macOS or Linux:

```sh
export ANTHROPIC_API_KEY="your-key"
go run ./cmd/server
```

Or run `ant auth login` once and start the server as before. Either way the key is never written to this repo, the database or the log. More under [AI coach](#ai-coach).

### Settings

All optional.

| Flag | Default | What it does |
|---|---|---|
| `-addr` | `localhost:8080` | address to listen on |
| `-db` | `patchwork.db` | path of the SQLite file |
| `-skills` | `skills.json` | path of the skill graph file |
| `-coach-model` | `claude-opus-5-5` | Claude model the AI coach asks, or `off` to run without AI |
| `-coach-timeout` | `20s` | time limit for one answer of the AI coach. Finding resources takes two steps, each with this limit |
| `-demo` | off | adds a call that makes the next AI call fail, to show the fallback. The screens then show a button for it |
| `-web` | `web/dist` | folder of the built screens |

### Without Node

The API still works: `go run ./cmd/server` alone is enough, and the start page then says that the screens are not built. To check the API, open <http://localhost:8080/api/health> or <http://localhost:8080/api/goal-templates>.

### Work on the screens

Start the Go server as above and run `npm run dev` in `web/`. Vite then serves the screens on <http://localhost:5173> with live reload and passes every `/api` call on to the Go server.

## Screens

There are two pages, **My path** and **Profile**, plus a short setup on the first visit. The pictures show a made-up learner on a server without a key.

<table>
  <tr>
    <td width="50%" valign="top">
      <img src="docs/screenshots/gap.png" alt="Setup, step 2: ten skills to learn in three stages, each with its hours">
      <br><b>Gap analysis.</b> The missing skills, with about how many hours they take. Remove what you do not want or add your own.
    </td>
    <td width="50%" valign="top">
      <img src="docs/screenshots/module.png" alt="The SQL module: what to learn, a basic explanation that is not from AI, and its checks">
      <br><b>A module and the coach.</b> What to learn and the checks. This server has no key, so the explanation comes from rules and says so.
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <img src="docs/screenshots/profile-change.png" alt="Profile: a new goal is picked, and a panel shows 4 new modules, 5 removed and 1 finished module that stays">
      <br><b>The path changes.</b> Pick another goal and see what is new, what leaves and what stays, before anything is saved.
    </td>
    <td width="50%" valign="top">
      <img src="docs/screenshots/finished.png" alt="The finished path: all ten modules joined into one picture">
      <br><b>The finished path.</b> All modules join into one picture, next to the skills of your profile.
    </td>
  </tr>
</table>

### The pages

- **Setup** (skill profile and gap analysis): list the skills you have, pick a goal, and see the missing skills while you choose, with about how many hours they take. Then remove or add skills before the path is made. The total follows your list: a removed skill takes its hours off and leaves a slot to bring it back.
- **My path** (learning path and progress): the path is drawn as a patchwork, with one square per module, in the suggested order. Each module has a short bar for its size and says about how many hours it takes, or has left once you started it. The top of the page says how many hours are left on the whole path. Open a module to see what to learn and its checks. Each ticked check fills one more ring of its square and takes hours off what is left. Several modules can be in progress at once. Marking a module done shows what it opens up and what comes next.
- **Finished path** (the end of the path): when you mark the last module done, all modules join into one picture. My path then shows the skills of your profile next to what you learned, and two ways to go on: add a skill or set a new goal. Go decides that a path is done. Add a module or untick a check, and the normal page is back.
- **Coach** (agent feature): inside a module, "Explain it with what I know" and "Find places to learn this". On My path, "Ask the coach" for one more skill. When the AI cannot answer, the same place shows a basic answer made by rules, says why, and offers a retry.
- **Profile** (the path changes): change your skills or your goal and see what it does to your path before anything is saved: which modules are new, which leave, that finished ones stay, and about how many hours are then left. At the bottom, **Start over** forgets your skills, your goal, your path and your progress, after asking once. The setup then begins again.
- **Time estimates**: the hours are rough numbers written by hand in the catalog (`internal/catalog/catalog.json`), for a developer who already writes software in another stack. A skill without an entry gets 10 hours. Go adds them up and works out what is left. The screens only show them, always as "about": a clock marks the time of a whole path or list, and a short bar marks one module (a full bar is 40 hours, with a notch every 5).

### The extensions

- **Weekly pace**: on My path, "Set a weekly pace" asks how many hours a week you can study, a whole number from 1 to 80. The page then says about how many weeks are left and around when you could finish. The further away that is, the less exact it reads: the day within eight weeks, the month within a year, only the year after that. Go works it out again on every read, so a ticked check moves it. It is a guide and not a deadline, and you can change it or remove it.
- **Compare goals**: in Setup and on Profile, every ready-made goal says about how many hours it would still take, how many skills there are to learn, and how many of its skills you already have. The goal with the fewest hours of its kind is marked. The numbers follow the skills in the form while you change them, before anything is saved. Go counts them from the skills you listed. Checks you ticked on your path are not counted, and Profile says so.
- **Download my path**: a link on My path, and a button on the finished path, saves the path as one Markdown file: the goal, the progress, the hours, the pace if you set one, and every module with its checks, ticked or not. Go writes the file, and the browser only saves it. A download that fails says so in place, and the same control tries again.
- **Proof links**: every check can hold one web address, for example a repository, a running app or a certificate. It is your own note: a tick never depends on it, the server never opens it, and the coach never sees it. Go checks that it is a web address: `http` or `https`, at most 2048 characters, and no user name or password in it. The finished path lists the links under "Your proof", and the downloaded file has them too.
- **Skills from your text**: in Setup and on Profile, the box for your background has the button "Find skills in my text". Write a few sentences there, or paste a CV or a cover letter of up to 2000 characters. The coach reads it and lists the skills of the skill list it shows, each with a guess of the level and the years, and with your own words that show it. A job counts too: "senior front-end developer" gives HTML, CSS and JavaScript. You tick the ones that fit and add them. They become normal rows of your list, where you can change the level and the years. Nothing is sent while you type: only the press sends the text, and the screen says so before. When the AI cannot answer, the same place lists the skill names that stand in your text, says that they are not from AI, and offers a retry when one can help.
- **Places to learn a module**: inside a module, "Find places to learn this" gives up to three pages from a web search. More under [AI coach](#ai-coach).

## AI coach

### What Claude is asked

The coach asks Claude for four things the rules cannot give:

| Call | What you get | Go file |
|---|---|---|
| **Explain a module** | The module explained with the skills you already have: what carries over, what is different, and what to do first | `internal/coach/explain.go` |
| **Suggest one skill** | One skill to add to your path, with a reason that fits you | `internal/coach/suggest.go` |
| **Find places to learn a module** (an extension) | Up to three pages from a web search, each with a reason that fits you. "Find other links" searches again and leaves out the pages you already got | `internal/coach/resources.go` |
| **Find skills in your text** (an extension) | The skills of the skill list that your background text shows, also under another name ("Postgres", "K8s") or through a job you have done ("front-end developer" shows HTML, CSS and JavaScript), each with a guess of the level and the years | `internal/coach/skills.go` |

The rules decide what is possible. Claude only picks and explains. Every call to Claude has a time limit, and Go checks every answer: for example, a suggested skill must be one the rules offered. An answer that fails the checks gets one more attempt, and Claude is told what was wrong with the first.

### Nothing is made up

**A link is never made up.** Finding resources takes two steps. First Claude searches the web, at most twice, and Go keeps the pages the searches found: only `https` addresses, each one once. Then Claude picks among those pages by number and says why each fits. Claude never writes an address, so every link on screen is one a search returned. The search gets names of skills and the topics of the module from the catalog, and nothing the learner typed. When a step fails, the answer is three ready-made web searches for the skill instead (kind `search`), marked as not from AI.

**A quote is never made up.** For "Find skills in your text", Claude gets your text and the names of the skill list, and nothing else of your profile. It answers per find with the number of a skill, one of three levels, a number of years and a quote. A job you have done shows the few skills nearly everyone in that job uses, four at most, and the quote is then the words that name the job. Years you give for a job count for every skill of that job that has no years of its own: the ones the job shows and the ones you name as work in it. Go checks every find: the skill is in the list and there only once, the level and the years fit a profile, and the quote stands in your text. Go then shows your own words from that place, so no sentence of the model reaches the screen. One find that fails these checks fails the whole answer. Nothing is added by itself: you tick what fits. When Claude fails, the rules look for the skill names as whole words: "Java" is not found in "JavaScript", "AWS S3" is not also "AWS", and "ReactJS" is React.js. They cannot tell a level, so such a skill starts as Working with 1 year. And they cannot read a job: a text that names no skill gives nothing.

**Other links.** "Find other links" sends the addresses of the links you already got for the module. Go leaves those pages out of what the new search found, so Claude cannot pick one again. The addresses are only compared in Go and never go into a prompt. When the search finds nothing new, or fails, the screen says so and keeps the links you have.

A web search is billed by Anthropic per search, on top of the tokens ($10 per 1,000 searches when this was written). One click runs at most two. Web search is on for a Claude account unless an administrator switched it off.

### It works without AI

When Claude is switched off, has no key, is too slow, not reachable or wrong, the same call still answers with status 200. The answer is then a basic one made by the rules, and it says so:

```json
{
  "source": "rules",
  "problem": { "code": "timeout", "message": "The AI coach took too long to answer.", "canRetry": true },
  "summary": "Your goal needs Golang. The module covers 4 topics and is done when its 4 checks are ticked.",
  "bridges": [],
  "firstStep": "Work toward the first open check: \"I finished the official Tour of Go\"."
}
```

`source` is `ai` or `rules`. `problem` is `null` for an AI answer. Its codes:

| Code | What happened | `canRetry` |
|---|---|---|
| `off` | the AI coach is switched off on this server | `false` |
| `no_key` | the server has no working key | `false` |
| `timeout` | Claude did not answer in time | `true` |
| `unavailable` | the call to Claude failed | `true` |
| `bad_answer` | the answer did not pass the checks | `true` |

`canRetry` says whether the same call can work the next time. It is `false` for `off` and `no_key`, which only change when the server starts again, and the screens then show no Retry button. To retry, send the same call again.

**To get AI answers**, sign in to Claude in your own terminal before you start the server: run `ant auth login`, or set the `ANTHROPIC_API_KEY` environment variable. The key is never a flag of this program, and it is never written to this repo, the database or the log. Start the server again after you sign in.

**Without a key everything still works.** The server starts, every screen can be used, and the coach answers with rules. Each coach answer then says "The AI coach has no working key on this server" (code `no_key`), and the server log says how to add a key. A key that Claude refuses is reported the same way.

**To see the fallback on purpose**, start the server with `-demo`. The screens then show the button "Make the next AI call fail" in the top bar (it sends `POST /api/debug/coach/fail-next`). The next call to Claude then fails, and Retry brings the AI answer back.

## API

Everything is JSON, apart from the file that `/path/export` sends. `{user}` is a short id you pick, for example `demo`: there is no login. Because of that, a call that changes something is refused when a browser sends it from a page of another site. `{skill}` is a skill id from the skill graph.

**Basics**

| Call | What it does |
|---|---|
| `GET /api/health` | says that the server runs, and whether `-demo` is on |
| `GET /api/skills?q=` | search the skill graph (no `q`: every skill) |
| `GET /api/goal-templates` | ready-made goals: roles, projects, stacks |
| `POST /api/goal-templates/compare` | how far each ready-made goal is for the skills in the body `{"skillIds": [1, 2]}`: the `hours` to learn what is missing, how many skills are `missing`, how many of the goal's skills you `have`, and which goal of each kind is the `closest` (the fewest hours); saves nothing |

**Profile and gap**

| Call | What it does |
|---|---|
| `GET /api/users/{user}/profile` | the saved skill profile |
| `PUT /api/users/{user}/profile` | save the profile; says what changed in the path, and the `hoursLeft` on it after the change |
| `POST /api/users/{user}/profile/preview` | what saving this profile would change, and the `hoursLeft` after it; saves nothing |
| `GET /api/users/{user}/gap` | missing skills for the saved goal, each with its `hours`, and the `hours` of all of them together. With `?skip=12,34` (ids of skills you leave out), `listHours` is the total without those |
| `POST /api/users/{user}/gap` | missing skills for a profile that is not saved yet |
| `DELETE /api/users/{user}` | start over: forget the profile, the path and the progress of this user |

**Path**

| Call | What it does |
|---|---|
| `GET /api/users/{user}/path` | the path: modules, progress, what comes next, `hoursTotal` and `hoursLeft`, and `done` (true when every module is done). Each module has its `hours` and `hoursLeft`. `pace` is `null`, or your hours a week with the `weeks` the rest of the path takes (rounded up) and the day they end (`finishBy`, counted from today). `proof` lists the checks that have a link |
| `PUT /api/users/{user}/path` | make the path from a list of skills |
| `PUT /api/users/{user}/path/pace` | say how many hours a week you study: `{"hoursPerWeek": 6}`, a whole number from 1 to 80, or 0 to take the pace away; answers with the path |
| `GET /api/users/{user}/path/export` | the path as a Markdown file to download. The `Content-Disposition` header names it, for example `my-path-go-backend-developer-2026-12-06.md`. Status 404 with the code `no_path` when there is no path yet |

**Modules and checks**

| Call | What it does |
|---|---|
| `POST /api/users/{user}/path/modules` | add a module |
| `DELETE /api/users/{user}/path/modules/{skill}` | remove a module (its ticks are kept) |
| `GET /api/users/{user}/path/modules/{skill}` | one module: what to learn and its checks, each with its `link` (`null` when it has none) |
| `POST /api/users/{user}/path/modules/{skill}/start` | start a module |
| `PUT /api/users/{user}/path/modules/{skill}/checks/{n}` | tick or untick check `n` |
| `PUT /api/users/{user}/path/modules/{skill}/checks/{n}/link` | put a link on check `n`, or replace the one that is there: `{"url": "https://example.com/my-work"}`; answers with the module |
| `DELETE /api/users/{user}/path/modules/{skill}/checks/{n}/link` | take the link off check `n`; answers with the module |
| `POST /api/users/{user}/path/modules/{skill}/done` | mark a module done; says what opened up, what comes next, and whether the path is now done (`pathDone`) |

**Coach**

| Call | What it does |
|---|---|
| `POST /api/users/{user}/path/modules/{skill}/explain` | the coach explains a module with the skills you have |
| `POST /api/users/{user}/path/modules/{skill}/resources` | the coach finds pages on the web to learn a module from, or ready-made searches when the AI cannot; the optional body `{"exclude": ["https://go.dev/tour/"]}` lists links you already got, and the answer has no resources when the search finds nothing new |
| `POST /api/users/{user}/coach/suggestion` | the coach suggests one skill to add; the optional body `{"exclude": [1, 2]}` lists skills you said no to |
| `POST /api/users/{user}/coach/skills-from-text` | the coach finds the skills of the skill list in a text: `{"text": "...", "have": [1, 2]}`. The text has 20 to 2000 characters. `have` lists the skills already in your list: they are left out and counted in `alreadyInList`. Each of the `skills` has a `level` and `years` (the guess of the AI, `null` from the rules) and a `quote` from your text. Twelve at most, in the order of the text. It reads nothing from the saved profile and saves nothing |
| `POST /api/debug/coach/fail-next` | only with `-demo`: makes the next AI call fail |

To take a suggestion, add it as a module with `{"skillId": 97, "source": "coach"}`.

A failed call answers with `{"error": {"code": "...", "message": "..."}}` and status 400 (bad input), 403 (sent by a page of another site), 404 (not found), 405 (the path exists, but not with that method; the `Allow` header names the methods it takes) or 409 (the module still has open checks). A link that Go refuses has the code `bad_link` and, when Go can name the problem, a `reason`: `empty`, `not_web` or `too_long`. The coach calls do not fail when the AI does: see [AI coach](#ai-coach) above.

## Tests and checks

| What | Command | Run it from |
|---|---|---|
| Go tests | `go test ./...` | the repo folder |
| Go checks | `gofmt -l cmd internal`, `go vet ./...`, `staticcheck -checks=all ./...` | the repo folder |
| Screen tests | `npm test` | `web/` |
| Screen checks | `npm run lint`, `npm run typecheck` | `web/` |

The Go tests need no key and no network: they talk to a stand-in for the Claude API. One of them (`TestRunWithoutAKey`) runs the whole program with no key and checks that the five core capabilities still answer.

`gofmt`, `go vet ./...` and `staticcheck -checks=all ./...` (version 2026.2.2) report nothing.

## Layout

```
cmd/server/            start-up only
internal/skillgraph/   loads skills.json: look-ups, parents, children, search
internal/catalog/      hand-written content: goal templates, stages, checks
internal/learning/     the rules: profile, gap, path, progress
internal/coach/        AI coach: asks Claude, checks the answer, falls back to rules
internal/export/       writes the path as a Markdown file
internal/sqlite/       saves and loads data
internal/httpapi/      routes and JSON in and out
internal/webui/        serves the built screens
web/                   React screens: src/features/<feature> holds api, hooks, components, routes
docs/screenshots/      the pictures of this README
agent-logs/            the session logs of the coding agents, as cleaned copies
skills.json            the given skill graph, unchanged
STACK_TIERS.md         the given stack tiers table, unchanged
CHALLENGE.md           the challenge brief (the starter kit's README, unchanged)
.worklog/README.md     decision log
AGENTS.md              rules for the coding agent
```

## Hackathon files

| File | What it is |
|---|---|
| [Demo video](https://youtu.be/wGJeBZGmnNk) | a screen recording of 2:53 that shows the five core capabilities and the extensions working, with the AI failing once on purpose |
| [.worklog/README.md](.worklog/README.md) | the decision log: every big decision, when it was made and the commits that carry it out |
| [AGENTS.md](AGENTS.md) | the rules the coding agent works by in this repo |
| [agent-logs/](agent-logs/README.md) | the session logs of the coding agents: every Claude Code session and the one Codex review. They are cleaned copies, with no keys, mail addresses, local paths or account ids |
| [CHALLENGE.md](CHALLENGE.md) | the challenge brief, unchanged |

## Status

The five core capabilities work end to end, on screen and over the API.

- [x] Skill graph loader (`internal/skillgraph`)
- [x] Catalog of goal templates and module content (`internal/catalog`)
- [x] Rules: profile, gap, path, progress, profile change (`internal/learning`)
- [x] Storage in a SQLite file (`internal/sqlite`)
- [x] HTTP API (`internal/httpapi`) and the server program (`cmd/server`)
- [x] AI coach with a time limit, checked answers and a rule-based fallback (`internal/coach`)
- [x] Screens (`web/`), served by Go (`internal/webui`)
- [x] Extension: the coach finds pages on the web to learn a module from (`internal/coach`)
- [x] Extension: a weekly pace says about when the path could be finished (`internal/learning`)
- [x] Extension: every ready-made goal says how far it is from your skills (`internal/learning`)
- [x] Extension: the path can be downloaded as a text file (`internal/export`)
- [x] Extension: a check can hold a link to your work, as proof (`internal/learning`)
- [x] Extension: the coach reads your background text and finds the skills in it (`internal/coach`)
