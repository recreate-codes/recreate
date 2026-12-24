// Checks the account, progress, billing and Pro API against a running Worker.
// `npm run test:local` starts a throwaway Worker with a fake Stripe and runs
// this; or by hand against `npm run dev:worker`:
//   node scripts/api-test.mjs    (BASE=http://localhost:8787 by default)
// The billing part runs only with STRIPE_TEST=1 (test:local sets it), because
// the Worker must be pointed at the fake Stripe this file starts.
import assert from "node:assert/strict";
import { startFakeStripe, signWebhook } from "./fake-stripe.mjs";

const BASE = process.env.BASE ?? "http://localhost:8787";
const login = `tester${Date.now() % 100000}`;
let cookie = "";

async function call(method, path, { body, token, origin = BASE, jar = true, as } = {}) {
  const headers = { origin };
  if (body) headers["content-type"] = "application/json";
  if (token) headers.authorization = `Bearer ${token}`;
  else if (as) headers.cookie = as;
  else if (jar && cookie) headers.cookie = cookie;
  const r = await fetch(BASE + path, { method, headers, body: body && JSON.stringify(body), redirect: "manual" });
  const text = await r.text();
  let data;
  try { data = JSON.parse(text); } catch { data = text; }
  return { status: r.status, data, headers: r.headers };
}

const step = (name) => console.log(`ok  ${name}`);

// Signed out
assert.deepEqual((await call("GET", "/api/me")).data, { user: null });
assert.equal((await call("GET", "/api/progress")).status, 401);
step("signed out: /api/me is null, progress needs sign-in");

// Open redirects are refused
let r = await call("GET", `/auth/dev?login=${login}&next=//evil.example`);
assert.equal(r.headers.get("location"), "/dashboard");
r = await call("GET", `/auth/dev?login=${login}&next=/kv`);
assert.equal(r.status, 302);
assert.equal(r.headers.get("location"), "/kv");
cookie = r.headers.getSetCookie().find((c) => c.startsWith("rc_session=")).split(";")[0];
assert.match(r.headers.getSetCookie().join("\n"), /HttpOnly; Secure; SameSite=Lax/);
assert.equal((await call("GET", "/api/me")).data.user.login, login);
step("dev sign-in sets an HttpOnly session cookie");

// Device flow
r = await call("POST", "/api/cli/device", { body: { device_name: "test-mac" }, jar: false });
const { device_code, user_code } = r.data;
assert.match(user_code, /^[A-Z2-9]{4}-[A-Z2-9]{4}$/);
r = await call("POST", "/api/cli/token", { body: { device_code }, jar: false });
assert.equal(r.data.error, "authorization_pending");
assert.equal((await call("GET", `/api/cli/device?code=${user_code}`)).data.device_name, "test-mac");
assert.equal((await call("POST", "/api/cli/approve", { body: { code: user_code }, origin: "https://evil.example" })).status, 403);
step("device code: pending, and approval from another site is refused");
assert.equal((await call("POST", "/api/cli/approve", { body: { code: user_code.toLowerCase().replace("-", "") } })).data.status, "approved");
r = await call("POST", "/api/cli/token", { body: { device_code }, jar: false });
const token = r.data.token;
assert.match(token, /^rc_/);
assert.equal(r.data.user.login, login);
assert.equal((await call("POST", "/api/cli/token", { body: { device_code }, jar: false })).data.error, "expired_token");
step("device code: approve, one token minted, code can't be reused");

// The CLI token works as Bearer only; the cookie can't post runs.
assert.equal((await call("GET", "/api/me", { token })).data.user.login, login);
assert.equal((await call("POST", "/api/runs", { body: {} })).status, 401);
step("CLI token is accepted, cookie can't upload runs");

// Runs
const pid = crypto.randomUUID();
const run = (stage, passed, extra = {}) =>
  call("POST", "/api/runs", { token, body: { project_id: pid, challenge: "kv", language: "go", stage, passed, ...extra } });
assert.equal((await run(1, true)).data.completed, 1);
r = await run(5, false); // catch-up: stages 1-4 passed before
assert.equal(r.data.completed, 4);
assert.equal(r.data.current_stage, 5);
assert.equal((await run(5, true)).data.current_stage, 6);
assert.equal((await run(2, true)).data.current_stage, 3, "an older run doesn't move current back in the response");
assert.equal((await run(999, true)).status, 400);
assert.equal((await call("POST", "/api/runs", { token, body: { project_id: pid, challenge: "nope", language: "go", stage: 1, passed: true } })).status, 400);
assert.equal((await call("POST", "/api/runs", { token, body: { project_id: pid, challenge: "kv", language: "go", stage: 1, passed: true, at: 9e9 } })).status, 200);
step("runs: pass, catch-up after a failure, bad stage and challenge refused");

// Progress
r = await call("GET", "/api/progress?challenge=kv");
assert.equal(r.data.attempts.length, 1);
const a = r.data.attempts[0];
assert.equal(a.current_stage, 6, "current stage never goes backwards");
assert.equal(a.completed.length, 5);
assert.ok(["bind-to-a-port", "respond-to-ping", "respond-to-many-pings"].every((s) => a.completed.some((c) => c.slug === s)));
assert.ok(a.completed.every((c) => c.at <= Date.now() / 1000 + 1), "no completion is dated in the future");
assert.equal((await call("GET", "/api/progress?challenge=other")).data.attempts.length, 0);
step("progress: 5 stages done, current stage 6");

// Sessions
r = await call("GET", "/api/sessions");
const cli = r.data.sessions.find((s) => s.kind === "cli");
assert.equal(cli.device, "test-mac");
assert.ok(r.data.sessions.find((s) => s.current));
assert.ok(!("token_hash" in cli));
assert.equal((await call("DELETE", `/api/sessions/${cli.id}`)).status, 200);
assert.equal((await call("GET", "/api/me", { token })).data.user, null);
assert.equal((await run(6, true)).status, 401);
step("sessions: list, revoke terminal, revoked token stops working");

// Delete account
assert.equal((await call("DELETE", "/api/me", { body: { confirm: "wrong" } })).status, 400);
r = await call("DELETE", "/api/me", { body: { confirm: login } });
assert.equal(r.status, 200);
assert.deepEqual((await call("GET", "/api/me")).data, { user: null });
step("delete account removes everything and signs out");

if (process.env.STRIPE_TEST === "1") await billingChecks();
else console.log("skip billing and Pro checks (set STRIPE_TEST=1, or run npm run test:local)");

console.log("\nAll API checks passed.");

// ---------- billing and Pro ----------

async function signIn(name, extra = "") {
  const r = await call("GET", `/auth/dev?login=${name}${extra}`, { jar: false });
  return r.headers.getSetCookie().find((c) => c.startsWith("rc_session=")).split(";")[0];
}

async function cliToken(as) {
  const { data } = await call("POST", "/api/cli/device", { body: { device_name: "ci" }, jar: false });
  await call("POST", "/api/cli/approve", { body: { code: data.user_code }, as });
  return (await call("POST", "/api/cli/token", { body: { device_code: data.device_code }, jar: false })).data.token;
}

async function billingChecks() {
  const stripe = await startFakeStripe(Number(process.env.FAKE_STRIPE_PORT ?? 12111));
  const secret = process.env.STRIPE_WEBHOOK_SECRET ?? "whsec_test";
  let evt = 0;
  const webhook = (type, object, { sig, id } = {}) => {
    const body = JSON.stringify({ id: id ?? `evt_${Date.now()}_${++evt}`, type, data: { object } });
    return fetch(`${BASE}/api/stripe/webhook`, { method: "POST", headers: { "stripe-signature": sig ?? signWebhook(body, secret), "content-type": "application/json" }, body }).then(async (r) => ({ status: r.status, data: await r.json() }));
  };
  const pay = (sid) => fetch(`http://127.0.0.1:${stripe.server.address().port}/test/pay/${sid}`, { method: "POST" }).then((r) => r.json());
  const setSub = (sid, patch) => fetch(`http://127.0.0.1:${stripe.server.address().port}/test/subscriptions/${sid}`, { method: "POST", body: JSON.stringify(patch) }).then((r) => r.json());
  const lastSession = () => Object.values(stripe.db.sessions).at(-1);
  const buyer = `buyer${Date.now() % 100000}`;
  try {
    // Signed out: Get Pro sends you to sign in, then back to checkout.
    let r = await call("GET", "/billing/checkout?plan=yearly", { jar: false });
    assert.equal(r.status, 302);
    assert.equal(r.headers.get("location"), "/signin?next=%2Fbilling%2Fcheckout%3Fplan%3Dyearly");
    r = await call("GET", "/api/pro/editorial?challenge=kv&stage=respond-to-ping", { jar: false });
    assert.equal(r.status, 402);
    assert.equal(r.data.signed_in, false);
    step("signed out: checkout asks to sign in, editorial is locked");

    const as = await signIn(buyer);
    const token = await cliToken(as);
    assert.equal((await call("GET", "/billing/checkout?plan=nope", { as })).headers.get("location"), "/#pricing");
    r = await call("GET", "/api/pro/editorial?challenge=kv&stage=respond-to-ping", { as });
    assert.equal(r.status, 402);
    assert.equal(r.data.teaser, "Read the request, ignore it, and write one fixed reply.");
    assert.equal(r.data.has_video, true);
    assert.equal(r.data.has_text, true);
    assert.equal(r.data.has_code, true);
    assert.ok(!JSON.stringify(r.data).includes("PONG"), "free users never get the editorial body");
    assert.ok(!("code" in r.data) && !JSON.stringify(r.data).includes("main.py"), "nor the solution's files");
    assert.equal((await call("GET", "/api/pro/editorial?challenge=kv&stage=bind-to-a-port", { as })).status, 404, "no editorial yet");
    assert.equal((await call("GET", "/api/pro/editorial?challenge=kv&stage=nope", { as })).status, 404);
    const pid = crypto.randomUUID();
    await call("POST", "/api/runs", { token, body: { project_id: pid, challenge: "kv", language: "go", stage: 3, passed: true } });
    const files = [{ path: "app/main.go", content: "package main\n" }, { path: "go.mod", content: "module app\n" }];
    r = await call("POST", "/api/submissions", { token, body: { project_id: pid, files } });
    assert.equal(r.status, 402);
    assert.match(r.data.upgrade_url, /#pricing$/);
    assert.equal((await call("GET", "/api/me", { as })).data.user.plan, "free");
    step("free: editorial locked with a teaser, submit refused with the pricing link");

    // Checkout for Yearly.
    r = await call("GET", "/billing/checkout?plan=yearly", { as });
    let s = lastSession();
    assert.equal(r.headers.get("location"), `https://checkout.stripe.test/pay/${s.id}`);
    assert.equal(s.mode, "subscription");
    assert.equal(s.line_items["0"].price, "price_yearly");
    assert.equal(s.subscription_data.metadata.plan, "yearly");
    assert.match(s.success_url, /\/billing\/success\?session_id=\{CHECKOUT_SESSION_ID\}$/);
    const customer = stripe.db.customers[s.customer];
    assert.equal(customer.metadata.github_login, buyer);
    assert.equal(stripe.calls.at(-1).headers["stripe-version"], "2026-09-30.endive");
    assert.equal(stripe.calls.at(-1).headers.authorization, "Bearer sk_test_fake");
    r = await call("GET", `/api/billing/session?id=${s.id}`, { as });
    assert.equal(r.data.status, "open");
    assert.equal(r.data.plan, "free");
    step("checkout: Yearly session with the customer, price and metadata");

    // Paid. The success page records it before the webhook arrives.
    s = await pay(s.id);
    r = await call("GET", `/api/billing/session?id=${s.id}`, { as });
    assert.equal(r.data.plan, "pro");
    assert.equal(r.data.source, "yearly");
    assert.ok(r.data.renews_at > Date.now() / 1000);
    const other = await signIn(`${buyer}x`);
    assert.equal((await call("GET", `/api/billing/session?id=${s.id}`, { as: other })).status, 404, "someone else's checkout isn't readable");
    const me = (await call("GET", "/api/me", { token })).data.user;
    assert.equal(me.plan, "pro");
    assert.equal(me.plan_source, "yearly");
    step("success page: plan is Pro right away, for this user only");

    // Webhooks: signed, deduplicated.
    const subId = s.subscription;
    assert.equal((await webhook("customer.subscription.updated", { id: subId }, { sig: "t=1,v1=00" })).status, 400);
    const stale = `t=${Math.floor(Date.now() / 1000) - 600},v1=00`;
    assert.equal((await webhook("customer.subscription.updated", { id: subId }, { sig: stale })).status, 400);
    r = await webhook("customer.subscription.updated", { id: subId }, { id: "evt_same" });
    assert.deepEqual(r.data, { received: true });
    r = await webhook("customer.subscription.updated", { id: subId }, { id: "evt_same" });
    assert.equal(r.data.duplicate, true);
    step("webhook: bad and stale signatures refused, repeats ignored");

    // Pro content.
    r = await call("GET", "/api/pro/editorial?challenge=kv&stage=respond-to-ping", { as });
    assert.equal(r.status, 200);
    assert.match(r.data.html, /PONG/);
    assert.equal(r.data.code.length, 1);
    assert.equal(r.data.code[0].language, "Python");
    assert.equal(r.data.code[0].base, null, "the first snapshot is compared with the starter code");
    const main = r.data.code[0].files.find((f) => f.path === "app/main.py");
    assert.equal(main.status, "modified");
    assert.equal(main.diff.replaceAll("+", "").length, main.old.length, "the diff covers the whole old file");
    assert.equal(main.diff.replaceAll("-", "").length, main.new.length, "and the whole new one");
    assert.match(main.new.join("\n"), /pong/);
    assert.ok(!main.old.join("\n").includes("pong"));
    assert.match(r.headers.get("cache-control"), /private/);
    const m = r.data.video.iframe.match(/^https:\/\/customer-testcode\.cloudflarestream\.com\/([^/]+)\/iframe$/);
    assert.ok(m, r.data.video.iframe);
    const [h, p, sig] = m[1].split(".");
    const claims = JSON.parse(Buffer.from(p, "base64url"));
    assert.equal(claims.sub, "0123456789abcdef0123456789abcdef");
    assert.ok(claims.exp > Date.now() / 1000);
    if (process.env.TEST_STREAM_PUBLIC_JWK) {
      const pub = await crypto.subtle.importKey("jwk", JSON.parse(process.env.TEST_STREAM_PUBLIC_JWK), { name: "RSASSA-PKCS1-v1_5", hash: "SHA-256" }, false, ["verify"]);
      assert.ok(await crypto.subtle.verify("RSASSA-PKCS1-v1_5", pub, Buffer.from(sig, "base64url"), new TextEncoder().encode(`${h}.${p}`)), "video token signature");
    }
    step("Pro: editorial HTML, the stage's files with their diff, and a signed video link");

    // Submissions.
    assert.equal((await call("POST", "/api/submissions", { token, body: { project_id: crypto.randomUUID(), files } })).status, 409, "unsynced project");
    assert.equal((await call("POST", "/api/submissions", { token, body: { project_id: pid, files: [{ path: "../x", content: "" }] } })).status, 400);
    assert.equal((await call("POST", "/api/submissions", { token, body: { project_id: pid, files: [{ path: "big", content: "x".repeat(2.1 * 1024 * 1024) }] } })).status, 413);
    assert.equal((await call("POST", "/api/submissions", { as, body: { project_id: pid, files } })).status, 401, "only the CLI submits");
    r = await call("POST", "/api/submissions", { token, body: { project_id: pid, commit: "abc1234", dirty: true, files } });
    assert.equal(r.status, 200);
    assert.equal(r.data.stage, 3);
    assert.equal(r.data.stage_slug, "respond-to-many-pings");
    assert.match(r.data.url, /\/submission\?id=/);
    const subm = r.data.id;
    r = await call("GET", "/api/submissions?challenge=kv", { as });
    assert.equal(r.data.submissions.length, 1);
    assert.equal(r.data.submissions[0].commit_sha, "abc1234");
    assert.ok(!("r2_key" in r.data.submissions[0]));
    r = await call("GET", `/api/submissions/${subm}`, { as });
    assert.deepEqual(r.data.files, files);
    assert.equal((await call("GET", `/api/submissions/${subm}`, { as: other })).status, 404);
    step("submit: highest passed stage recorded, files read back, private to you");

    // Already subscribed: Get Pro goes to the portal instead of a second subscription.
    const sessions = Object.keys(stripe.db.sessions).length;
    r = await call("GET", "/billing/checkout?plan=monthly", { as });
    assert.equal(r.headers.get("location"), `https://billing.stripe.test/session/${s.customer}`);
    assert.equal(Object.keys(stripe.db.sessions).length, sessions);
    assert.equal((await call("POST", "/api/billing/portal", { as, origin: "https://evil.example" })).status, 403);
    assert.match((await call("POST", "/api/billing/portal", { as })).data.url, /billing\.stripe\.test/);
    step("portal: no double subscription, cross-site portal call refused");

    // Cancel in the portal: Pro until the period ends.
    await setSub(subId, { cancel_at_period_end: true });
    await webhook("customer.subscription.updated", { id: subId });
    r = await call("GET", "/api/billing", { as });
    assert.equal(r.data.plan, "pro");
    assert.equal(r.data.renews_at, null);
    assert.ok(r.data.pro_until > Date.now() / 1000);
    // A failed renewal: still Pro while Stripe retries, with a warning.
    await setSub(subId, { cancel_at_period_end: false, status: "past_due" });
    await webhook("invoice.payment_failed", { id: "in_1", parent: { subscription_details: { subscription: subId } } });
    r = await call("GET", "/api/me", { as });
    assert.equal(r.data.user.plan, "pro");
    assert.equal(r.data.user.payment_failed, true);
    // Ended.
    await setSub(subId, { status: "canceled" });
    await webhook("customer.subscription.deleted", { id: subId });
    assert.equal((await call("GET", "/api/me", { as })).data.user.plan, "free");
    assert.equal((await call("GET", "/api/pro/editorial?challenge=kv&stage=respond-to-ping", { as })).status, 402);
    assert.equal((await call("POST", "/api/submissions", { token, body: { project_id: pid, files } })).status, 402);
    assert.equal((await call("GET", "/api/submissions?challenge=kv", { as })).data.submissions.length, 1, "old submissions stay readable");
    step("cancel, failed payment and end: Pro until the end date, then Free");

    // Lifetime, then a full refund.
    r = await call("GET", "/billing/checkout?plan=lifetime", { as });
    s = lastSession();
    assert.equal(s.mode, "payment");
    assert.equal(s.payment_intent_data.metadata.plan, "lifetime");
    s = await pay(s.id);
    await webhook("checkout.session.completed", s);
    r = await call("GET", "/api/billing", { as });
    assert.equal(r.data.source, "lifetime");
    assert.equal((await call("GET", "/billing/checkout?plan=yearly", { as })).headers.get("location"), "/settings?billing=lifetime");
    await webhook("charge.refunded", { id: "ch_1", payment_intent: s.payment_intent, refunded: false });
    assert.equal((await call("GET", "/api/billing", { as })).data.plan, "pro", "a partial refund keeps Lifetime");
    await webhook("charge.refunded", { id: "ch_1", payment_intent: s.payment_intent, refunded: true });
    assert.equal((await call("GET", "/api/billing", { as })).data.plan, "free");
    step("Lifetime: one payment gives Pro, a full refund takes it back");

    // Lifetime while subscribed stops the renewal; deleting the account cancels at once.
    const c = await signIn(`${buyer}c`);
    await call("GET", "/billing/checkout?plan=monthly", { as: c });
    const monthly = await pay(lastSession().id);
    await webhook("checkout.session.completed", monthly);
    await call("GET", "/billing/checkout?plan=lifetime", { as: c });
    const life = await pay(lastSession().id);
    await webhook("checkout.session.completed", life);
    assert.equal(stripe.db.subscriptions[monthly.subscription].cancel_at_period_end, true);
    assert.equal((await call("GET", "/api/billing", { as: c })).data.source, "lifetime");
    const login = `${buyer}c`;
    assert.equal((await call("DELETE", "/api/me", { as: c, body: { confirm: login } })).status, 200);
    assert.equal(stripe.db.subscriptions[monthly.subscription].status, "canceled");
    step("Lifetime stops a running subscription; deleting the account cancels it");

    // Local development: Pro without Stripe.
    const dev = await signIn(`${buyer}d`, "&plan=pro");
    r = await call("GET", "/api/me", { as: dev });
    assert.equal(r.data.user.plan, "pro");
    assert.equal(r.data.user.plan_source, "grant");
    step("dev sign-in with plan=pro");
  } finally {
    stripe.close();
  }
}
