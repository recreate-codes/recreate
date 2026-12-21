# PRD: Project page

| | |
| --- | --- |
| Area | Learning site |
| URL | `/<challenge>` |
| Status | Shipped (6c1880a; progress in deeead0; submissions list in 4308485; "Visited" tag removed in cc1aab9) |
| Related | [Stage page](04-stage-page.md), [Progress sync](10-progress-sync.md), [Code submissions](15-code-submissions.md) |

## Summary

The home of one challenge: what you'll build, the full curriculum as modules and stages, how to
start in the terminal, and, for signed-in learners, which stages they've passed, where they are,
and the code they've submitted.

## Goals

- Give a clear map of the whole challenge.
- Make it easy to start (stage 1 and the terminal commands) or resume (the current stage).
- Show progress per module and per stage.
- Support more than one attempt per challenge (for example, the same challenge in Go and in Python).

## Non-goals

- Running code or tests in the browser.
- Social features (leaderboards, comments).

## User stories

- As a new learner, I want to see all the modules and stages and know how to start.
- As a learner, I want to see which stages I've passed and which one I'm on now.
- As a learner doing the same challenge in two languages, I want to switch between them.
- As a learner who isn't signed in, I still want a Resume button that takes me to the stage I last read.
- As a Pro learner, I want to see the code I've submitted for this challenge.

## Experience

**Header area**
- Breadcrumb "Catalog / <system>".
- Icon, "Build <system>" with its kind, summary, and chips (difficulty, "N modules · M stages", languages).
- Progress line (signed in): bar, "`<n> of <N> stages passed in <Language>`" or "Finished all N
  stages in <Language>", and a language switch when there's more than one attempt.
- Buttons: **Start building** (stage 1). When there's a stage to resume, **Resume · Stage N: <title>**
  becomes the main button and Start turns into a secondary "Start from stage 1".
- Note when signed out: "**Sign in** to sync the stages you pass in your terminal."
- Note when signed in but nothing is synced: "No synced progress yet. Run `recreate login` once, then `recreate test` in your project folder."

**Main column**: one block per module, with "Module i · n / m" (green when the module is
complete), the module name and summary, and its stages as rows. Each row shows a tick circle, the
stage number (2 digits), title, difficulty chip, and a "Current stage" tag on the current row.
Passed rows have a green filled tick and dimmed titles. The current row is highlighted with a blue
left edge. Tick circles only appear once the learner has some progress.

**Sidebar** (stays in view while scrolling):
- "Start in your terminal" with `recreate init <id>`, `cd recreate-<id>-<language>` and `recreate test`,
  a hint about `--language`, and an Install link.
- **Your submissions** (when there are any): up to 10 newest, each showing the stage title and
  "<Language> · <date>", linking to the submission.
- About: the challenge's long description.

## Requirements

| ID | Requirement | Acceptance criteria |
| --- | --- | --- |
| PP-1 | The curriculum comes from the challenge content, grouped by module in module order and stage order | Stages with no module or an unknown module go into a trailing "Stages" group. Empty modules are hidden |
| PP-2 | **Resume, signed out**: uses the last stage page opened in this browser | Open stage 7, come back, and you see "Resume · Stage 7: Expiry" |
| PP-3 | **Resume, signed in with progress**: uses the server's current stage. No Resume once finished | |
| PP-4 | A stage counts as passed when the server lists it as completed for the chosen attempt | Ticks match the CLI's results |
| PP-5 | Language switch: one button per attempt, "<Language> · <passed count>". The chosen one is remembered in this browser | Reloading keeps the choice. The catalog and stage pages use the same choice |
| PP-6 | Submissions list shows only the learner's own, newest first, at most 10, and stays visible after Pro ends | |
| PP-7 | No "Visited" marking. The browser keeps only the last opened stage, and the old visited list is deleted when the page loads | There's no "Visited" tag anywhere |
| PP-8 | The page shows the static content first, and progress fills in without moving the layout much | |

## Edge cases

- Progress exists but the learner picked an attempt that has since been deleted: fall back to the most recent attempt.
- Learner finished: no Resume button, "Start from stage 1" stays as the secondary button, and the progress text says Finished.
- Storage is disabled in the browser: Resume while signed out silently doesn't appear.

## Metrics

- Resume click-through. Share of learners with more than one attempt.
