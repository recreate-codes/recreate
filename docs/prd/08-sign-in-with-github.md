# PRD: Accounts: sign in with GitHub

| | |
| --- | --- |
| Area | Accounts |
| URLs | `/signin`, `/auth/github`, `/auth/logout` |
| Status | Shipped (deeead0) |
| Related | [Connect your terminal](09-connect-your-terminal.md), [Settings](12-settings-and-account.md) |

## Summary

Optional accounts, using GitHub as the only sign-in method. An account lets learners sync progress
across computers, see a dashboard and buy Pro. Everything else works without one.

## Goals

- Sign in with one click with a GitHub account developers already have.
- Keep the minimum data: GitHub username, name, avatar, email and stages passed. **Never code**
  (except code the learner explicitly submits with Pro).
- Return the learner to the page they came from.

## Non-goals

- Email/password or other identity providers.
- Using GitHub for anything beyond identity (no repo access).

## User stories

- As a learner, I want to sign in with GitHub and land back where I was.
- As a learner, I want to know what data is kept before I sign in.
- As a learner, I want to sign out of this browser.

## Experience

**`/signin`**: "Sign in to re:Create", why to sign in ("Sync the stages you pass in your terminal…
pick up where you left off on any computer"), a **Continue with GitHub** button, and the privacy line
"We keep your GitHub username, name, avatar and email, and which stages you pass. Never your code.
You don't need an account to use re:Create." Errors appear in a red box above the button.

Flow: Continue → GitHub consent (scopes: read profile and email) → back to the site, signed in →
redirected to the original page (default `/dashboard`). If you're already signed in, `/signin` sends
you straight on.

**Header**: "Sign in" becomes an avatar menu with
Dashboard, Settings and Sign out. Sign out returns you to the home page.

## Requirements

| ID | Requirement | Acceptance criteria |
| --- | --- | --- |
| AUTH-1 | GitHub OAuth with a one-time state value checked on return (valid 10 minutes) | An expired or forged return shows "That sign-in link expired. Please try again." |
| AUTH-2 | Only same-site paths are allowed as the return target | `?next=https://evil.com` or `//evil.com` goes to `/dashboard` |
| AUTH-3 | Create the account on first sign-in, keyed by GitHub user id. Update the username, name and avatar on every sign-in | Renaming on GitHub carries over |
| AUTH-4 | Email: the public profile email, else the primary verified email. Keep the old one if GitHub returns none | |
| AUTH-5 | Browser session lasts 30 days, in an HTTP-only, secure, same-site cookie. Only a hash of the session token is stored | |
| AUTH-6 | Clear error messages for: cancelled at GitHub, expired link, sign-in not set up, GitHub refused, profile unreadable | |
| AUTH-7 | Sign out deletes the session on the server and the cookie, and only works from the site's own pages | |
| AUTH-8 | Requests that change data with a browser session must come from the site's own pages | A cross-site request gets "Cross-site request refused." |
| AUTH-9 | A local development sign-in (`/auth/dev?login=name`, optional `&plan=pro`) exists only when explicitly turned on | It's never available in production |
| AUTH-10 | Each session records a device label such as "Chrome on macOS" for the Settings list | |

## Edge cases

- The GitHub account has no verified email: sign-in still works, with no email stored.
- The same GitHub user signs in from several browsers: each browser gets its own session.

## Metrics

- Sign-in conversion from `/signin` views, and the share of active learners who are signed in.
