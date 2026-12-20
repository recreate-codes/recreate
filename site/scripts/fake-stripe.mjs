// A tiny in-memory stand-in for the parts of the Stripe API the Worker uses,
// so billing can be tested with no network and no Stripe account.
// The test drives it through /test/* routes, like a learner paying would.
import { createServer } from "node:http";
import { createHmac } from "node:crypto";

export function startFakeStripe(port = 12111) {
  const db = { customers: {}, sessions: {}, subscriptions: {} };
  const calls = [];
  let n = 0;
  const id = (p) => `${p}_test${++n}`;
  const DAY = 86400;
  const now = () => Math.floor(Date.now() / 1000);

  // Turns Stripe's a[b][0][c]=v form back into an object.
  function parseForm(text) {
    const out = {};
    for (const [k, v] of new URLSearchParams(text)) {
      const parts = k.split(/\[|\]\[|\]/).filter(Boolean);
      let o = out;
      parts.forEach((p, i) => {
        if (i === parts.length - 1) o[p] = v;
        else o = o[p] ??= {};
      });
    }
    return out;
  }

  function makeSubscription(session) {
    const price = session.line_items["0"].price;
    const sub = {
      id: id("sub"),
      object: "subscription",
      customer: session.customer,
      status: "active",
      cancel_at_period_end: false,
      cancel_at: null,
      metadata: session.subscription_data?.metadata ?? {},
      items: { data: [{ price: { id: price, recurring: { interval: session.metadata.plan === "yearly" ? "year" : "month" } }, current_period_end: now() + 30 * DAY }] },
    };
    db.subscriptions[sub.id] = sub;
    return sub;
  }

  const routes = [
    ["POST", /^\/v1\/customers$/, (b) => (db.customers[(b.id = id("cus"))] = { ...b, object: "customer" })],
    ["POST", /^\/v1\/checkout\/sessions$/, (b) => {
      const sid = id("cs");
      const s = { ...b, id: sid, object: "checkout.session", status: "open", payment_status: "unpaid", url: `https://checkout.stripe.test/pay/${sid}` };
      return (db.sessions[s.id] = s);
    }],
    ["GET", /^\/v1\/checkout\/sessions\/(\w+)$/, (_, [sid]) => db.sessions[sid]],
    ["POST", /^\/v1\/billing_portal\/sessions$/, (b) => ({ id: id("bps"), url: `https://billing.stripe.test/session/${b.customer}` })],
    ["GET", /^\/v1\/subscriptions\/(\w+)$/, (_, [sid]) => db.subscriptions[sid]],
    ["POST", /^\/v1\/subscriptions\/(\w+)$/, (b, [sid]) => {
      const s = db.subscriptions[sid];
      if (s && "cancel_at_period_end" in b) s.cancel_at_period_end = b.cancel_at_period_end === "true";
      return s;
    }],
    ["DELETE", /^\/v1\/subscriptions\/(\w+)$/, (_, [sid]) => {
      const s = db.subscriptions[sid];
      if (s) s.status = "canceled";
      return s;
    }],
    // Test controls: the learner pays, or a subscription changes.
    ["POST", /^\/test\/pay\/(\w+)$/, (_, [sid]) => {
      const s = db.sessions[sid];
      s.status = "complete";
      s.payment_status = "paid";
      if (s.mode === "subscription") s.subscription = makeSubscription(s).id;
      else {
        s.payment_intent = id("pi");
        s.amount_total = 25000;
        s.currency = "usd";
      }
      return s;
    }],
    ["POST", /^\/test\/subscriptions\/(\w+)$/, (b, [sid]) => Object.assign(db.subscriptions[sid], b)],
  ];

  const server = createServer(async (req, res) => {
    let text = "";
    for await (const c of req) text += c;
    const url = new URL(req.url, "http://x");
    calls.push({ method: req.method, path: url.pathname, headers: req.headers });
    const body = req.url.startsWith("/test/") ? (text ? JSON.parse(text) : {}) : parseForm(text);
    for (const [m, re, fn] of routes) {
      const match = req.method === m && url.pathname.match(re);
      if (!match) continue;
      const out = fn(body, match.slice(1));
      res.writeHead(out ? 200 : 404, { "content-type": "application/json" });
      res.end(JSON.stringify(out ?? { error: { message: "No such object", code: "resource_missing" } }));
      return;
    }
    res.writeHead(404, { "content-type": "application/json" });
    res.end(JSON.stringify({ error: { message: `fake-stripe: no route ${req.method} ${url.pathname}` } }));
  });
  return new Promise((ok) => server.listen(port, "127.0.0.1", () => ok({ server, db, calls, close: () => server.close() })));
}

// Signs a webhook body the way Stripe does: t=<time>,v1=hmac(secret, t.body).
export function signWebhook(body, secret, t = Math.floor(Date.now() / 1000)) {
  return `t=${t},v1=${createHmac("sha256", secret).update(`${t}.${body}`).digest("hex")}`;
}
