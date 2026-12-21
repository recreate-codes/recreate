# PRD: Progress sync

| | |
| --- | --- |
| Area | Accounts / CLI / Learning site |
| Status | Shipped (deeead0) |
| Related | [Run tests](07-run-tests-and-unlock-stages.md), [Dashboard](11-dashboard.md), [Project page](03-project-page.md), [Catalog](02-catalog.md) |

## Summary

When a connected terminal runs `recreate test`, the result (challenge, language, stage, pass or
fail, time) is sent to the learner's account. **Never the code.** The site uses it to show ticks,
progress bars, Resume buttons, a dashboard and an activity heatmap, on any computer.

## Goals

- Progress shows up on the site automatically, with no extra command.
- Never get in the way of testing: offline or server problems don't fail a test.
- Correct even when runs arrive late, twice or out of order.
- Track each project folder separately (for example the same challenge in Go and in Python).

## Non-goals

- Syncing code (see [Code submissions](15-code-submissions.md)).
- Syncing in the other direction (the site never changes the local stage).

## User stories

- As a learner, I want my passed stages to appear on the site without doing anything.
- As a learner on a train, I want runs made offline to sync later.
- As a learner, I want my progress to never go backwards because of a failed run.

## Behaviour

**What a run says**: project id, challenge, language, the stage that was tested, passed or failed,
when it ran, and the CLI version.

**How the site reads it**: the tester always runs stages 1..N, so:
- **passed stage N** ⇒ stages 1..N are complete, and the current stage is N+1 (or N if it's the last).
- **failed stage N** ⇒ stages 1..N−1 are complete, and the current stage is N.
- Passing the last stage marks the attempt **finished** (and it stays finished).

**What the learner sees after a run**

| Situation | Message |
| --- | --- |
| Synced | `Progress saved · <site>/dashboard` |
| Not logged in, and passed | `Tip: run `recreate login` once to save your progress online.` |
| Not logged in, and failed | nothing |
| Offline or server busy | `Couldn't save progress right now (<reason>). It will sync on your next run.` |
| Run rejected by the server | `Couldn't save progress: <reason>` |
| Login revoked or expired | `Couldn't save progress: your login expired or was revoked. Run `recreate logout`, then `recreate login`.` |

## Requirements

| ID | Requirement | Acceptance criteria |
| --- | --- | --- |
| SYNC-1 | Every `recreate test` in a connected terminal sends one run, unless syncing is turned off with an environment variable (used by CI and the end-to-end checks) | |
| SYNC-2 | Runs that can't be sent (offline, server error, rate limit) wait in the project and go, oldest first, with the next run | |
| SYNC-3 | Runs the server permanently rejects (for example an unknown challenge) are dropped, not retried forever | |
| SYNC-4 | At most 50 waiting runs are kept (the newest) | |
| SYNC-5 | Progress never goes backwards: stages stay complete, the current stage only goes up, and finished stays finished | Replaying old runs changes nothing |
| SYNC-6 | Each completed stage records the time of the first run that completed it. Runs keep their own time if it's within the last 30 days and not in the future | The heatmap shows the real days |
| SYNC-7 | Each terminal can send at most 30 runs a minute. Beyond that, runs wait locally | A loop can't flood the server |
| SYNC-8 | Validation: a known challenge, a stage in range, a sensible language name and a UUID project id | |
| SYNC-9 | A project id belongs to one challenge only | Reusing an id for another challenge is refused |
| SYNC-10 | Syncing never changes the test's result or exit code | |
| SYNC-11 | The stage list the server checks against always matches the deployed site | Adding stages needs no server change |

## Edge cases

- The same folder is tested on two computers with the same account: same project id, so it merges into one attempt.
- The learner switches language inside a folder by editing `recreate.toml`: the attempt's language updates to the latest.
- A challenge is removed from the site: runs for it are rejected and dropped.

## Metrics

- Share of test runs that sync, and the queue size distribution (a proxy for how often people work offline).
