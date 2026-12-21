# PRD: Challenge authoring, releases and deploys

| | |
| --- | --- |
| Area | Platform (internal: content authors and maintainers) |
| Status | Shipped (550a32b onwards) |
| Related | [Run tests](07-run-tests-and-unlock-stages.md), [Pro solutions](14-pro-solutions.md) |

## Summary

How a new system becomes a challenge, and how its content, tester, starter code, CLI and site
reach learners. A challenge is four pieces tied together by stage names: stage pages, a tester,
starter templates per language, and private reference solutions.

## Goals

- Adding a challenge needs no changes to the site, server or CLI code.
- Every release proves that each language's reference solution passes every stage and that each untouched starter fails stage 1.
- Paid content (reference solutions and editorials) stays in a private repo.

## Users

- **Content author**: writes stages, the tester and templates.
- **Maintainer**: tags releases and deploys the site.

## What a challenge contains

| Piece | Author provides | Learner sees |
| --- | --- | --- |
| Overview | Title, one-line summary, difficulty, languages (first is the default), system name, kind, icon, modules (name and summary), and a long description | Catalog card, project page |
| Stages | One page each: title, order, URL name, module, difficulty, and content following *what it is → protocol → what to do → how it's tested* | Stage pages |
| Tester | A program that checks stages 1..N, lists its stages, and runs only one stage when asked | `recreate test` output |
| Templates | Per language: Dockerfile (toolchain), build step, run step that passes arguments through, starter code that fails stage 1 | `recreate init` folder |
| Reference solutions (private) | At least one language | Used by release checks |
| Editorials (private) | Optional per stage | Pro Solution section |

## Requirements

| ID | Requirement | Acceptance criteria |
| --- | --- | --- |
| AUTH-C1 | Stage names in the tester must match the stage pages | Progress, links and editorials all line up |
| AUTH-C2 | A stage with no module, or an unknown module, is grouped under "Stages" | |
| AUTH-C3 | The tester runs inside the learner's container with no network, builds once, then runs stages in order and stops at the first failure with a clear message | |
| AUTH-C4 | Each release publishes, per challenge: testers for amd64 and arm64 Linux, the stage list, the language list and a starter archive per language. It also publishes CLI builds for macOS (Intel and Apple), Linux (amd64 and arm64) and Windows (amd64), the version number and SHA-256 checksums | |
| AUTH-C5 | A release only publishes if the end-to-end check passes: for every language with a reference solution, the untouched starter fails, and the solution passes stages 1–3 one by one and then all stages | |
| AUTH-C6 | Pushing site or challenge changes to `main` deploys the site, applies database changes, then publishes editorials | |
| AUTH-C7 | CI runs CLI tests, builds a release, runs the end-to-end check (when the private repo is available) and the full site API test with a fake Stripe | |
| AUTH-C8 | A tester can be checked against the real system it imitates, so every test expects real behaviour | |
| AUTH-C9 | The public repo must stay public so learners can download release files without signing in | |
| AUTH-C10 | Upcoming systems are listed as "Soon" until their challenge exists | |

## Tester experience requirements

Every challenge's tester must give learners the same experience:

| ID | Requirement |
| --- | --- |
| TX-1 | Start the learner's program once per stage and wait up to 5 seconds for it to be ready, with a clear message if it exits or never becomes ready |
| TX-2 | Print every message sent and every reply received, along with the learner's own program output, prefixed by stage |
| TX-3 | On failure, say exactly what was expected and what arrived, or that nothing arrived in time, or that the connection closed |
| TX-4 | Randomise inputs (keys, values, names) so hard-coded answers fail |
| TX-5 | Parse the learner's output strictly, to the byte, as the real system's protocol requires |
| TX-6 | Run a single stage on its own when asked, for authors and learners writing that stage |

## Release checklist

1. Write the stage pages, tester, templates and reference solution.
2. Run the end-to-end check locally.
3. Push to `main` (site and stage pages go live).
4. Tag `vX.Y.Z` (CLI, tester and templates are released). Learners' CLIs update within a day.

## Open questions

- The site can go live before the tag is released. Then stage pages exist but `recreate init` can't
  fetch the new challenge yet. Consider releasing first, or hiding challenges that have no release.
