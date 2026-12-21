# PRD: Connect your terminal (`recreate login`, `logout`, `whoami`)

| | |
| --- | --- |
| Area | Accounts / CLI |
| Commands | `recreate login`, `recreate logout`, `recreate whoami` |
| Page | `/activate` |
| Status | Shipped (deeead0; `whoami` shows the plan since 4308485) |
| Related | [Sign in with GitHub](08-sign-in-with-github.md), [Progress sync](10-progress-sync.md) |

## Summary

Links a terminal to the learner's account with a short code they approve in the browser, the
way TVs and CLIs commonly sign in. Once connected, every `recreate test` saves progress.

## Goals

- No pasting tokens. The learner checks that the codes match and presses Approve.
- One connection per computer, lasting a year, and revocable from Settings.
- Works when the browser and the terminal are on different machines.

## User stories

- As a learner, I want to connect my terminal once and forget about it.
- As a learner, I want to check which account my terminal is connected to, and my plan.
- As a learner, I want to disconnect a terminal, from the terminal or from the website.

## Experience

**Terminal**
```
$ recreate login
Your code: KHPW-7Q3D

Open this page, check the code matches, and press Approve:
  https://<site>/activate?code=KHPW-7Q3D

(Opened it in your browser.)
Waiting for approval... (Ctrl-C to cancel)

Logged in as @octocat. `recreate test` now saves your progress to https://<site>/dashboard
```

**`/activate` page**, with one step showing at a time:
1. *Not signed in* → "Sign in first, then approve the terminal…" with a Sign in button that returns here.
2. *No code in the link* → a field to type the code (format `ABCD-2345`).
3. *Confirm* → the code shown large, "Approve **<computer name>** to save progress to **@login**?", **Approve** / **Cancel**.
4. *Done* → "Terminal connected. Go back to your terminal…" with an "Open your dashboard" button.
5. *Cancelled* → "Cancelled. Nothing was connected."

**Other commands**
- `recreate whoami` → `@octocat on https://<site> (Pro, renews 2 Jan 2027)`. Plans show as Free,
  Pro, "Pro, lifetime", "Pro, renews <date>" or "Pro until <date>".
- `recreate logout` → `Logged out @octocat.`

## Requirements

| ID | Requirement | Acceptance criteria |
| --- | --- | --- |
| DEV-1 | Codes are 8 characters shown as `XXXX-XXXX`, using no look-alike characters (no 0/O, 1/I/L), and expire after **10 minutes** | |
| DEV-2 | The terminal tries to open the browser automatically. It can be turned off with an environment variable | |
| DEV-3 | The terminal checks every 3 seconds until the code is approved, cancelled or expired, with a clear message for each | Cancel → "login was cancelled in the browser". Expiry → "the code expired. Run `recreate login` again" |
| DEV-4 | Approving needs a signed-in browser on the site's own page. A code can be approved or cancelled only once | A second try gets "That code has already been used." |
| DEV-5 | One approved code gives exactly one terminal token, even if the terminal asks twice at once | |
| DEV-6 | Terminal tokens last **365 days** and only a hash is stored. They can't be used as a browser cookie, and a browser cookie can't be used as a terminal token | |
| DEV-7 | The token is stored per site in the user's config folder, readable only by the user | A local development site and production don't overwrite each other |
| DEV-8 | `login` when already logged in says so and suggests `logout` first | |
| DEV-9 | `logout` revokes the token on the server (best effort) and forgets it locally even when offline | |
| DEV-10 | `whoami` works offline (shows the saved username and says it couldn't check). A revoked token → "your login has expired or was revoked…" | |
| DEV-11 | The computer's name (hostname, cleaned up) labels the terminal in Settings | |

## Edge cases

- The learner approves on their phone while the terminal runs on a server: this is supported, since the code is typed in by hand.
- Revoked in Settings: the next sync says the login expired or was revoked, and tells the learner to log out and back in.

## Metrics

- Share of signed-in learners with a connected terminal, and time from `login` to approval.
