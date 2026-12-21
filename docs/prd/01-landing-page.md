# PRD: Landing page

| | |
| --- | --- |
| Area | Marketing site |
| URL | `/` |
| Status | Shipped. The live terminal demo shipped in 29ac43a and was set to play once in f87dfe9 |
| Related | [Catalog](02-catalog.md), [Pro plans and billing](13-pro-plans-and-billing.md), [Install the CLI](05-install-the-cli.md) |

## Summary

The home page explains what re:Create is: you rebuild real software from scratch, in your own
language, one small stage at a time, with tests that run on your own computer. It shows how the
terminal loop works, lists the challenges, shows pricing and answers common questions. It gets a
visitor to the catalog or to their first `recreate init`.

## Problem

Developers use databases, version control and other systems every day without knowing how they work
inside. Tutorials and videos don't stick. A visitor needs to see right away that re:Create is
hands-on, free to start, runs locally and needs no sign-up.

## Goals

- Explain the product and the three-command loop in under a minute.
- Send visitors to `/catalog` or to install the CLI.
- Show that it's free, and show the Pro plans for learners who get stuck.
- Show what's coming next, to bring people back.

## Non-goals

- Personalised content. The page looks the same for everyone, apart from the header's account control.
- Detailed curriculum (that lives on the project page).

## Target users

- **Curious developer**: wants to understand a system deeply and is checking whether this is worth their time.
- **Returning learner**: uses the header to sign in, or goes to the dashboard or catalog.

## User stories

- As a visitor, I want to see what doing a challenge looks like, so I can decide whether to try it.
- As a visitor, I want to know what I need installed and whether it's free.
- As a visitor, I want to compare the Free and Pro plans and buy Pro straight away.
- As a visitor, I want to see which systems are coming.

## Experience

Sections, top to bottom:

1. **Header** (marketing variant): logo, pill nav (Challenges, How it works, Pricing, FAQ) and the
   account control (Sign in, or the avatar menu).
2. **Hero**
   - Six system logos float around the hero. They're decorative.
   - Badge linking to the featured challenge: "NEW · Build <system> from scratch in <N> stages". The
     system name and stage count come from the content.
   - Headline: "Top engineers don't just use systems. **They build them.**"
   - Lede: "Rebuild the software you rely on, from an empty file, in your own language. One small
     stage at a time, tested on your own machine."
   - Buttons: **Start building for free** (→ `/catalog`) and **See how it works** (→ `#how`).
   - Fine print: "Free to start · No account needed · Sign in to sync progress · <languages of the featured challenge>".
   - **Live terminal demo**: a fake terminal plays a session with the featured challenge. It types
     `recreate init <challenge>`, shows the language menu, picks a language, creates the project
     folder, types `cd <folder> && recreate test`, prints the build and stage results and "✓ All
     stages so far pass", and ends with "Stage 3 unlocked: <real stage 3 title>" and its real URL.
3. **How it works** (`#how`): three steps. Install (one binary and Docker, with the `curl … | sh`
   command), Start a project (`recreate init <challenge> --language <lang>`), and Read, code, test (`recreate test`).
4. **Challenges** (`#challenges`): for each live challenge, a feature block with chips (Available
   now, difficulty, stage count, languages), icon, "Build <system>" and its kind, the summary, a
   **Start the challenge** button, and the first 8 stages as links plus "+N more stages". Under it is
   a grid of **SOON** cards for upcoming systems, and a "Browse the full catalog →" link.
5. **Why re:Create**: Small, real stages · Tests on your machine · Your code, your repo · Free to learn.
6. **Pricing** (`#pricing`): Free plus three Pro cards (Monthly $14, Yearly $135 marked "Best
   value", Lifetime $250). See [Pro plans and billing](13-pro-plans-and-billing.md).
7. **FAQ** (`#faq`), as expandable items with the first one open: Is it really free? · What's the
   difference between the Pro plans? · What do I need installed? · Which languages can I use? · Can I add a challenge?
8. **Final CTA**: "Stop reading about systems. Start building them." with `recreate init <featured challenge>`.
9. **Footer**: tagline and links (Catalog, How it works, Pricing, FAQ).

## Requirements

| ID | Requirement | Acceptance criteria |
| --- | --- | --- |
| LP-1 | All challenge facts (names, stage counts, languages, stage titles, URLs) come from the challenge content, never hard-coded | Adding a stage changes the badge and the counts on the next build |
| LP-2 | The install command uses the site's own URL | The command shows `<SITE_URL>/install.sh` |
| LP-3 | The terminal demo types commands character by character (random 45–90 ms per character) and shows output lines after set pauses | The demo looks like a live session |
| LP-4 | The demo plays **once**, then stays on the final screen with a blinking cursor | It doesn't loop |
| LP-5 | The demo pauses while it's off screen or the tab is hidden, and resumes when it's visible again | Scrolling away and back continues where it left off |
| LP-6 | With reduced motion, or without JavaScript, the full transcript shows as a still with no cursor | `prefers-reduced-motion: reduce` shows everything at once. Turning reduced motion on mid-play jumps to the end |
| LP-7 | The terminal is exposed to assistive technology as a single image with a description | `role="img"` with an `aria-label` |
| LP-8 | Each pricing button goes to checkout for its plan (signed-out visitors are asked to sign in first) | See the billing PRD |
| LP-9 | Upcoming systems come from one list, and an entry is removed when its challenge goes live | Each entry has an icon, system name, kind and one-line description |
| LP-10 | Static and cacheable, with nothing personal in the HTML | Same HTML for every visitor |

## Edge cases

- The featured challenge is a setting. If it doesn't exist, the first challenge is featured.
- If a challenge has fewer than 3 stages, the "Stage 3 unlocked" lines are left out of the demo.
- Phones: the floating logos and the terminal must not cause horizontal scrolling.

## Success metrics

- Click-through from the landing page to `/catalog` or `/install`.
- Visitors who copy the install command (proxy: installs per landing visit).
- Pricing button clicks and checkout starts.

## Open questions

- Should the demo replay when you scroll back to it? Today it plays only once per page load.
