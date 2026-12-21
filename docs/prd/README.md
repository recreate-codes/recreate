# re:Create product specs (PRDs)

One product requirements document per feature of the re:Create site and the `recreate` CLI. Each
covers the problem, goals and non-goals, users and stories, the experience (including exact copy),
numbered requirements with acceptance criteria, edge cases and metrics. They describe the product as
shipped on `main` at commit `f87dfe9` (21 Dec 2026).

## Product in one paragraph

re:Create teaches how software works by having developers rebuild it from scratch, in their own
language, one small stage at a time. Stages are read on the website. Code is written and tested
locally with the `recreate` CLI, which runs a tester in Docker with no network. Learning is free and
needs no account. Signing in with GitHub syncs progress across computers. **Pro** (Monthly $14,
Yearly $135, Lifetime $250) adds written and video solutions and `recreate submit`.

## Learner journey

Landing → Install → `recreate init` → read stage → `recreate test` → next stage unlocks → (optional)
sign in and `recreate login` → progress on the site → (stuck) Pro solution → `recreate submit`.

## Specs

| # | Feature | Area |
| --- | --- | --- |
| 01 | [Landing page](01-landing-page.md) | Marketing |
| 02 | [Catalog](02-catalog.md) | Learning site |
| 03 | [Project page](03-project-page.md) | Learning site |
| 04 | [Stage page](04-stage-page.md) | Learning site |
| 05 | [Install the CLI](05-install-the-cli.md) | Onboarding |
| 06 | [Start a project (`recreate init`)](06-start-a-project.md) | CLI |
| 07 | [Run tests and unlock stages (`recreate test`)](07-run-tests-and-unlock-stages.md) | CLI |
| 08 | [Sign in with GitHub](08-sign-in-with-github.md) | Accounts |
| 09 | [Connect your terminal (`login` / `logout` / `whoami`)](09-connect-your-terminal.md) | Accounts / CLI |
| 10 | [Progress sync](10-progress-sync.md) | Accounts / CLI |
| 11 | [Dashboard](11-dashboard.md) | Learning site |
| 12 | [Settings and account management](12-settings-and-account.md) | Accounts |
| 13 | [Pro plans and billing](13-pro-plans-and-billing.md) | Monetisation |
| 14 | [Pro solutions (editorials and videos)](14-pro-solutions.md) | Pro |
| 15 | [Code submissions (`recreate submit`)](15-code-submissions.md) | Pro / CLI |
| 16 | [CLI updates (`recreate update` and automatic updates)](16-cli-updates.md) | CLI |
| 17 | [Challenge authoring, releases and deploys](17-challenge-authoring-and-releases.md) | Platform |

## Recent changes and where they're specified

| Change | Spec |
| --- | --- |
| GitHub sign-in and progress tracking | 08, 09, 10, 11, 12 |
| Pro subscriptions with Stripe | 13, 14, 15 |
| Avatar retries once, then shows a letter | 12 |
| "Visited" tag removed | 03, 04 |
| `recreate update` | 16 |
| Automatic background updates | 16, 05 |
| Landing terminal plays as a live session, once | 01 |

## Open issues found while writing

- **Bug:** for Pro users, the header's account menu stops before adding the gold avatar ring and the
  failed-payment banner (it refers to a variable removed in the avatar fix). See 13.
- The site can go live with a new challenge before its release is tagged (17).
- A hand-given Pro grant with an end date is labelled "Cancelled" in Settings (12).
