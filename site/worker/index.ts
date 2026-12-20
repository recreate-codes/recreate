// The re:Create Worker. Static pages are served straight from ./dist; this code
// runs only for /api/* and /auth/* (see run_worker_first in wrangler.jsonc).
//
// Browsers sign in with GitHub and get an HttpOnly session cookie. The CLI signs
// in with a device code (`recreate login`) and sends a Bearer token. Tokens are
// stored only as SHA-256 hashes.

export interface Env {
  DB: D1Database;
  ASSETS: Fetcher;
  GITHUB_CLIENT_ID: string;
  GITHUB_CLIENT_SECRET?: string;
  // "1" turns on /auth/dev?login=name, which signs in without GitHub. Local only:
  // set it in .dev.vars, never in production.
  DEV_LOGIN?: string;
}

type User = {
  id: number;
  github_id: number;
  login: string;
  name: string | null;
  avatar_url: string | null;
  email: string | null;
  plan: string;
  created_at: number;
};
type Session = { token_hash: string; id: string; user_id: number; kind: "web" | "cli"; window_start: number; window_count: number };
type Auth = { user: User; session: Session };
type Manifest = Record<string, { title: string; stages: { slug: string; title: string; order: number }[] }>;

const COOKIE = "rc_session";
const DAY = 86400;
const WEB_TTL = 30 * DAY;
const CLI_TTL = 365 * DAY;
const DEVICE_TTL = 600;
const POLL_INTERVAL = 3;
const RUNS_PER_MINUTE = 30;

const now = () => Math.floor(Date.now() / 1000);

export default {
  async fetch(req: Request, env: Env): Promise<Response> {
    try {
      return await route(req, env);
    } catch (err) {
      if (err instanceof HttpError) return json({ error: err.message }, err.status);
      console.error(err);
      return json({ error: "Something went wrong on our side." }, 500);
    }
  },
} satisfies ExportedHandler<Env>;

class HttpError extends Error {
  constructor(public status: number, message: string) {
    super(message);
  }
}

async function route(req: Request, env: Env): Promise<Response> {
  const url = new URL(req.url);
  const path = url.pathname.replace(/\/+$/, "") || "/";
  const m = req.method;

  if (path === "/auth/github" && m === "GET") return githubStart(req, env, url);
  if (path === "/auth/github/callback" && m === "GET") return githubCallback(req, env, url);
  if (path === "/auth/dev" && m === "GET") return devLogin(req, env, url);
  if (path === "/auth/logout" && m === "POST") return logout(req, env);

  if (path === "/api/me" && m === "GET") {
    const auth = await authenticate(req, env);
    return json({ user: auth ? publicUser(auth.user) : null });
  }
  if (path === "/api/me" && m === "DELETE") return deleteAccount(req, env);
  if (path === "/api/progress" && m === "GET") return progress(req, env, url);
  if (path === "/api/runs" && m === "POST") return recordRun(req, env);
  if (path === "/api/sessions" && m === "GET") return listSessions(req, env);
  if (path.startsWith("/api/sessions/") && m === "DELETE") return revokeSession(req, env, path.slice("/api/sessions/".length));

  if (path === "/api/cli/device" && m === "POST") return deviceStart(req, env, url);
  if (path === "/api/cli/device" && m === "GET") return deviceInfo(req, env, url);
  if (path === "/api/cli/approve" && m === "POST") return deviceApprove(req, env);
  if (path === "/api/cli/token" && m === "POST") return deviceToken(req, env);
  if (path === "/api/cli/logout" && m === "POST") return cliLogout(req, env);

  if (path.startsWith("/api/") || path.startsWith("/auth/")) return json({ error: "Not found." }, 404);
  return env.ASSETS.fetch(req);
}

// ---------- helpers ----------

function json(body: unknown, status = 200, headers: HeadersInit = {}): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "content-type": "application/json; charset=utf-8", "cache-control": "no-store", ...headers },
  });
}

function redirect(to: string, headers: Record<string, string | string[]> = {}): Response {
  const h = new Headers({ location: to, "cache-control": "no-store" });
  for (const [k, v] of Object.entries(headers)) for (const one of [v].flat()) h.append(k, one);
  return new Response(null, { status: 302, headers: h });
}

function randomToken(bytes = 32): string {
  const b = crypto.getRandomValues(new Uint8Array(bytes));
  return btoa(String.fromCharCode(...b)).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
}

async function sha256(s: string): Promise<string> {
  const d = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(s));
  return [...new Uint8Array(d)].map((x) => x.toString(16).padStart(2, "0")).join("");
}

// No 0/O, 1/I/L, so the code is easy to read off a terminal.
const CODE_ALPHABET = "ABCDEFGHJKMNPQRSTUVWXYZ23456789";
function userCode(): string {
  const b = crypto.getRandomValues(new Uint8Array(8));
  const s = [...b].map((x) => CODE_ALPHABET[x % CODE_ALPHABET.length]).join("");
  return `${s.slice(0, 4)}-${s.slice(4)}`;
}

function cookies(req: Request): Record<string, string> {
  const out: Record<string, string> = {};
  for (const part of (req.headers.get("cookie") ?? "").split(";")) {
    const [k, ...v] = part.trim().split("=");
    if (k) out[k] = decodeURIComponent(v.join("="));
  }
  return out;
}

function cookie(name: string, value: string, maxAge: number): string {
  return `${name}=${encodeURIComponent(value)}; Path=/; HttpOnly; Secure; SameSite=Lax; Max-Age=${maxAge}`;
}

// Only same-site paths, so a crafted ?next= can't send people elsewhere.
function safeNext(next: string | null): string {
  if (!next || !next.startsWith("/") || next.startsWith("//") || next.startsWith("/\\")) return "/dashboard";
  return next;
}

// Cookie-authenticated writes must come from our own pages.
function requireSameOrigin(req: Request) {
  const origin = req.headers.get("origin");
  const site = req.headers.get("sec-fetch-site");
  if (origin ? origin !== new URL(req.url).origin : site !== null && site !== "same-origin") {
    throw new HttpError(403, "Cross-site request refused.");
  }
}

async function readJSON<T>(req: Request): Promise<T> {
  try {
    return (await req.json()) as T;
  } catch {
    throw new HttpError(400, "Send a JSON body.");
  }
}

function publicUser(u: User) {
  return { login: u.login, name: u.name, avatar_url: u.avatar_url, plan: u.plan, created_at: u.created_at };
}

// ---------- sessions ----------

async function createSession(env: Env, userId: number, kind: "web" | "cli", device: string | null) {
  const token = (kind === "cli" ? "rc_" : "") + randomToken();
  const t = now();
  await env.DB.prepare(
    "INSERT INTO sessions (token_hash, id, user_id, kind, device, created_at, last_used_at, expires_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
  )
    .bind(await sha256(token), randomToken(9), userId, kind, device, t, t, t + (kind === "web" ? WEB_TTL : CLI_TTL))
    .run();
  return token;
}

// Finds the signed-in user from the Bearer token (CLI) or the session cookie (web).
// allow limits which kind of session may be used.
async function authenticate(req: Request, env: Env, allow: ("web" | "cli")[] = ["web", "cli"]): Promise<Auth | null> {
  const bearer = req.headers.get("authorization")?.match(/^Bearer\s+(\S+)$/i)?.[1];
  const token = bearer ?? cookies(req)[COOKIE];
  if (!token) return null;
  const row = await env.DB.prepare(
    `SELECT s.token_hash, s.id AS session_id, s.kind, s.last_used_at, s.window_start, s.window_count, u.*
       FROM sessions s JOIN users u ON u.id = s.user_id
      WHERE s.token_hash = ? AND s.expires_at > ?`,
  )
    .bind(await sha256(token), now())
    .first<User & { token_hash: string; session_id: string; kind: "web" | "cli"; last_used_at: number; window_start: number; window_count: number }>();
  if (!row || !allow.includes(row.kind)) return null;
  // A cookie-only session can't be replayed as a Bearer token and the other way round.
  if ((bearer !== undefined) !== (row.kind === "cli")) return null;
  if (now() - row.last_used_at > 3600) {
    await env.DB.prepare("UPDATE sessions SET last_used_at = ? WHERE token_hash = ?").bind(now(), row.token_hash).run();
  }
  const { token_hash, session_id, kind, last_used_at: _, window_start, window_count, ...user } = row;
  return { user: user as User, session: { token_hash, id: session_id, user_id: user.id, kind, window_start, window_count } };
}

async function requireAuth(req: Request, env: Env, allow?: ("web" | "cli")[]): Promise<Auth> {
  const auth = await authenticate(req, env, allow);
  if (!auth) throw new HttpError(401, "Sign in first.");
  if (auth.session.kind === "web" && req.method !== "GET") requireSameOrigin(req);
  return auth;
}

async function upsertUser(env: Env, gh: { id: number; login: string; name: string | null; avatar_url: string | null; email: string | null }): Promise<number> {
  const row = await env.DB.prepare(
    `INSERT INTO users (github_id, login, name, avatar_url, email, created_at) VALUES (?, ?, ?, ?, ?, ?)
     ON CONFLICT (github_id) DO UPDATE SET login = excluded.login, name = excluded.name,
       avatar_url = excluded.avatar_url, email = COALESCE(excluded.email, users.email)
     RETURNING id`,
  )
    .bind(gh.id, gh.login, gh.name, gh.avatar_url, gh.email, now())
    .first<{ id: number }>();
  return row!.id;
}

async function signedIn(env: Env, userId: number, next: string, req: Request): Promise<Response> {
  const token = await createSession(env, userId, "web", deviceLabel(req.headers.get("user-agent")));
  return redirect(next, { "set-cookie": [cookie(COOKIE, token, WEB_TTL), cookie("rc_state", "", 0)] });
}

function deviceLabel(ua: string | null): string {
  if (!ua) return "Browser";
  const browser = /Edg\//.test(ua) ? "Edge" : /Firefox\//.test(ua) ? "Firefox" : /Chrome\//.test(ua) ? "Chrome" : /Safari\//.test(ua) ? "Safari" : "Browser";
  const os = /Mac OS X/.test(ua) ? "macOS" : /Windows/.test(ua) ? "Windows" : /Android/.test(ua) ? "Android" : /iPhone|iPad/.test(ua) ? "iOS" : /Linux/.test(ua) ? "Linux" : "";
  return os ? `${browser} on ${os}` : browser;
}

// ---------- web sign-in ----------

function githubStart(req: Request, env: Env, url: URL): Response {
  if (!env.GITHUB_CLIENT_ID) throw new HttpError(503, "GitHub sign-in isn't set up yet (GITHUB_CLIENT_ID is empty).");
  const state = randomToken(16);
  const next = safeNext(url.searchParams.get("next"));
  const gh = new URL("https://github.com/login/oauth/authorize");
  gh.searchParams.set("client_id", env.GITHUB_CLIENT_ID);
  gh.searchParams.set("redirect_uri", `${url.origin}/auth/github/callback`);
  gh.searchParams.set("scope", "read:user user:email");
  gh.searchParams.set("state", state);
  gh.searchParams.set("allow_signup", "true");
  return redirect(gh.toString(), { "set-cookie": cookie("rc_state", `${state}|${next}`, 600) });
}

async function githubCallback(req: Request, env: Env, url: URL): Promise<Response> {
  const [state, next] = (cookies(req).rc_state ?? "").split("|");
  const fail = (why: string) => redirect(`/signin?error=${encodeURIComponent(why)}`, { "set-cookie": cookie("rc_state", "", 0) });
  if (url.searchParams.get("error")) return fail("GitHub sign-in was cancelled.");
  if (!state || state !== url.searchParams.get("state")) return fail("That sign-in link expired. Please try again.");
  const code = url.searchParams.get("code");
  if (!code || !env.GITHUB_CLIENT_SECRET) return fail("GitHub sign-in isn't set up yet.");

  const tokenRes = await fetch("https://github.com/login/oauth/access_token", {
    method: "POST",
    headers: { accept: "application/json", "content-type": "application/json" },
    body: JSON.stringify({
      client_id: env.GITHUB_CLIENT_ID,
      client_secret: env.GITHUB_CLIENT_SECRET,
      code,
      redirect_uri: `${url.origin}/auth/github/callback`,
    }),
  });
  const tok = (await tokenRes.json().catch(() => ({}))) as { access_token?: string };
  if (!tok.access_token) return fail("GitHub didn't accept the sign-in. Please try again.");

  const gh = (path: string) =>
    fetch(`https://api.github.com${path}`, {
      headers: { authorization: `Bearer ${tok.access_token}`, accept: "application/vnd.github+json", "user-agent": "recreate-site" },
    });
  const meRes = await gh("/user");
  if (!meRes.ok) return fail("Couldn't read your GitHub profile. Please try again.");
  const me = (await meRes.json()) as { id: number; login: string; name: string | null; avatar_url: string | null; email: string | null };
  let email = me.email;
  if (!email) {
    const list = (await (await gh("/user/emails")).json().catch(() => [])) as { email: string; primary: boolean; verified: boolean }[];
    email = Array.isArray(list) ? (list.find((e) => e.primary && e.verified)?.email ?? null) : null;
  }
  const userId = await upsertUser(env, { ...me, email });
  return signedIn(env, userId, safeNext(next ?? null), req);
}

// Local development only: signs in as a made-up GitHub user.
async function devLogin(req: Request, env: Env, url: URL): Promise<Response> {
  if (env.DEV_LOGIN !== "1") throw new HttpError(404, "Not found.");
  const login = (url.searchParams.get("login") ?? "dev").replace(/[^A-Za-z0-9-]/g, "").slice(0, 39) || "dev";
  // Negative ids can't collide with real GitHub accounts.
  let h = 0;
  for (const c of login) h = (h * 31 + c.charCodeAt(0)) | 0;
  const userId = await upsertUser(env, { id: -Math.abs(h) - 1, login, name: login, avatar_url: null, email: null });
  return signedIn(env, userId, safeNext(url.searchParams.get("next")), req);
}

async function logout(req: Request, env: Env): Promise<Response> {
  requireSameOrigin(req);
  const token = cookies(req)[COOKIE];
  if (token) await env.DB.prepare("DELETE FROM sessions WHERE token_hash = ?").bind(await sha256(token)).run();
  return json({ ok: true }, 200, { "set-cookie": cookie(COOKIE, "", 0) });
}

// ---------- terminal sign-in (device flow) ----------

async function deviceStart(req: Request, env: Env, url: URL): Promise<Response> {
  const body = await readJSON<{ device_name?: string }>(req).catch(() => ({}) as { device_name?: string });
  const device = String(body.device_name ?? "").replace(/[^\p{L}\p{N} ._'()-]/gu, "").slice(0, 60) || "Terminal";
  const deviceCode = randomToken();
  await env.DB.prepare("DELETE FROM device_codes WHERE expires_at < ?").bind(now()).run();
  for (let i = 0; ; i++) {
    const code = userCode();
    try {
      await env.DB.prepare("INSERT INTO device_codes (device_hash, user_code, device_name, expires_at) VALUES (?, ?, ?, ?)")
        .bind(await sha256(deviceCode), code, device, now() + DEVICE_TTL)
        .run();
      return json({
        device_code: deviceCode,
        user_code: code,
        verification_uri: `${url.origin}/activate`,
        verification_uri_complete: `${url.origin}/activate?code=${code}`,
        interval: POLL_INTERVAL,
        expires_in: DEVICE_TTL,
      });
    } catch (err) {
      if (i >= 3) throw err;
    }
  }
}

function normalizeCode(c: unknown): string {
  const s = String(c ?? "").toUpperCase().replace(/[^A-Z0-9]/g, "");
  return s.length === 8 ? `${s.slice(0, 4)}-${s.slice(4)}` : "";
}

async function findCode(env: Env, userCode: string) {
  return env.DB.prepare("SELECT device_hash, device_name, user_id, denied, expires_at FROM device_codes WHERE user_code = ? AND expires_at > ?")
    .bind(userCode, now())
    .first<{ device_hash: string; device_name: string; user_id: number | null; denied: number; expires_at: number }>();
}

async function deviceInfo(req: Request, env: Env, url: URL): Promise<Response> {
  await requireAuth(req, env, ["web"]);
  const row = await findCode(env, normalizeCode(url.searchParams.get("code")));
  if (!row) throw new HttpError(404, "That code has expired or doesn't exist. Run `recreate login` again.");
  const status = row.denied ? "denied" : row.user_id ? "approved" : "pending";
  return json({ device_name: row.device_name, status, expires_at: row.expires_at });
}

async function deviceApprove(req: Request, env: Env): Promise<Response> {
  const { user } = await requireAuth(req, env, ["web"]);
  const body = await readJSON<{ code?: string; approve?: boolean }>(req);
  const row = await findCode(env, normalizeCode(body.code));
  if (!row) throw new HttpError(404, "That code has expired or doesn't exist. Run `recreate login` again.");
  if (row.user_id || row.denied) throw new HttpError(409, "That code has already been used.");
  if (body.approve === false) {
    await env.DB.prepare("UPDATE device_codes SET denied = 1 WHERE device_hash = ?").bind(row.device_hash).run();
    return json({ status: "denied" });
  }
  await env.DB.prepare("UPDATE device_codes SET user_id = ? WHERE device_hash = ? AND user_id IS NULL").bind(user.id, row.device_hash).run();
  return json({ status: "approved" });
}

async function deviceToken(req: Request, env: Env): Promise<Response> {
  const body = await readJSON<{ device_code?: string }>(req);
  const hash = await sha256(String(body.device_code ?? ""));
  const row = await env.DB.prepare("SELECT user_id, device_name, denied, expires_at FROM device_codes WHERE device_hash = ?")
    .bind(hash)
    .first<{ user_id: number | null; device_name: string; denied: number; expires_at: number }>();
  if (!row || row.expires_at < now()) return json({ error: "expired_token" }, 400);
  if (row.denied) {
    await env.DB.prepare("DELETE FROM device_codes WHERE device_hash = ?").bind(hash).run();
    return json({ error: "access_denied" }, 400);
  }
  if (!row.user_id) return json({ error: "authorization_pending" }, 400);
  // One code gives one token: delete it first, and only the request that deleted it mints.
  const del = await env.DB.prepare("DELETE FROM device_codes WHERE device_hash = ?").bind(hash).run();
  if (!del.meta.changes) return json({ error: "expired_token" }, 400);
  const token = await createSession(env, row.user_id, "cli", row.device_name);
  const user = await env.DB.prepare("SELECT * FROM users WHERE id = ?").bind(row.user_id).first<User>();
  return json({ token, user: publicUser(user!) });
}

async function cliLogout(req: Request, env: Env): Promise<Response> {
  const auth = await authenticate(req, env, ["cli"]);
  if (auth) await env.DB.prepare("DELETE FROM sessions WHERE token_hash = ?").bind(auth.session.token_hash).run();
  return json({ ok: true });
}

// ---------- progress ----------

let manifestCache: { at: number; data: Manifest } | null = null;

// The stage list comes from the built site (src/pages/progress-manifest.json.ts),
// so it always matches the pages that are deployed.
async function manifest(env: Env, req: Request): Promise<Manifest> {
  if (manifestCache && Date.now() - manifestCache.at < 60_000) return manifestCache.data;
  const res = await env.ASSETS.fetch(new Request(new URL("/progress-manifest.json", req.url)));
  if (!res.ok) throw new Error(`progress-manifest.json: ${res.status}`);
  manifestCache = { at: Date.now(), data: (await res.json()) as Manifest };
  return manifestCache.data;
}

type RunBody = { project_id?: string; challenge?: string; language?: string; stage?: number; passed?: boolean; at?: number; cli_version?: string };

async function recordRun(req: Request, env: Env): Promise<Response> {
  const { user, session } = await requireAuth(req, env, ["cli"]);

  // A simple per-terminal limit, so a stuck loop can't flood the database.
  const t = now();
  if (t - session.window_start >= 60) {
    await env.DB.prepare("UPDATE sessions SET window_start = ?, window_count = 1 WHERE token_hash = ?").bind(t, session.token_hash).run();
  } else if (session.window_count >= RUNS_PER_MINUTE) {
    throw new HttpError(429, "Too many test runs in a minute. Progress will sync on a later run.");
  } else {
    await env.DB.prepare("UPDATE sessions SET window_count = window_count + 1 WHERE token_hash = ?").bind(session.token_hash).run();
  }

  const b = await readJSON<RunBody>(req);
  const projectId = String(b.project_id ?? "");
  if (!/^[0-9a-f-]{36}$/i.test(projectId)) throw new HttpError(400, "project_id must be a UUID.");
  const ch = (await manifest(env, req))[String(b.challenge)];
  if (!ch) throw new HttpError(400, `Unknown challenge ${JSON.stringify(b.challenge)}.`);
  const language = String(b.language ?? "").toLowerCase();
  if (!/^[a-z0-9+#.-]{1,20}$/.test(language)) throw new HttpError(400, "language is missing.");
  const total = ch.stages.length;
  const stage = Number(b.stage);
  if (!Number.isInteger(stage) || stage < 1 || stage > total) throw new HttpError(400, `stage must be 1 to ${total}.`);
  const passed = b.passed === true;
  // Runs queued while offline keep their own time, but never one in the future.
  const at = Number.isInteger(b.at) && b.at! > t - 30 * DAY && b.at! <= t ? b.at! : t;

  // The tester runs stages 1..stage, so a pass means all of them pass and a
  // failure still means 1..stage-1 passed before.
  const done = ch.stages.slice(0, passed ? stage : stage - 1);
  const current = passed ? Math.min(stage + 1, total) : stage;
  const finished = passed && stage === total ? at : null;

  const existing = await env.DB.prepare("SELECT challenge FROM attempts WHERE user_id = ? AND project_id = ?")
    .bind(user.id, projectId)
    .first<{ challenge: string }>();
  if (existing && existing.challenge !== b.challenge) throw new HttpError(409, "This project id already belongs to another challenge.");

  const stmts = [
    env.DB.prepare(
      `INSERT INTO attempts (user_id, project_id, challenge, language, current_stage, started_at, updated_at, finished_at)
       VALUES (?, ?, ?, ?, ?, ?, ?, ?)
       ON CONFLICT (user_id, project_id) DO UPDATE SET
         language = excluded.language,
         current_stage = MAX(attempts.current_stage, excluded.current_stage),
         updated_at = MAX(attempts.updated_at, excluded.updated_at),
         finished_at = COALESCE(attempts.finished_at, excluded.finished_at)`,
    ).bind(user.id, projectId, b.challenge, language, current, at, at, finished),
    ...done.map((s) =>
      env.DB.prepare("INSERT OR IGNORE INTO stage_completions (user_id, project_id, slug, completed_at) VALUES (?, ?, ?, ?)").bind(
        user.id,
        projectId,
        s.slug,
        at,
      ),
    ),
  ];
  await env.DB.batch(stmts);
  const count = await env.DB.prepare("SELECT COUNT(*) AS n FROM stage_completions WHERE user_id = ? AND project_id = ?")
    .bind(user.id, projectId)
    .first<{ n: number }>();
  return json({ ok: true, completed: count?.n ?? 0, total, current_stage: current });
}

async function progress(req: Request, env: Env, url: URL): Promise<Response> {
  const { user } = await requireAuth(req, env);
  const challenge = url.searchParams.get("challenge");
  const where = challenge ? "AND a.challenge = ?" : "";
  const binds: unknown[] = challenge ? [user.id, challenge] : [user.id];
  const [attempts, completions] = await env.DB.batch([
    env.DB.prepare(
      `SELECT project_id, challenge, language, current_stage, started_at, updated_at, finished_at
         FROM attempts a WHERE a.user_id = ? ${where} ORDER BY updated_at DESC`,
    ).bind(...binds),
    env.DB.prepare(
      `SELECT c.project_id, c.slug, c.completed_at FROM stage_completions c
         JOIN attempts a ON a.user_id = c.user_id AND a.project_id = c.project_id
        WHERE c.user_id = ? ${where}`,
    ).bind(...binds),
  ]);
  const byProject = new Map<string, { slug: string; at: number }[]>();
  for (const c of completions.results as { project_id: string; slug: string; completed_at: number }[]) {
    if (!byProject.has(c.project_id)) byProject.set(c.project_id, []);
    byProject.get(c.project_id)!.push({ slug: c.slug, at: c.completed_at });
  }
  return json({
    attempts: (attempts.results as Record<string, unknown>[]).map((a) => ({
      ...a,
      completed: (byProject.get(a.project_id as string) ?? []).sort((x, y) => x.at - y.at),
    })),
  });
}

// ---------- settings ----------

async function listSessions(req: Request, env: Env): Promise<Response> {
  const { user, session } = await requireAuth(req, env, ["web"]);
  const rows = await env.DB.prepare(
    "SELECT id, kind, device, created_at, last_used_at FROM sessions WHERE user_id = ? AND expires_at > ? ORDER BY last_used_at DESC",
  )
    .bind(user.id, now())
    .all();
  return json({ sessions: rows.results.map((r) => ({ ...r, current: r.id === session.id })) });
}

async function revokeSession(req: Request, env: Env, id: string): Promise<Response> {
  const { user } = await requireAuth(req, env, ["web"]);
  const res = await env.DB.prepare("DELETE FROM sessions WHERE id = ? AND user_id = ?").bind(decodeURIComponent(id), user.id).run();
  if (!res.meta.changes) throw new HttpError(404, "No such session.");
  return json({ ok: true });
}

async function deleteAccount(req: Request, env: Env): Promise<Response> {
  const { user } = await requireAuth(req, env, ["web"]);
  const body = await readJSON<{ confirm?: string }>(req);
  if (body.confirm !== user.login) throw new HttpError(400, "Type your GitHub username to confirm.");
  await env.DB.batch([
    env.DB.prepare("DELETE FROM stage_completions WHERE user_id = ?").bind(user.id),
    env.DB.prepare("DELETE FROM attempts WHERE user_id = ?").bind(user.id),
    env.DB.prepare("DELETE FROM sessions WHERE user_id = ?").bind(user.id),
    env.DB.prepare("DELETE FROM device_codes WHERE user_id = ?").bind(user.id),
    env.DB.prepare("DELETE FROM users WHERE id = ?").bind(user.id),
  ]);
  return json({ ok: true }, 200, { "set-cookie": cookie(COOKIE, "", 0) });
}
