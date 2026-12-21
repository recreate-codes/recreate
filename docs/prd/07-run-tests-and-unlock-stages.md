# PRD: Run tests and unlock stages (`recreate test`)

| | |
| --- | --- |
| Area | CLI |
| Command | `recreate test` (inside a project) |
| Status | Shipped (550a32b; progress sync added in deeead0) |
| Related | [Progress sync](10-progress-sync.md), [Challenge authoring](17-challenge-authoring-and-releases.md) |

## Summary

The core loop. It builds the project's environment in Docker, runs the challenge tester against
the learner's code for **every stage up to the current one**, and unlocks the next stage when they
all pass. Code never leaves the computer.

## Goals

- One command, a clear result, and a clear next step.
- Catch regressions: earlier stages run again every time.
- Fast after the first run (the environment is cached).
- Safe: the learner's program runs with no network and limited resources.

## Non-goals

- Running in the cloud.
- Hints or auto-fixes (Pro editorials cover help).

## User stories

- As a learner, I want to run one command and see exactly what the tester sent, what my server
  answered and what was expected.
- As a learner, I want the next stage to unlock automatically when I pass, with a link to read it.
- As a learner, I want to be told plainly if Docker isn't installed or isn't running.

## Experience

**Pass**
```
[build] ok
[stage 1] <Module> / <Stage title>
[stage 1] starting your program: ./run.sh
[stage 1] passed
[stage 2] <Module> / <Stage title>
[stage 2] client 1: > <what the tester sent>
[stage 2] client 1: < <what the program answered>
[stage 2] passed

Stage 3 unlocked: <stage 3 title>
  https://<site>/<challenge>/<stage-3-slug>

Progress saved · https://<site>/dashboard          (signed in)
Tip: run `recreate login` once to save your progress online.   (signed out)
```

**Fail**: the tester's explanation (for example
`[stage 2] failed: <command>: expected <X>, got <Y>`), then
"Not yet. Read the message above, change your code, and run `recreate test` again." Exit code 1.

**Finished**: "You finished all <N> stages of <challenge>. Well done!"

**First run**: "Preparing the test environment (only slow the first time)..."

## Requirements

| ID | Requirement | Acceptance criteria |
| --- | --- | --- |
| TEST-1 | Works from any subfolder of the project, by finding `recreate.toml` above it | Outside a project: "no recreate.toml here. Run this inside a project made with `recreate init`" |
| TEST-2 | Check Docker first, with separate messages for "not installed" (with an install link) and "not running" | |
| TEST-3 | Build the project's Dockerfile, and rebuild only when the Dockerfile changes | A second run is instant |
| TEST-4 | Run the tester in the container with **no network, 2 CPUs and 1 GB of memory**, with the project mounted, for stages 1..current | |
| TEST-5 | Show the tester's output live | |
| TEST-6 | On a pass, move the current stage forward by one (saved in `recreate.toml`) and print the next stage's title and link. On the last stage, congratulate and don't go further | |
| TEST-7 | On a failure, exit 1 and give the encouraging next-step line. The stage doesn't change | |
| TEST-8 | After every run, sync the result if signed in (see [Progress sync](10-progress-sync.md)). Sync problems never change the test result | |
| TEST-9 | Older projects without an id get one on their first run | |
| TEST-10 | Missing tester or stage list → tell the learner to run `recreate init` again | |

## Edge cases

- The learner edits `recreate.toml` to skip ahead. That's allowed: all stages up to that number still have to pass.
- The learner's server never starts listening: the tester fails after 5 seconds with a clear message.
- The Docker build fails: the build output is shown.

## Metrics

- Runs per learner per day, pass rate per stage (shows hard stages), and time between unlocks.
