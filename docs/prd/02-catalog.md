# PRD: Catalog

| | |
| --- | --- |
| Area | Learning site |
| URL | `/catalog` |
| Status | Shipped (6c1880a; progress on cards added in deeead0) |
| Related | [Project page](03-project-page.md), [Progress sync](10-progress-sync.md) |

## Summary

A single page that lists every challenge: the ones you can start now, and the ones coming soon.
Signed-in learners see their progress on each card and a **Resume** call to action.

## Goals

- Help a learner pick a system to rebuild.
- Show a returning learner how far they've got and let them jump back in with one click.

## Non-goals

- Search and filters. There are few challenges today.
- Enrolling. There's nothing to "join": you start a challenge in the terminal.

## User stories

- As a new learner, I want to see each challenge's difficulty, size and languages before I start.
- As a returning learner, I want to see my progress for each challenge and resume where I left off.

## Experience

- Header (app variant: logo and account control, no marketing nav).
- Heading: eyebrow "CATALOG", title "Pick a system to rebuild.", and a lede saying each project has
  modules made of small stages you test on your own machine.
- **Available now**: one card per challenge, linking to `/<challenge>`, with:
  - icon and an "Available now" chip
  - "Build <system>" with its kind underneath
  - summary
  - chips for difficulty (colour-coded), "N modules · M stages" and the languages
  - call to action "View project →"
- **Coming soon**: cards for upcoming systems with a SOON tag. They aren't links.

### Signed-in state

For each challenge the learner has synced progress on (using the project folder they picked last,
or else the most recently active one):
- a progress bar (stages passed ÷ total)
- "`<passed> / <total> stages · <Language>`"
- the call to action becomes **Resume →**, or **Finished · View project →** when all stages are done.

## Requirements

| ID | Requirement | Acceptance criteria |
| --- | --- | --- |
| CAT-1 | Cards are generated from the challenge content | A new challenge appears without code changes |
| CAT-2 | Module and stage counts match the project page | Same grouping rules: stages with no module go into a trailing "Stages" group |
| CAT-3 | Progress only appears for signed-in learners with synced progress | Signed out, the page looks exactly like the static page |
| CAT-4 | When a learner has more than one project folder for a challenge, the card shows the one picked last on the project page or dashboard in this browser, else the most recently active | Switching language on the project page changes the catalog card |
| CAT-5 | The page never blocks on personal data | Cards render immediately, and progress fills in afterwards |

## Edge cases

- The progress API fails or the site runs without the API: the cards look like they do when signed out.
- A challenge is removed while the learner has progress on it: its card just doesn't appear.

## Metrics

- Card clicks per visit, and Resume clicks for returning learners.
