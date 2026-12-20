// Pro plans with Stripe: Checkout, the Billing Portal, and the webhook that
// keeps D1 in step with Stripe.
//
// Stripe is the source of truth. Each webhook only says "something changed";
// we re-read the subscription from Stripe and store what it says now, so
// events that arrive late, twice or out of order can't leave a wrong plan.

import { HttpError, json, now, redirect, type Auth, type Env, type User } from "./http";
import { StripeError, stripe, verifyWebhook } from "./stripe";

export type PlanKey = "monthly" | "yearly" | "lifetime";
// Statuses where a subscription still gives Pro. past_due means a renewal
// failed and Stripe is retrying; Stripe ends it if the retries fail.
const LIVE = ["active", "trialing", "past_due"];
const LIVE_SQL = `('${LIVE.join("','")}')`;

function priceFor(env: Env, plan: string | null): string | undefined {
  if (plan === "monthly") return env.STRIPE_PRICE_MONTHLY;
  if (plan === "yearly") return env.STRIPE_PRICE_YEARLY;
  if (plan === "lifetime") return env.STRIPE_PRICE_LIFETIME;
}

type SubRow = { id: string; status: string; interval: string | null; current_period_end: number | null; cancel_at_period_end: number; cancel_at: number | null };

async function liveSubscription(env: Env, userId: number): Promise<SubRow | null> {
  return env.DB.prepare(
    `SELECT id, status, interval, current_period_end, cancel_at_period_end, cancel_at FROM subscriptions
      WHERE user_id = ? AND status IN ${LIVE_SQL} ORDER BY updated_at DESC LIMIT 1`,
  )
    .bind(userId)
    .first<SubRow>();
}

async function hasLifetime(env: Env, userId: number): Promise<boolean> {
  return !!(await env.DB.prepare("SELECT 1 FROM purchases WHERE user_id = ? AND status = 'paid' LIMIT 1").bind(userId).first());
}

// Works out free or pro from every source, and fixes the cached users.plan if
// it changed (a hand-given Pro can run out with no event to tell us).
export async function refreshPlan(env: Env, userId: number, cached?: string): Promise<"free" | "pro"> {
  const row = await env.DB.prepare(
    `SELECT (EXISTS (SELECT 1 FROM purchases WHERE user_id = ?1 AND status = 'paid')
          OR EXISTS (SELECT 1 FROM subscriptions WHERE user_id = ?1 AND status IN ${LIVE_SQL})
          OR EXISTS (SELECT 1 FROM pro_grants WHERE user_id = ?1 AND (until IS NULL OR until > ?2))) AS pro`,
  )
    .bind(userId, now())
    .first<{ pro: number }>();
  const plan = row?.pro ? "pro" : "free";
  if (plan !== cached) await env.DB.prepare("UPDATE users SET plan = ? WHERE id = ?").bind(plan, userId).run();
  return plan;
}

export async function isPro(env: Env, user: User): Promise<boolean> {
  return (await refreshPlan(env, user.id, user.plan)) === "pro";
}

// What the settings page, /api/me and `recreate whoami` show.
export async function billingInfo(env: Env, user: User) {
  const plan = await refreshPlan(env, user.id, user.plan);
  const base = { plan, source: null as string | null, renews_at: null as number | null, pro_until: null as number | null, payment_failed: false, can_manage: !!user.stripe_customer_id };
  if (plan === "free") return base;
  if (await hasLifetime(env, user.id)) return { ...base, source: "lifetime" };
  const sub = await liveSubscription(env, user.id);
  if (sub) {
    const ending = !!sub.cancel_at_period_end || !!sub.cancel_at;
    return {
      ...base,
      source: sub.interval === "year" ? "yearly" : "monthly",
      renews_at: ending ? null : sub.current_period_end,
      pro_until: ending ? (sub.cancel_at ?? sub.current_period_end) : null,
      payment_failed: sub.status === "past_due",
    };
  }
  const grant = await env.DB.prepare("SELECT until FROM pro_grants WHERE user_id = ? AND (until IS NULL OR until > ?) ORDER BY until IS NULL DESC, until DESC LIMIT 1")
    .bind(user.id, now())
    .first<{ until: number | null }>();
  return { ...base, source: "grant", pro_until: grant?.until ?? null };
}

// One Stripe customer per user, made the first time they check out.
async function ensureCustomer(env: Env, user: User): Promise<string> {
  if (user.stripe_customer_id) return user.stripe_customer_id;
  const c = await stripe(env, "POST", "/customers", {
    email: user.email ?? undefined,
    name: user.name ?? user.login,
    metadata: { user_id: user.id, github_login: user.login },
  }, `customer-${user.id}`);
  // If two tabs raced, keep whichever was saved first.
  await env.DB.prepare("UPDATE users SET stripe_customer_id = ? WHERE id = ? AND stripe_customer_id IS NULL").bind(c.id, user.id).run();
  const row = await env.DB.prepare("SELECT stripe_customer_id FROM users WHERE id = ?").bind(user.id).first<{ stripe_customer_id: string }>();
  return row!.stripe_customer_id;
}

// GET /billing/checkout?plan=monthly|yearly|lifetime: the Get Pro buttons.
export async function billingCheckout(env: Env, url: URL, auth: Auth | null): Promise<Response> {
  const plan = url.searchParams.get("plan");
  const price = priceFor(env, plan);
  if (!plan || !["monthly", "yearly", "lifetime"].includes(plan)) return redirect("/#pricing");
  if (!auth) return redirect(`/signin?next=${encodeURIComponent(url.pathname + url.search)}`);
  if (!price) throw new HttpError(503, `Payments aren't set up yet (STRIPE_PRICE_${plan.toUpperCase()} is missing).`);
  const { user } = auth;

  if (await hasLifetime(env, user.id)) return redirect("/settings?billing=lifetime");
  const sub = await liveSubscription(env, user.id);
  // Already subscribed: switching Monthly and Yearly, or resuming, is done in the portal.
  if (sub && plan !== "lifetime") return redirect(await portalURL(env, url, user));

  const customer = await ensureCustomer(env, user);
  const meta = { user_id: user.id, plan };
  const session = await stripe(env, "POST", "/checkout/sessions", {
    mode: plan === "lifetime" ? "payment" : "subscription",
    customer,
    client_reference_id: String(user.id),
    line_items: [{ price, quantity: 1 }],
    success_url: `${url.origin}/billing/success?session_id={CHECKOUT_SESSION_ID}`,
    cancel_url: `${url.origin}/#pricing`,
    allow_promotion_codes: true,
    metadata: meta,
    ...(plan === "lifetime" ? { payment_intent_data: { metadata: meta } } : { subscription_data: { metadata: meta } }),
    ...(env.STRIPE_AUTOMATIC_TAX === "1" ? { automatic_tax: { enabled: true }, customer_update: { address: "auto", name: "auto" } } : {}),
  });
  return redirect(session.url);
}

// GET /api/billing/session?id=cs_...: the success page confirms the purchase.
// It records it at once, so the learner doesn't wait for the webhook.
export async function billingSession(env: Env, url: URL, { user }: Auth): Promise<Response> {
  const id = url.searchParams.get("id") ?? "";
  if (!/^cs_[A-Za-z0-9_]+$/.test(id)) throw new HttpError(400, "Missing checkout session id.");
  let s: any;
  try {
    s = await stripe(env, "GET", `/checkout/sessions/${id}`);
  } catch (err) {
    if (err instanceof StripeError && err.status === 404) throw new HttpError(404, "No such checkout.");
    throw err;
  }
  if (s.client_reference_id !== String(user.id)) throw new HttpError(404, "No such checkout.");
  if (s.status === "complete") await syncCheckout(env, s);
  const info = await billingInfo(env, { ...user, plan: "" });
  return json({ status: s.status, payment_status: s.payment_status, ...info });
}

async function portalURL(env: Env, url: URL, user: User): Promise<string> {
  if (!user.stripe_customer_id) throw new HttpError(400, "There's no billing to manage yet.");
  const p = await stripe(env, "POST", "/billing_portal/sessions", { customer: user.stripe_customer_id, return_url: `${url.origin}/settings` });
  return p.url;
}

// POST /api/billing/portal: Manage billing on the settings page.
export async function billingPortal(env: Env, url: URL, { user }: Auth): Promise<Response> {
  return json({ url: await portalURL(env, url, user) });
}

// ---------- webhook ----------

export async function stripeWebhook(req: Request, env: Env): Promise<Response> {
  if (!env.STRIPE_WEBHOOK_SECRET) throw new HttpError(503, "STRIPE_WEBHOOK_SECRET is missing.");
  const raw = await req.text();
  const event = await verifyWebhook(raw, req.headers.get("stripe-signature"), env.STRIPE_WEBHOOK_SECRET);
  if (typeof event?.id !== "string") throw new HttpError(400, "Not a Stripe event.");
  const seen = await env.DB.prepare("SELECT 1 FROM stripe_events WHERE id = ?").bind(event.id).first();
  if (seen) return json({ received: true, duplicate: true });
  // Recorded only after it was handled: if handling throws, Stripe retries.
  await handleEvent(env, event);
  await env.DB.prepare("INSERT OR IGNORE INTO stripe_events (id, type, received_at) VALUES (?, ?, ?)").bind(event.id, String(event.type), now()).run();
  return json({ received: true });
}

async function handleEvent(env: Env, event: any) {
  const o = event.data?.object ?? {};
  switch (event.type) {
    case "checkout.session.completed":
    case "checkout.session.async_payment_succeeded":
      return syncCheckout(env, o);
    case "customer.subscription.created":
    case "customer.subscription.updated":
    case "customer.subscription.deleted":
    case "customer.subscription.paused":
    case "customer.subscription.resumed":
      return syncSubscription(env, o.id);
    case "invoice.paid":
    case "invoice.payment_failed": {
      const sub = o.subscription ?? o.parent?.subscription_details?.subscription;
      if (sub) await syncSubscription(env, typeof sub === "string" ? sub : sub.id);
      return;
    }
    case "charge.refunded":
      // Only a full refund ends Lifetime.
      if (o.refunded) await setPurchaseStatus(env, o.payment_intent, "refunded");
      return;
    case "charge.dispute.created":
      return setPurchaseStatus(env, o.payment_intent, "disputed");
    case "charge.dispute.closed":
      if (o.status === "won") await setPurchaseStatus(env, o.payment_intent, "paid");
      return;
  }
}

async function userForCustomer(env: Env, customer: string, metaUserId?: string): Promise<number | null> {
  const row = await env.DB.prepare("SELECT id FROM users WHERE stripe_customer_id = ?").bind(customer).first<{ id: number }>();
  if (row) return row.id;
  const id = Number(metaUserId);
  if (!Number.isInteger(id)) return null;
  const res = await env.DB.prepare("UPDATE users SET stripe_customer_id = ? WHERE id = ? AND stripe_customer_id IS NULL").bind(customer, id).run();
  return res.meta.changes ? id : null;
}

export async function syncSubscription(env: Env, id: string) {
  let sub: any;
  try {
    sub = await stripe(env, "GET", `/subscriptions/${id}`);
  } catch (err) {
    if (err instanceof StripeError && err.status === 404) return;
    throw err;
  }
  const customer = typeof sub.customer === "string" ? sub.customer : sub.customer?.id;
  const userId = await userForCustomer(env, customer, sub.metadata?.user_id);
  if (!userId) {
    console.warn("subscription for an unknown customer", id, customer);
    return;
  }
  const item = sub.items?.data?.[0];
  // Since 2025-03-31 the billing period is on the subscription item.
  const periodEnd = item?.current_period_end ?? sub.current_period_end ?? null;
  await env.DB.prepare(
    `INSERT INTO subscriptions (id, user_id, price_id, interval, status, current_period_end, cancel_at_period_end, cancel_at, updated_at)
     VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
     ON CONFLICT (id) DO UPDATE SET price_id = excluded.price_id, interval = excluded.interval, status = excluded.status,
       current_period_end = excluded.current_period_end, cancel_at_period_end = excluded.cancel_at_period_end,
       cancel_at = excluded.cancel_at, updated_at = excluded.updated_at`,
  )
    .bind(id, userId, item?.price?.id ?? "", item?.price?.recurring?.interval ?? null, sub.status, periodEnd, sub.cancel_at_period_end ? 1 : 0, sub.cancel_at ?? null, now())
    .run();
  await refreshPlan(env, userId);
}

export async function syncCheckout(env: Env, s: any) {
  const userId = Number(s.client_reference_id ?? s.metadata?.user_id);
  if (!Number.isInteger(userId) || !(await env.DB.prepare("SELECT 1 FROM users WHERE id = ?").bind(userId).first())) {
    console.warn("checkout for an unknown user", s.id);
    return;
  }
  const customer = typeof s.customer === "string" ? s.customer : s.customer?.id;
  if (customer) await env.DB.prepare("UPDATE users SET stripe_customer_id = ? WHERE id = ? AND stripe_customer_id IS NULL").bind(customer, userId).run();

  if (s.mode === "subscription" && s.subscription) {
    await syncSubscription(env, typeof s.subscription === "string" ? s.subscription : s.subscription.id);
    return;
  }
  if (s.mode === "payment" && s.payment_status === "paid") {
    const pi = typeof s.payment_intent === "string" ? s.payment_intent : s.payment_intent?.id ?? null;
    await env.DB.prepare(
      `INSERT OR IGNORE INTO purchases (id, user_id, payment_intent_id, price_id, amount, currency, status, created_at)
       VALUES (?, ?, ?, ?, ?, ?, 'paid', ?)`,
    )
      .bind(s.id, userId, pi, env.STRIPE_PRICE_LIFETIME ?? null, s.amount_total ?? 0, s.currency ?? "usd", now())
      .run();
    // Lifetime replaces a subscription: stop it renewing, keep the paid-for time.
    const subs = await env.DB.prepare(`SELECT id FROM subscriptions WHERE user_id = ? AND status IN ${LIVE_SQL} AND cancel_at_period_end = 0`)
      .bind(userId)
      .all<{ id: string }>();
    for (const { id } of subs.results) {
      await stripe(env, "POST", `/subscriptions/${id}`, { cancel_at_period_end: true }, `lifetime-${s.id}-${id}`);
      await syncSubscription(env, id);
    }
    await refreshPlan(env, userId);
  }
}

async function setPurchaseStatus(env: Env, paymentIntent: unknown, status: "paid" | "refunded" | "disputed") {
  if (typeof paymentIntent !== "string") return;
  const row = await env.DB.prepare("UPDATE purchases SET status = ? WHERE payment_intent_id = ? RETURNING user_id").bind(status, paymentIntent).first<{ user_id: number }>();
  if (row) await refreshPlan(env, row.user_id);
}

// ---------- account deletion and local development ----------

// Cancels every live subscription now, before the account is deleted.
export async function cancelAllForDeletion(env: Env, user: User) {
  const subs = await env.DB.prepare(`SELECT id FROM subscriptions WHERE user_id = ? AND status IN ${LIVE_SQL}`).bind(user.id).all<{ id: string }>();
  for (const { id } of subs.results) {
    try {
      await stripe(env, "DELETE", `/subscriptions/${id}`);
    } catch (err) {
      if (err instanceof StripeError && err.status === 404) continue;
      throw new HttpError(502, "Couldn't cancel your subscription with Stripe, so nothing was deleted. Please try again.");
    }
  }
}

export async function grantDevPro(env: Env, userId: number) {
  const has = await env.DB.prepare("SELECT 1 FROM pro_grants WHERE user_id = ? AND reason = 'dev'").bind(userId).first();
  if (!has) await env.DB.prepare("INSERT INTO pro_grants (user_id, reason, until, created_at) VALUES (?, 'dev', NULL, ?)").bind(userId, now()).run();
  await refreshPlan(env, userId);
}
