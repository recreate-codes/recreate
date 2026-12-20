// Checks the account and progress API against a running Worker:
//   npm run build && npx wrangler d1 migrations apply recreate --local
//   npx wrangler dev --local     (with DEV_LOGIN=1 in .dev.vars)
//   node scripts/api-test.mjs    (BASE=http://localhost:8787 by default)
import assert from "node:assert/strict";

const BASE = process.env.BASE ?? "http://localhost:8787";
const login = `tester${Date.now() % 100000}`;
let cookie = "";

async function call(method, path, { body, token, origin = BASE, jar = true } = {}) {
  const headers = { origin };
  if (body) headers["content-type"] = "application/json";
  if (token) headers.authorization = `Bearer ${token}`;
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

console.log("\nAll API checks passed.");
