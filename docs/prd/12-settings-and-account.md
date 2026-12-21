# PRD: Settings and account management

| | |
| --- | --- |
| Area | Accounts |
| URL | `/settings` |
| Status | Shipped (deeead0; Plan section in 4308485; avatar fallback in fc38de4) |
| Related | [Pro plans and billing](13-pro-plans-and-billing.md), [Connect your terminal](09-connect-your-terminal.md) |

## Summary

One page to see your account, manage your plan, see and revoke every signed-in browser and
terminal, and delete your account.

## Goals

- The learner stays in control of their sessions and data.
- Self-serve billing (through Stripe's portal).
- Real deletion that also stops any future charges.

## User stories

- As a learner, I want to see which browsers and terminals can access my account, and revoke old ones.
- As a Pro learner, I want to see when my plan renews or ends, and change my card, switch plans or cancel.
- As a learner, I want to delete my account and everything synced.

## Experience

Signed out → sign in, then come back.

1. **Account**: avatar, name, @username, and "Signed in with GitHub. Your name and avatar update each time you sign in."
2. **Plan**: the plan name (Free, Pro Monthly, Pro Yearly, Pro Lifetime, Pro) and a detail line:
   - payment failed → "Your last payment failed. Update your card to keep Pro." (warning)
   - Lifetime → "Paid once. Yours for good."
   - renewing → "Renews <date>"
   - cancelled → "Cancelled. Pro until <date>"
   - given by hand → "Given to you by re:Create"
   - Free → "Video solutions, editorials and recreate submit come with Pro."
   - Buttons: **Go Pro** (free users) and **Manage billing** (anyone who has paid before), with a note
     about what the portal can do and that cancelling keeps Pro until the end of the paid period.
3. **Signed-in browsers and terminals**: each one shows "Browser · Chrome on macOS" or "Terminal ·
   my-laptop", then "This browser" or "Last used 3 h ago". Every one except the current browser has a **Revoke** button.
4. **Delete account**: explains what's deleted (account, synced progress, submissions) and that
   subscriptions are cancelled right away, while the code on your computer stays. Type your GitHub
   username to confirm, then **Delete my account**.

## Requirements

| ID | Requirement | Acceptance criteria |
| --- | --- | --- |
| SET-1 | The session list shows only unexpired sessions, most recently used first | |
| SET-2 | Revoking takes effect immediately. A revoked terminal's next sync says the login expired | |
| SET-3 | You can't revoke the current browser from the list. Use Sign out | |
| SET-4 | Manage billing opens Stripe's Billing Portal and returns to Settings | |
| SET-5 | Deletion needs the exact GitHub username | Otherwise "Type your GitHub username to confirm." |
| SET-6 | Deletion **cancels live subscriptions immediately first**. If Stripe can't be reached, nothing is deleted and the learner is asked to try again | No one is charged for a deleted account |
| SET-7 | Deletion removes all sessions, connected terminals, progress, submissions (including the stored files), purchases, grants and the account, then signs out | |
| SET-8 | The avatar retries once if GitHub's image fails, then shows the first letter of the username | There's never a broken image |

## Edge cases

- A Lifetime learner with no subscription: Manage billing still opens the portal (invoices).
- Pro given by hand with an end date: shows "Cancelled. Pro until <date>" (the same wording as a cancelled subscription).

## Open questions

- A grant with an end date reads as "Cancelled". Consider wording like "Pro until <date>".
