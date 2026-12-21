# PRD: Pro plans and billing

| | |
| --- | --- |
| Area | Monetisation |
| URLs | `/#pricing`, `/billing/checkout?plan=…`, `/billing/success`, Settings → Plan |
| Status | Shipped (4308485) |
| Related | [Pro solutions](14-pro-solutions.md), [Code submissions](15-code-submissions.md), [Settings](12-settings-and-account.md) |

## Summary

Learning stays free. **Pro** adds a written editorial and a video for every stage, plus
`recreate submit` to save solutions to your account. Three ways to pay, all through Stripe:
**Monthly $14**, **Yearly $135** (about 20% off) and **Lifetime $250** (one payment). Learners
manage their card, invoices, plan switches and cancellation themselves in Stripe's Billing Portal.

## Goals

- Earn money without putting any learning content behind a paywall.
- Make buying take a couple of clicks from wherever a learner is stuck.
- Keep the plan right in every case: late or repeated payment events, failed renewals, refunds, disputes.
- Never charge a learner who has deleted their account or bought Lifetime.

## Non-goals

- Team or education licences, coupons UI (Stripe promotion codes are accepted at checkout), trials, regional pricing.

## Plans

| Plan | Price | Billing | Notes |
| --- | --- | --- | --- |
| Free | $0 | – | Every challenge, local tests, progress tracking |
| Pro Monthly | $14 | Renews monthly | Cancel any time; Pro until the end of the paid period |
| Pro Yearly | $135 | Renews yearly | Marked "Best value"; $11.25/month |
| Pro Lifetime | $250 | One time | Pro forever; replaces an active subscription |

Pro features: Video solutions · Written editorial solutions · Save your solutions with `recreate submit`.

## User stories

- As a free learner, I want to buy Pro from the pricing section or a locked solution.
- As a signed-out visitor, I want "Get Pro" to sign me in and then continue to payment.
- As a subscriber, I want to switch between Monthly and Yearly, update my card, get invoices and cancel.
- As a subscriber, I want to keep Pro until the end of what I paid for after cancelling.
- As a subscriber whose card failed, I want to be told and given a quick way to fix it without losing Pro straight away.
- As a subscriber upgrading to Lifetime, I don't want to keep paying for my subscription.

## Experience

1. **Get Pro <plan>** on the pricing section → (sign in if needed) → Stripe Checkout (promotion codes
   accepted; tax collected if turned on).
2. Cancel at Checkout → back to `/#pricing`.
3. Pay → `/billing/success`: "Thanks!" and "Confirming your payment with Stripe…", then "You're Pro."
   plus the plan detail ("Lifetime: Pro is yours for good." or "Pro Yearly, renews <date>. Manage it any
   time in Settings."), what's now unlocked, and **Back to building**.
   - If confirmation takes longer than about 20 seconds: "Stripe hasn't confirmed the payment yet. You'll
     get an email receipt when it does, and Pro turns on by itself."
   - Expired checkout: "That checkout expired without a payment. Nothing was charged."
4. Pro users get a **PRO** badge and a gold ring around their avatar in the header. The "Go Pro" menu item is hidden.
5. **Failed renewal**: a banner under the header, "Your last Pro payment failed. Stripe will try again, and
   you keep Pro meanwhile.", with **Update your card** (opens the portal). Settings shows a warning too.
6. **Manage billing** in Settings → Stripe Billing Portal → back to Settings.

## Requirements

| ID | Requirement | Acceptance criteria |
| --- | --- | --- |
| PRO-1 | Pricing buttons are plain links, so they work signed out (sign in first, then go to checkout) | |
| PRO-2 | A learner with Lifetime who clicks any plan goes to Settings and isn't charged | |
| PRO-3 | A subscriber who clicks Monthly or Yearly goes to the portal to switch or resume, not a second subscription | No double subscriptions |
| PRO-4 | One Stripe customer per learner, created on the first checkout and reused | Two tabs at once don't create two customers |
| PRO-5 | **Stripe is the source of truth.** Every payment event makes the server re-read the current state from Stripe | Late, repeated or out-of-order events can't leave a wrong plan |
| PRO-6 | The success page confirms the payment directly with Stripe, so Pro turns on immediately without waiting for the webhook | |
| PRO-7 | A learner is Pro when **any** of these is true: a paid Lifetime purchase; a subscription that is active, trialing or **past_due**; a hand-given grant that hasn't expired | |
| PRO-8 | Cancelling keeps Pro until the end of the paid period, shown as "Cancelled. Pro until <date>" | |
| PRO-9 | A failed renewal (`past_due`) keeps Pro, shows the banner and a Settings warning. When Stripe gives up, Pro ends | |
| PRO-10 | Buying Lifetime while subscribed sets the subscription to stop at the end of its period | Never charged again |
| PRO-11 | A full refund or a dispute ends Lifetime Pro. A won dispute restores it. Partial refunds don't | |
| PRO-12 | Each payment event is handled once, and is only recorded as handled after it succeeds (so a failure is retried) | |
| PRO-13 | Payment events must carry a valid Stripe signature that is less than 5 minutes old | |
| PRO-14 | Pro can be given by hand (forever or until a date) without Stripe, for testers or goodwill | |
| PRO-15 | Pro checks happen only on the server, and paid content never ships in the site or public repo | |
| PRO-16 | Plan details (source, renewal date, end date, payment failed) are available to the header, Settings and `recreate whoami` | |
| PRO-17 | Account deletion cancels live subscriptions immediately before deleting anything | |
| PRO-18 | Prices on the site must match the Stripe prices | |

## Stripe setup this depends on

- A product "re:Create Pro" with three prices.
- Portal: update payment method, cancel at period end, switch between Monthly and Yearly, invoice history.
- A webhook for checkout completed / async payment succeeded, subscription created / updated /
  deleted / paused / resumed, invoice paid / payment failed, charge refunded, and dispute created / closed.

## Edge cases

- The webhook arrives before the learner reaches the success page, or never arrives: both paths give the same result.
- Paused subscriptions: Pro is off while paused (the status isn't one of the Pro statuses).
- A plan is clicked while payments aren't set up: a clear "Payments aren't set up yet" error.

## Known issue

- In the header, the code that adds the Pro gold ring refers to an avatar variable that was removed in
  the avatar fix (fc38de4). For Pro users this stops the script, so **the gold ring and the failed-payment banner
  don't currently appear**. Fix before relying on PRO-9's banner.

## Metrics

- Free → Pro conversion, plan mix, churn, failed-renewal recovery rate, refunds and disputes.
