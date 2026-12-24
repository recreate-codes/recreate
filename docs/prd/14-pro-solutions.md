# PRD: Pro solutions (editorials and videos)

| | |
| --- | --- |
| Area | Pro content |
| Where | The Editorial and Video solution tabs on each stage page |
| Status | Shipped (4308485) |
| Related | [Stage page](04-stage-page.md), [Pro plans and billing](13-pro-plans-and-billing.md) |

## Summary

Every stage can have a step-by-step written walkthrough (an "editorial"), and optionally a video.
Pro learners see them on the stage page. Others see a teaser and an unlock button. The content is
kept private and is never part of the public site or repository.

## Goals

- Unblock stuck learners at the exact stage they're stuck on.
- Protect paid content: it can only be fetched by Pro accounts, and video links expire.
- Make publishing an editorial as easy as adding a Markdown file to a private repo.

## User stories

- As a Pro learner, I want to read a clear walkthrough with highlighted code, and watch a video when there is one.
- As a free learner, I want a one-line teaser and to know whether there's a video, so I can decide to upgrade.
- As an author, I want to write Markdown with a teaser and a video id, and have it go live on deploy.

## Experience

See [Stage page](04-stage-page.md) for the three states (Pro, free, signed out). The video plays in an
embedded player (fullscreen and picture-in-picture allowed) in its own tab.

A solution can also show how the code grows. Below the text comes a read-only file browser: a tree of
all the files after this stage, where new, changed and deleted files are marked **A**, **M** and **D**. The first
changed file is open. A changed file shows as a diff against the stage before (or the starter code), in one
column (**Unified**) or two (**Split**, not on phones), with long unchanged parts folded, or as the **Full
file**. The browser remembers the view.

## Authoring

- One Markdown file per stage in the private content repo: `editorials/<challenge>/<stage-slug>.md`.
- Optional header fields: `teaser` (one line shown to free users) and `video` (the video id).
- Code blocks are highlighted when the editorial is published (Go, Python, JavaScript, TypeScript, Rust, Java, C, C++, Zig, shell, diff, JSON, TOML).
- Code per stage: `solutions/<challenge>/<language>/<stage page's file name>/` holds the files of `app/` after that stage. The folders can also be inside `stages/`, with the newest stage's code in `app/`. The diffs are made when publishing. A stage without a folder shows only its text, and a stage can have code without text.
- Publishing checks that each file matches a real challenge and stage, and stops with a list of problems if not.
- Editorials are published by every site deploy, and can be re-published on their own by running the deploy by hand.

## Requirements

| ID | Requirement | Acceptance criteria |
| --- | --- | --- |
| SOL-1 | Editorials are only sent to signed-in Pro learners, checked on every request | |
| SOL-2 | Signed-out and free learners get the teaser, whether there's an editorial, code and a video, and whether they're signed in, so the lock box can show the right button | |
| SOL-3 | A stage with no editorial or video says so in that tab. A stage can have a video without text | |
| SOL-4 | Video links are signed for that one video and expire after **4 hours**, with no per-view call to the video service | |
| SOL-5 | If video signing isn't set up, the written editorial still shows, without the video | |
| SOL-6 | Responses with paid content aren't cached by browsers or proxies | |
| SOL-7 | A typo in an editorial's challenge or stage name fails publishing | |
| SOL-8 | Unknown challenge or stage requests get "No such stage." | |
| SOL-9 | If the solution has code per stage, Pro learners see all the files after the stage and what it changed. Others never get file names or code | Each stage's code passes that stage and every one before it |

## Edge cases

- Pro lapses: the next stage page load shows the lock box. An already-open video works until its link expires.
- An editorial without a teaser: the lock box shows only the generic text.

## Metrics

- Editorial and video views per stage, and conversions from lock boxes.
