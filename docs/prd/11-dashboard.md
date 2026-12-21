# PRD: Dashboard

| | |
| --- | --- |
| Area | Learning site |
| URL | `/dashboard` |
| Status | Shipped (deeead0) |
| Related | [Progress sync](10-progress-sync.md) |

## Summary

A signed-in learner's home: every project in progress and finished, a GitHub-style activity
heatmap for the past year, a day streak and totals.

## Goals

- Show what to do next, with one click back into the current stage.
- Motivate through visible activity and streaks.

## Non-goals

- Comparing with other learners or public profiles.

## User stories

- As a learner, I want to see all my projects and continue the one I want.
- As a learner, I want to see my streak and how much I've done this year.

## Experience

- Signed out → sent to sign in, then back here.
- Heading "Welcome back, <first name or username>."
- **Stats row**: stages passed (all projects) · day streak · in progress · finished.
- **In progress** cards: language chip, "n / N stages", the project title ("Build <system>"), a
  progress bar, "Next: Stage N: <title>", and "Resume →", which opens the current stage page.
- **Activity**: a heatmap with one square per day for the last 53 weeks (Sundays on top), five shades
  by stages passed that day (0, 1, 2–3, 4–6, 7+), a tooltip with the date and count, and a note
  "<n> active days in the last year."
- **Finished** cards: "Finished <date>", "View project →".
- **Empty state** (nothing synced): "No progress synced yet", how to connect (`recreate login`, then
  `recreate test` in a project folder), and buttons Browse the catalog / Install recreate.

## Requirements

| ID | Requirement | Acceptance criteria |
| --- | --- | --- |
| DB-1 | One card per project folder (attempt), not per challenge | Go and Python attempts at the same challenge show as two cards |
| DB-2 | Clicking a card makes that attempt the one shown on the project, stage and catalog pages in this browser | |
| DB-3 | Days are counted in the learner's local time zone | |
| DB-4 | The streak counts consecutive days with at least one stage passed, ending today, or yesterday if nothing has been passed yet today | The streak doesn't reset in the morning |
| DB-5 | Projects for challenges that no longer exist are hidden | |
| DB-6 | The heatmap has a text description for screen readers | |

## Edge cases

- All projects are finished: the In progress section is hidden.
- Old progress that's been replayed doesn't double-count, because each stage counts once per attempt.

## Metrics

- Dashboard visits per week, and Resume clicks from the dashboard.
