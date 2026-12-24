// What Pro unlocks: stage editorials and videos, and `recreate submit`.
//
// None of this is in the static site. Editorials are JSON objects in the PRO
// R2 bucket, put there by scripts/upload-editorials.mjs from the private
// content repo, and are only ever sent to Pro users from here.

import { isPro } from "./billing";
import { HttpError, b64url, json, manifest, now, randomToken, readJSON, type Auth, type Env } from "./http";

// `code` is the file browser's data, made by scripts/stage-code.mjs and passed on as it is.
type Editorial = { teaser?: string; html: string; code?: unknown[]; video?: string };

// GET /api/pro/editorial?challenge=kv&stage=respond-to-ping
export async function editorial(req: Request, env: Env, url: URL, auth: Auth | null): Promise<Response> {
  const challenge = url.searchParams.get("challenge") ?? "";
  const slug = url.searchParams.get("stage") ?? "";
  const ch = (await manifest(env, req))[challenge];
  if (!ch || !ch.stages.some((s) => s.slug === slug)) throw new HttpError(404, "No such stage.");
  const obj = await env.PRO.get(`editorials/${challenge}/${slug}.json`);
  if (!obj) throw new HttpError(404, "There's no solution for this stage yet.");
  const ed = (await obj.json()) as Editorial;
  const preview = { teaser: ed.teaser ?? null, has_text: !!ed.html, has_code: !!ed.code?.length, has_video: !!ed.video, signed_in: !!auth };
  if (!auth) throw new HttpError(402, "Sign in and go Pro to read the solution.", preview);
  if (!(await isPro(env, auth.user))) throw new HttpError(402, "The solution is part of Pro.", preview);
  return json({ html: ed.html, code: ed.code ?? [], video: ed.video ? await streamEmbed(env, ed.video) : null }, 200, { "cache-control": "private, no-store" });
}

// ---------- Cloudflare Stream ----------

const VIDEO_TTL = 4 * 3600;
let signingKey: CryptoKey | null = null;

// A signed iframe URL for a video that requires signed URLs. The token is a
// JWT we sign ourselves with a Stream signing key, so no API call per view.
async function streamEmbed(env: Env, uid: string): Promise<{ iframe: string; expires_at: number } | null> {
  if (!env.STREAM_CUSTOMER_CODE || !env.STREAM_KEY_ID || !env.STREAM_SIGNING_JWK) {
    console.warn("video skipped: Stream signing isn't set up");
    return null;
  }
  signingKey ??= await crypto.subtle.importKey(
    "jwk",
    JSON.parse(atob(env.STREAM_SIGNING_JWK)),
    { name: "RSASSA-PKCS1-v1_5", hash: "SHA-256" },
    false,
    ["sign"],
  );
  const t = now();
  const enc = (o: unknown) => b64url(new TextEncoder().encode(JSON.stringify(o)));
  const head = `${enc({ alg: "RS256", kid: env.STREAM_KEY_ID })}.${enc({ sub: uid, kid: env.STREAM_KEY_ID, nbf: t - 60, exp: t + VIDEO_TTL })}`;
  const sig = new Uint8Array(await crypto.subtle.sign("RSASSA-PKCS1-v1_5", signingKey, new TextEncoder().encode(head)));
  const token = `${head}.${b64url(sig)}`;
  return { iframe: `https://customer-${env.STREAM_CUSTOMER_CODE}.cloudflarestream.com/${token}/iframe`, expires_at: t + VIDEO_TTL };
}

// ---------- submissions ----------

const MAX_BYTES = 2 * 1024 * 1024;
const MAX_FILES = 500;
const PER_HOUR = 20;

type SubmitBody = { project_id?: string; commit?: string; dirty?: boolean; files?: { path?: unknown; content?: unknown }[] };

// POST /api/submissions from `recreate submit`. The stage recorded is the
// highest one this project has passed, from the progress the CLI synced.
export async function submit(req: Request, env: Env, { user }: Auth): Promise<Response> {
  const origin = new URL(req.url).origin;
  if (!(await isPro(env, user))) throw new HttpError(402, "Submitting your code is part of Pro.", { upgrade_url: `${origin}/#pricing` });
  if (Number(req.headers.get("content-length") ?? 0) > MAX_BYTES * 1.5) throw new HttpError(413, "That's too big to submit: the limit is 2 MB of code.");

  const recent = await env.DB.prepare("SELECT COUNT(*) AS n FROM submissions WHERE user_id = ? AND created_at > ?").bind(user.id, now() - 3600).first<{ n: number }>();
  if ((recent?.n ?? 0) >= PER_HOUR) throw new HttpError(429, `That's ${PER_HOUR} submissions in an hour. Try again later.`);

  const b = await readJSON<SubmitBody>(req);
  const projectId = String(b.project_id ?? "");
  const attempt = await env.DB.prepare("SELECT challenge, language FROM attempts WHERE user_id = ? AND project_id = ?")
    .bind(user.id, projectId)
    .first<{ challenge: string; language: string }>();
  if (!attempt) throw new HttpError(409, "This project hasn't synced to your account yet. Run `recreate test` first.");
  const ch = (await manifest(env, req))[attempt.challenge];
  const done = await env.DB.prepare("SELECT slug FROM stage_completions WHERE user_id = ? AND project_id = ?").bind(user.id, projectId).all<{ slug: string }>();
  const doneSet = new Set(done.results.map((r) => r.slug));
  const passed = ch?.stages.filter((s) => doneSet.has(s.slug)).sort((x, y) => y.order - x.order)[0];
  if (!passed) throw new HttpError(409, "Pass a stage with `recreate test` first, then submit it.");

  if (!Array.isArray(b.files) || b.files.length === 0) throw new HttpError(400, "No files to submit.");
  if (b.files.length > MAX_FILES) throw new HttpError(413, `That's more than ${MAX_FILES} files.`);
  let bytes = 0;
  const files: { path: string; content: string }[] = [];
  for (const f of b.files) {
    const path = String(f.path ?? "");
    if (!path || path.length > 300 || path.startsWith("/") || path.split("/").some((p) => p === ".." || p === "") || typeof f.content !== "string") {
      throw new HttpError(400, `Bad file entry ${JSON.stringify(path)}.`);
    }
    bytes += new TextEncoder().encode(f.content).length;
    files.push({ path, content: f.content });
  }
  if (bytes > MAX_BYTES) throw new HttpError(413, "That's too big to submit: the limit is 2 MB of code.");

  const id = randomToken(12);
  const key = `submissions/${user.id}/${id}.json`;
  const commit = /^[0-9a-f]{7,64}$/.test(String(b.commit ?? "")) ? String(b.commit) : null;
  await env.PRO.put(key, JSON.stringify({ files }), { httpMetadata: { contentType: "application/json" } });
  await env.DB.prepare(
    `INSERT INTO submissions (id, user_id, project_id, challenge, language, stage, stage_slug, commit_sha, dirty, r2_key, bytes, files, created_at)
     VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
  )
    .bind(id, user.id, projectId, attempt.challenge, attempt.language, passed.order, passed.slug, commit, b.dirty ? 1 : 0, key, bytes, files.length, now())
    .run();
  return json({ id, stage: passed.order, stage_slug: passed.slug, stage_title: passed.title, files: files.length, bytes, url: `${origin}/submission?id=${id}` });
}

const COLUMNS = "id, project_id, challenge, language, stage, stage_slug, commit_sha, dirty, bytes, files, created_at";

// Your own submissions stay readable after Pro ends; only new ones need Pro.
export async function listSubmissions(env: Env, url: URL, { user }: Auth): Promise<Response> {
  const challenge = url.searchParams.get("challenge");
  const rows = await env.DB.prepare(
    `SELECT ${COLUMNS} FROM submissions WHERE user_id = ? ${challenge ? "AND challenge = ?" : ""} ORDER BY created_at DESC LIMIT 100`,
  )
    .bind(...(challenge ? [user.id, challenge] : [user.id]))
    .all();
  return json({ submissions: rows.results });
}

export async function readSubmission(env: Env, id: string, { user }: Auth): Promise<Response> {
  const row = await env.DB.prepare(`SELECT ${COLUMNS}, r2_key FROM submissions WHERE id = ? AND user_id = ?`)
    .bind(decodeURIComponent(id), user.id)
    .first<Record<string, unknown> & { r2_key: string }>();
  if (!row) throw new HttpError(404, "No such submission.");
  const obj = await env.PRO.get(row.r2_key);
  const { r2_key: _, ...meta } = row;
  return json({ ...meta, files: obj ? ((await obj.json()) as { files: unknown[] }).files : [] });
}

export async function removeSubmissionFiles(env: Env, userId: number) {
  let cursor: string | undefined;
  do {
    const list = await env.PRO.list({ prefix: `submissions/${userId}/`, cursor });
    if (list.objects.length) await env.PRO.delete(list.objects.map((o) => o.key));
    cursor = list.truncated ? list.cursor : undefined;
  } while (cursor);
}
