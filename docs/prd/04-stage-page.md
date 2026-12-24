# PRD: Stage page

| | |
| --- | --- |
| Area | Learning site |
| URL | `/<challenge>/<stage-slug>` |
| Status | Shipped (6c1880a; badges in deeead0; Solution section in 4308485; Visited removed in cc1aab9) |
| Related | [Project page](03-project-page.md), [Pro solutions](14-pro-solutions.md), [Challenge authoring](17-challenge-authoring-and-releases.md) |

## Summary

One page per stage. It teaches one small idea, spells out the protocol details exactly, says
what to build, and says exactly how it will be tested. It also shows the learner's status for this
stage, a list of all the stages, and tabs for the Pro editorial and video solution.

## Goals

- Each stage can be done from this page alone: no video lectures, the exact bytes shown.
- Make "how it's tested" fully clear, so a failure is never a mystery.
- Let learners move to the previous and next stages easily.
- Upsell Pro where help is most wanted: the stage the learner is stuck on.

## User stories

- As a learner, I want to read what this stage asks and exactly what the tester will send and expect.
- As a learner, I want to see whether I've already passed this stage, or whether it's my current stage.
- As a stuck learner, I want to read a worked solution or watch a video (Pro).
- As a free learner, I want to know what Pro would give me for this stage before I pay.

## Experience

- Breadcrumb: "Catalog / <system> / <module> / Stage N of M".
- Title, with the difficulty chip and status chips on the same line (status chips signed in only): **✓ Completed**, or **Your current stage**.
- Stage content, written in a set order: what the feature is → the protocol, with exact bytes in
  code blocks → "What to do" → "How it's tested". Callout boxes hold tips. `<Hint title="...">` boxes hold
  help that is closed until the learner opens it.
- **Stage list** on the left: every stage of the challenge, grouped by module, with the open stage
  highlighted and scrolled into view. Signed in, passed stages have a check mark, the current stage has a
  blue ring, and the top shows "N of M passed in <language>". On narrow screens the list folds behind an
  **All stages** button. On wide ones, **Collapse** at the bottom of the list shrinks it to the stage numbers, and
  the browser remembers it.
- Three tabs under the title, which stay in view under the header while scrolling: **Instructions**, **Editorial** and **Video solution** (the last two with a PRO
  badge). The open tab is in the address (`#editorial`, `#video`). Editorial and Video each show:
  - **Pro**: the written walkthrough with highlighted code, or the video player.
  - **Free, signed in**: a lock box (with the optional one-line teaser on Editorial) and **Unlock with Pro** → pricing.
  - **Signed out**: the same, but the button says **Sign in to unlock** and comes back to the same tab after sign-in.
  - **Nothing published**: "There's no editorial for this stage yet." or "There's no video for this stage yet."
- Pager: "← previous stage title" and "next stage title →".

## Requirements

| ID | Requirement | Acceptance criteria |
| --- | --- | --- |
| SP-1 | Pages are static and the same for everyone. Personal and paid content loads after the page | No paid content in the HTML or the public repo |
| SP-2 | Opening a stage page records it in this browser as the last stage read for that challenge | It's used by Resume on the project page |
| SP-3 | Completed / current status comes from the same attempt the project page shows | |
| SP-4 | Editorial and Video say so when the stage has none, or the request fails | There's never an empty tab, or a lock box with nothing behind it |
| SP-5 | Solution text and video are only sent to Pro users, and the video link expires after 4 hours | A copied video link stops working |
| SP-6 | Free users see a lock box only on the tabs that have content, so they know what they'd get | |
| SP-7 | Previous and next links stay within the same challenge, in stage order | There's no previous link on stage 1 and no next link on the last stage |

## Edge cases

- A video keeps playing when the learner switches to Instructions, so they can follow along.
- The learner finished the challenge: there's no "current stage" badge, only Completed.
- Pro ends while the page is open: the next load shows the lock box.
- Video signing isn't set up on the server: the written editorial still shows, without the video.

## Metrics

- Lock-box → pricing click-through, and Pro conversions per stage (shows where people get stuck).
- Editorial views per stage.
