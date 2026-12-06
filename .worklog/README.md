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
| Interface (API, CLI, UI, other) | JSON API, with React screens on top. The Go server serves both |
| Coding agent(s) and model(s) | Claude Code with Claude Sonnet 5.5 and Claude Fable 5.2. Codex for one review of the code (see "Anything else") |
| LLM used in the agent feature | Claude through the official Go SDK. The model is a setting: `claude-opus-5-5` unless changed |
| Extensions built, if any | The coach finds pages on the web to learn a module from (D11); a weekly pace, a comparison of the ready-made goals, the path as a file to download and a link as proof on a check, all rules with no AI (D13); the coach reads the background text and finds the skills in it (D14) |

## Decisions

The ids follow the order in which the entries were written. D4 and D6 to D9 were decided earlier than their place in the list: the **When** field says on which day.

### D1. Build the backend in Go
- **When:** day 1
- **Area:** architecture
- **Context:** my home stack is front-end (React and TypeScript). The stacks open to me were Java, Kotlin and Go. I had not built a backend in any of them, and I had under five days.
- **Options considered:** Java with Spring Boot; Kotlin with Ktor or Spring; Go with its standard library.
- **Choice:** Go.
- **Why:** it is a small language, so I can learn enough of it in the time. The formatter and the code checker come with it, which helps me write it the Go way. The HTTP server and the test tools are in the standard library, so there is no framework to learn. Timeouts and errors are written out in the code, which fits the scored part about a failing LLM call. Trade-offs: no classes, repeated error checks, and a real risk that I write TypeScript in Go.
- **Agent's role:** I asked the agent to compare the three stacks for my case. It recommended Go, and I agreed after reading the trade-offs. The agent guide (`AGENTS.md`) now has a rule against TypeScript habits in Go.
- **Commits:** `e1bac00`
- **Looking back:** Go was learnable in the time: the whole service was built on day 2, after one day of planning. The language was not the hard part. Backend habits were. The review (see "Anything else") found things a front-end developer does not think about: any other website open in the same browser could call my API, a `null` body was saved as an empty profile, and a read waited for a write lock. Each fix was short, and two were one call into the standard library. Next time I ask for such a review right after the first working version.
### D2. Group the Go code by job, and use the standard-library router
- **When:** day 2
- **Area:** architecture
- **Context:** I needed a structure that Go developers call normal, and that I could follow coming from React projects grouped by feature.
- **Options considered:** one package for everything; layers by type (controllers, services, repositories); one folder per feature, as in my React projects; full hexagonal layers; packages by job under `internal/`. For HTTP: the Gin framework or the standard library.
- **Choice:** `cmd/server` plus `internal/` packages by job: `skillgraph`, `catalog`, `learning` (the rules), `coach`, `sqlite`, `httpapi`. Files inside a package are named by feature. Routing uses the standard library.
- **Why:** this is the layout in Go's own guide, and the compiler keeps `internal/` private. The rules package imports only the two data packages, so it can be tested alone. The standard router matches methods and path parts since Go 1.22, which is enough for about 20 routes. I did not take feature folders because the features change each other (profile, then path, then progress), and Go does not compile two packages that import each other. Trade-off: one feature is spread over three packages.
- **Agent's role:** I asked the agent to research layouts that are popular in Go and to recommend one. Its first explanations were too abstract for me, so I made it explain again with pictures and a walk-through until I could follow one request from start to end. Then I challenged it: my React code is grouped by feature, so why not here? It compared both, and I decided to keep packages by job.
- **Commits:** `e1bac00`, `f091f69`, `60010bd`, `eadaab4`, `b4c92ab`
- **Looking back:** it held. The rules still import only the skill graph and the catalog, so their tests run with no server, no database and no model. The trade-off was real: one small behaviour often meant edits in two packages. "One of these first" needed the catalog loader and the path rules, and declined suggestions needed the rules and the HTTP layer.
### D3. Write a small catalog by hand for what the skill graph lacks
- **When:** day 2
- **Area:** data
- **Context:** the given skill graph has only an id, a name and a parent for each skill. A learning path also needs an order, stages, what to learn, and a way to tell that a step is done.
- **Options considered:** let the LLM write the module content when it is asked for; use only the parent links of the graph; write a catalog file by hand for the common skills and give every other skill a general module.
- **Choice:** a hand-written `catalog.json` that is built into the binary: 8 goal templates and 21 modules, each with a rough number of hours. Go adds the hours up: for the path, for what is left, and for the list in the setup when a skill is left out. It uses skill names, not ids, so people can read it. Every other skill gets a general module made from its name. A parent in the graph becomes a "learn this first" link, except for group labels such as DevOps.
- **Why:** the path must work with no AI at all, because the failing LLM call is scored and a judge may run the service without a key. Fixed content is also easy to test. Trade-offs: the 79 skills without an entry get thin content, and the catalog is one opinion, not a standard.
- **Agent's role:** the agent proposed the file format and drafted the entries. The checks sit on each module because I had told it earlier that progress belongs to the module, not to a page of its own. The loader checks every name against the graph and refuses loops in the order, so a typo fails the tests.
- **Commits:** `06a966e`, `8598129`, `f9a6c40`, `eadaab4`
- **Looking back:** the hours came late. The README of the kit does not ask how long a path takes, but the challenge page does ("the steps to get there, and how long they'll take"). I only saw it on day 2, when I had the agent read the challenge page and the organizers' answers again and compare them with what we had built. Because the content was already a file written by hand, the fix was small: one number per module, added up in Go, with no AI. Next time I compare the build with every source of the requirements on day 1.
### D4. Progress belongs to each module, and the order is advice
- **When:** day 2
- **Area:** rules
- **Context:** the first designs had one page each for profile, gaps, path and progress, and one "current step". I study several things at once, and progress on a page of its own made no sense to me.
- **Options considered:** a line of steps with one current step and locked later steps; a strict graph where a module opens only when the ones before it are done; a status on every module, with "better after X" shown as advice.
- **Choice:** every module has its own status (not started, in progress, done) and its own checks. Any number can be in progress. "Ready" and "waits for" are worked out from the catalog and shown as advice: nothing is locked. A module can be marked done only when all its checks are ticked, and the reply says what opened up and what to do next.
- **Why:** this is how people really learn, and a lock would only make them lie to the tool. Trade-off: "what comes next" is a list and not one answer, so the rules give it an order: modules in progress first, then the ones that just opened.
- **Agent's role:** the agent's first designs all used the four requirements as navigation pages. I rejected that and described the model I wanted. The agent repeated it back and I confirmed it. Here it turned the model into rules and tests, with one test that walks through the whole demo story.
- **Commits:** `142fa56`, `eadaab4`
- **Looking back:** the model held. The weak spot was the advice: the catalog said that REST API comes after every language, so in a path with Go and Python it waited for both. The review found it. The catalog now has "one of these first" links, where one finished alternative is enough. Wrong advice is worse than none, so next time I test the order with a path that holds more skills than its goal needs.
### D5. A profile change re-pieces the path, with a preview first
- **When:** day 2
- **Area:** rules
- **Context:** the brief asks what happens if the path changes. A learner can change the goal, learn a skill somewhere else, or remove a module.
- **Options considered:** build the path from zero on every change; never touch a path once it exists; compare the old and the new path skill by skill and keep the progress.
- **Choice:** work out the new gap and compare by skill. Done modules stay. Modules the learner added by hand or took from the coach stay. Modules the learner removed stay out until they add them again. Anything else that is no longer needed is set aside, not deleted, so its ticks come back if it returns. The learner sees New, Out and Stays before anything is saved.
- **Why:** losing ticks after a goal change is the fastest way to lose trust, and the learner's own choices should win over the planner. Trade-off: a path can hold done modules that the new goal does not need.
- **Agent's role:** "finished blocks stay" and "preview first" come from the design I chose. The agent filled in the edge cases, for example that a module removed by hand stays out even when a new goal needs it.
- **Commits:** `142fa56`, `eadaab4`, `f8ecc83`
- **Looking back:** "the learner's choices win" was the right rule, but I had not listed every way a learner makes a choice. Bringing back a module that had left the path is one, and the next profile change set that module aside again. On the screen, Save could be pressed while the preview still answered an older version of the form. The review found both, and both have a test now. Next time I list the learner's actions first and write one test for each.
### D6. React shows the screens, Go owns every rule
- **When:** day 1
- **Area:** interface
- **Context:** I am a front-end developer and any interface is allowed, but the five capabilities must live in the assigned stack.
- **Options considered:** an API only; HTML pages made by Go templates; React screens on top of the Go API.
- **Choice:** React screens that only show what the Go API returns and send clicks. No rule lives in the browser. The Go server also serves the built screens, so one address runs everything.
- **Why:** the video must show the capabilities on screen, and React is where I am fast. An organizer confirmed in the hackathon chat that layers on top may use any tech. Trade-off: two toolchains, and the screens must be built once (Node) before Go can serve them. The built files are not in the repo.
- **Agent's role:** the agent first advised plain pages made by the server, without React. I showed it the organizer's answer and overruled it.
- **Commits:** `00c7351`, `a22c7c0`
- **Looking back:** the split held. Every finding of the review on the screens was about a button or about timing, and none was a rule that had moved into the browser. The cost is the one named above: Node is needed once to build the screens. Without it the API still runs, and the start page says what is missing.
### D7. The "Patchwork" design: the path is a quilt of modules
- **When:** day 2
- **Area:** interface
- **Context:** I had the agent explore several design concepts in separate sessions and then rank them.
- **Options considered:** a plain list of steps; a metro map with one line per goal; a quilt with one block per missing skill.
- **Choice:** the quilt. Each missing skill is a block, each ticked check sews one more round into it, and the only navigation is My path and Profile. Time is drawn the same way on every screen: a clock for a whole path or list, and a short bar for one module (a full bar is 40 hours).
- **Why:** it shows the status of every module at a glance, and a goal change becomes visible: blocks leave, arrive or stay. Trade-off: more front-end work than a list.
- **Agent's role:** the agent ranked another concept first. I chose this one, and noted two weak points to fix while building: "later" blocks are too faint, and the order is hard to see. Both are fixed in the build: stronger outlines, a number on every block and a "Next up" list.
- **Commits:** `a22c7c0`, `32faee2`, `f9a6c40`
- **Looking back:** the picture works, the words did not. I had to look up the word "quilt" myself, so on day 2 the text of the screens changed to plain words (path, module, check). The look stayed.
### D8. The AI coach sits on top of the rules and has a rule-based fallback
- **When:** day 2
- **Area:** agent feature
- **Context:** the agent feature is scored, including when an LLM call fails. A judge may run the service with no key at all.
- **Options considered:** let the LLM build the path; an LLM chat as the main interface; rules build everything and the LLM adds help in place.
- **Choice:** the rules build the gap and the path, and list which skills may be suggested. The coach asks Claude to explain a module with what the learner already knows, and to pick one skill from that list. Every call has a time limit (20 seconds unless changed), Claude must answer in a fixed JSON shape, and Go checks the answer. A bad answer gets one more attempt. On failure the same call answers with rules and says why. It offers a retry only when a retry can help, so not when the server has no key.
- **Why:** the product never depends on the model being up, and a wrong answer cannot change the path unchecked. Trade-offs: the AI part looks smaller than in a chat-first product, and a learner with no key waits about a second before the rule-based answer shows. Later I asked whether to support other AI providers, so that a judge could use any key. I kept Claude only: one client that is tested well is worth more than several that are not. Instead, "no key" became a normal state with its own message, and one test runs the whole program without a key.
- **Agent's role:** the agent proposed this split in the plan and I accepted it. While building, it read the source of the Claude SDK instead of guessing its calls, and a test against a local stand-in for the Claude API caught one wrong guess (which header carries the key). The agent is not meant to get the key: I paste it into my own terminal, and the agent then tests the running service. Twice I pasted the key into the chat by mistake. The agent did not use it, and the published logs show it as removed. The first such test showed one explanation in four thrown away for being too long. Now the prompt states a length for each part, and a second attempt is told what was wrong with the first. The SDK keeps its "no credentials" error type internal, so the agent matches its text, and a test fails if that text changes. A chat that can act on the path may follow as an extension, on the same checked actions.
- **Commits:** `4fbe3be`, `f712af7`, `b83f7d0`, `0103ac8`, `ba140f5`, `eadaab4`, `84c9994`
- **Looking back:** the fallback paid off during the build: the agent tested the screens on a server with no key, and every one of them worked. What I underestimated is how much checking the code around a model needs. The review still found an answer that was accepted with text after its JSON, an error log that could repeat what the provider wrote, and a coach with nothing left to suggest after 12 refusals although more skills were there.
### D9. SQLite in one file for storage
- **When:** day 2
- **Area:** data
- **Context:** a judge must be able to run the service locally with little effort, and the data per learner is small.
- **Options considered:** SQL Server; MySQL; PostgreSQL in Docker; SQLite in one file.
- **Choice:** SQLite through Go's standard `database/sql` package, behind a small save-and-load interface.
- **Why:** nothing to install, no password to keep out of the repo, one command to run. The rules do not know the database, so it can be swapped. Trade-offs: one writer at a time, and not what a large service would use.
- **Agent's role:** the agent picked SQLite. I stopped it before it built the storage and asked why not SQL Server or MySQL, and whether SQLite would hold for the extensions I plan (MCP, RAG, a chat that acts on the path). It compared them and I agreed.
- **Commits:** `a1d36fb`, `eadaab4`
- **Looking back:** for a judge it held: one command, no Docker, no password. The mistake was a setting. To keep two saves apart, every transaction took the write lock as it began, so a plain read waited for a save in progress. The review found it, and reads now run in read-only transactions. The larger extensions (MCP, RAG) are not built, so whether SQLite holds for them is still open.
### D10. The screens use the React structure I know
- **When:** day 2
- **Area:** interface
- **Context:** the screens are not the scored stack, but they must not hide rules, and I must be able to change them fast before the video.
- **Options considered:** one page with API calls inside the components; the structure I use for React apps (one folder per feature, hooks hold the logic, server data lives in a query cache, small stores for what is open on screen).
- **Choice:** the second. A component reads from a hook, and the hook calls the Go API. The browser does not work out anything Go already answers: the order, what is ready, what a change does to the path.
- **Why:** I can read and fix it quickly, and the split of D6 stays visible in the code. Trade-off: more files than a small demo needs.
- **Agent's role:** I told the agent to follow my React conventions, which I keep as an agent skill. It wrote every file by hand and did not run or copy the generator script of that skill, because of the rule about earlier own code. It kept the texts in English only, all in one translation file.
- **Commits:** `a22c7c0`
- **Looking back:** it kept the fixes small. Most findings of the review on the screens were in one hook, one store or one pure function, and the tests sit next to them (171 tests in 27 files by the end of day 3). The cost is the number of files: 192 under `web/src` for an app with two pages in its navigation.
### D11. Extension: the coach finds learning resources with a web search, and cannot make up a link
- **When:** day 2
- **Area:** extension (agent feature)
- **Context:** the five capabilities ask for a path and for progress, not for teaching. A module said what to learn, but not where. I asked whether the app could find resources.
- **Options considered:** write links by hand for 100 skills; let the LLM name links from memory; let the LLM search the web and answer in one call; search first, then let the LLM pick from the found pages by number.
- **Choice:** the last. Claude searches the web with its own search tool, at most twice. Go keeps the pages the searches found: only `https`, each once. Then Claude picks up to three by number and says why each fits the learner, and Go checks the picks. The search gets names of skills and the topics of the module from the catalog, and nothing the learner typed. On failure the same call answers with three ready-made web searches for the skill. Added on day 3: a "Find other links" button. The screen sends the addresses already shown, and Go leaves those pages out of what the new search found. The addresses are only compared, and never go into a prompt.
- **Why:** an LLM that writes links from memory can write one that does not exist. Here a shown link is always one a search returned. It works for every skill, with no content to keep up to date. Trade-offs: two model calls, so it takes about 6 to 13 seconds; a search costs money; and the pages are only as good as the search, so some come from little-known sites.
- **Agent's role:** I asked if it would be effective. The agent said yes, named the risk of made-up links and proposed this design. The Claude docs do not say whether a JSON answer works in the same call as a web search (a search always adds citations, and those are refused with JSON answers). So it split the search and the pick into two calls instead of guessing. It tested through my running server, where I hold the key: 12 runs, 11 with AI, and one that hit the time limit and fell back as designed. The live runs showed two flaws that it fixed: a reason named a check by its number, and the search did not know my goal, so for PostgreSQL it found Node.js pages instead of Go ones. The button of day 3 was my idea. The agent said it fits the links but not the other two answers (a suggestion already has "Not now"), and built it. It tested the Go rule with a stand-in model and the screen with stand-in answers. Then I restarted my server and it ran three searches in a row for one module: about 7 seconds each, nine links, none twice, and the later ones were courses, videos and exercises.
- **Commits:** `742b16d`, `3f4d611`, `0fbeed5`
- **Looking back:** the design held: a link on the screen is always one that a search returned, and the wait of 6 to 13 seconds is the price. One sentence of this entry was wrong. It said the search gets names of skills only, but it also gets the topics of the module from my catalog. The review found it. Nothing the learner typed is sent, which was the point, and the entry and the README now say what really happens. Next time I check a privacy claim against the code before I write it down.
### D12. A finished path gets its own screen
- **When:** day 2
- **Area:** interface
- **Context:** finishing the last module only changed one line of text, and My path then showed a "Next up" list with nothing in it. I asked for a screen that shows the whole result.
- **Options considered:** keep the line of text; confetti over the normal page; a short moment in the module dialog, then My path in a finished look.
- **Choice:** the last. Go says when a path is done: it has modules and all of them are done (`done` in the path answer, `pathDone` after "Mark done"). The dialog then shows every module joining into one picture. My path shows the skills of the learner's profile next to what they learned, and two ways on: add a skill, or set a new goal. When a module is added or opened again, the normal page is back.
- **Why:** the end of the path is what the learner works for, and it shows start, result and next step on one screen. The browser still decides nothing. Trade-offs: a second look of the main page to keep working, and animation that is switched off for people who ask their system for less motion.
- **Agent's role:** I raised it as an idea. The agent had a separate design session draw it, showed me the pictures, and built it only after I said yes. Its browser test found two flaws that it fixed: the page stayed scrolled down after the moment, and a stage with two lines of squares lost its striped filling.
- **Commits:** `a177e61`, `f8ecc83`
- **Looking back:** one label on this screen was not true. It said "Skills you started with", but Go stores the profile as it is now, not as it was on the first day, so a skill added later counted as a starting skill. The review found it. I changed the words to "Skills in your profile" and did not add storage for the first-day profile. A text on the screen is a claim too, and next time I check it against what the service stores.
### D13. Extensions as rules with no AI: a weekly pace, a comparison of goals, a file to download, a link as proof
- **When:** day 3: the pace and the comparison first, the file and the link later that day
- **Area:** extension (rules)
- **Context:** the five capabilities were built and tested. Extensions give no points and only break a tie, so I asked the agent for ideas that fit the product and are not overkill.
- **Options considered:** a weekly pace ("I can study 6 hours a week"); a comparison of the ready-made goals; a file of the path to download; a link as proof on a check; a coach that reads the experience text; the larger ones I planned on day 2 (a chat that acts on the path, an MCP server, RAG).
- **Choice:** the first two. Pace: the learner gives whole hours a week, from 1 to 80. Go answers how many weeks the rest of the path takes, rounded up, and the day they end. It is worked out again on every read, so a ticked check moves the day. Comparison: Go runs the gap analysis against all 8 ready-made goals for the skills in the form, and marks the goal with the fewest hours of each kind. Added later on day 3, the next two of the list. Download: Go writes the path as one Markdown file (goal, progress, hours, the pace if set, every module with its checks), and the browser only saves it. Proof: a check can hold one web address, as the learner's own note of the work. Go checks its form and stores it. A tick never depends on it, the server never opens it, and it never goes into a prompt.
- **Why:** both answer a question a learner has ("when am I done?", "which goal is nearest?") with numbers the service already holds: the hours and the gap. So they are small, need no key, and cannot fail the way a model call can. Trade-offs: the day is only as good as the rough hours; the comparison counts which skills you have, not how well you know them (the same rule as the gap); and one more table in the database. The file and the link follow the same reasoning: the learner keeps something from the path, and nothing new can fail. Go only checks the form of a link, because a server that opens any address a learner types can be sent anywhere. An address with a user name or a password in it is refused, so no secret is stored. Trade-off: a link proves nothing by itself, and the screen says that nothing opens it. I left out the three larger ideas: there was no time to build and test them safely, and an extension only breaks a tie.
- **Agent's role:** the agent listed five ideas and recommended these two, and I told it to build them. It kept the rules free of the clock: the HTTP layer passes the day in, so a test can stop it on one day. The pace has its own table, so a database file from before opens without a migration, and a test opens such a file. It checked its tests by breaking three rules on purpose: each time a test failed. When it began to plan the screens itself, I stopped it: the design session that drew the other screens designs these two first, and the agent builds what comes back. Later that day I told it to build the next two, again from notes of the design session. A test with a stand-in model shows that a link never reaches a prompt, and the agent checked that test by putting a link into a prompt on purpose: the test failed.
- **Commits:** `f41cf87`, `9cec63d`, `e6cb0c7`, `4c35c6e`, `0fbeed5`
- **Looking back:** the design came back with a rule I had not thought of: the further away the last day is, the less exact the screen says it ("13 December", "May 2027", "2030"), so rough hours do not read like a promise. The agent built both screens from the design notes in one pass. Its test in the browser found one gap in the notes: after a failed load, "Try again" showed the old numbers for a moment. It now shows the loading bars. The hours on a goal leave out ticked checks, so Profile can say 176 hours where My path says 126. A line above the goals says so. Later that day the notes for the file and the link were again enough to build both in one pass. The test in the browser found what a picture cannot show: Escape in the link form closed the whole module window, because the window hears the key before the form does. Now one press closes one thing.
### D14. Extension: the coach reads the background text and finds the skills in it
- **When:** day 3
- **Area:** extension (agent feature)
- **Context:** a learner fills the skill profile by picking skills one by one from a list of 100. Many people already have a text about themselves, such as a CV or a cover letter. The profile has a box for a text like that, and it did nothing for the list of skills.
- **Options considered:** leave it, since the picker works; find skill names in the text with rules only; upload a CV file and read it; let Claude read the text of the box and suggest skills, which the learner then picks.
- **Choice:** the last, with the second as its fallback. The learner presses "Find skills in my text". Claude gets the text and the names of the skill list, and answers per find with the number of a skill, one of three levels, a number of years and a quote. Go checks every find: the skill is in the list and there only once, the level and the years fit a profile, and the quote stands in the text. Go then cuts the quote out of the learner's own text, so no sentence of the model reaches the screen. The answer has at most 12 finds, in the order of the text, without the skills already listed. Nothing is added by itself: the learner ticks the finds that fit. On failure the same call answers with the skill names that stand in the text as whole words, with no level and no quote.
- **Why:** reading free text is what a model is good at and rules are not: it knows that "Postgres" is PostgreSQL, and it can tell "I wrote Go" from "I want to learn Go". The fallback is a natural one here, because names in a text can be found by rules, only less well. Trade-offs: the text goes to the model, so the screen says so before the press and sends nothing while the learner types; the level and the years are a guess, and the screen calls them that; the rules find "ReactJS" but not "React", because they take no plain word for a skill ("next" and "express" are English words too). No file upload: a pasted text does the same job with no file handling.
- **Agent's role:** this idea was on the agent's list of day 3 (see D13). I told it to build it and to handle its failure well. The design session had already drawn it with its failure states, so the agent built from those notes. That the model only points at a place in the text, and Go cuts the words out, was the agent's proposal. Its tests with a stand-in model cover every reason for the fallback and every check, and one test reads the log to show that neither the learner's words nor the model's get into it. It tried every state of the screen on a server with no key. Then, after I said yes, it ran the real model through my server three times with texts it made up: a text of three sentences, a cover letter with two of its skills already in the list, and the Profile screen up to "Add", without saving. The rule for a job came out of my own try: I asked why my sentence gave nothing, the agent explained the rule it had written and proposed the change, and I said yes.
- **Commits:** `f2860c0`, `8d5c221`, `4c89c9b`, `0fbeed5`, `e777ba2`
- **Looking back:** the three runs with the real model went as hoped. The three sentences gave five skills in about 3 seconds, the cover letter twelve in about 5. The model read "Postgres" as PostgreSQL and "K8s" as Kubernetes, gave "a little Terraform" the level basic, and left out Go ("I want to learn Go next") and React ("I have never used React"). The two skills already in the list did not come back. Two things to know. A find the model gives no years goes into the list with 0 years and the learner sets them. And one quote that is not in the text throws away the whole answer of the model, with its good finds. No run hit that. I kept the rule, because the other coach answers work the same way and the second attempt is told which find to fix. Then I typed my own first sentence, a job with years and no skill, and the coach found nothing: it was told to take only what the text names. That was right by the rule and wrong for the learner, because it is the sentence many people write first, and the example text in the box was like it. The coach may now also take the few skills nearly everyone in a job uses, four at most, with the words that name the job as the quote, and none that is one choice among several, such as React.js. With the real model my sentence then gave HTML, CSS and JavaScript as strong with 6 years. A text with two jobs gave one skill for each job next to the skills it named, and nothing for a job the writer only wants. Later on day 3 I practised for the video with a text that also names React, TypeScript, REST APIs and Docker. Those four came back with 0 years, next to 6 years for the three skills the text never names. The agent explained its rule, and I said that made no sense. Years of a job now count for every skill of that job that has none of its own (`e777ba2`). After my yes, two runs with the real model: my text gave 6 years for all seven skills, and a text with its own years kept them.

## Anything else

- No login. The user id in the URL picks whose data is used (the demo uses `demo`). This is a shortcut for the five-day window: a real service would put sign-in in front of the API. With no login there is no logout either, so the Profile page has **Start over**: it forgets the learner, and the first visit can be done again.
- No key is stored. The Claude client reads it from the environment or from the sign-in of Anthropic's command-line tool. The coach does not log the question it sends or the text of the answer it gets, because both can repeat what the learner wrote about themselves.
- On day 2 a second coding agent (Codex) reviewed the finished code and made 17 comments. I had the first agent judge each comment before it changed anything: 15 led to a fix, one was half right (D11: my text was wrong, not the code), and one I did not follow. That one asked to clear the coach's advice whenever a check is ticked, which throws away an answer that cost money; the advice stays until the profile changes. "The review" in the "Looking back" lines means this one. On day 3 the agent read an organizer's answer in Slack (they also score how the code reads to someone fluent in the stack) and proposed to read the Go code added after that review once more. I said yes. gofmt and go vet were clean and it found no bug, only small things: one limit named unlike the others, one row type used for two tables, one helper written twice (`0fbeed5`). After that, staticcheck with every check switched on reported nothing.
