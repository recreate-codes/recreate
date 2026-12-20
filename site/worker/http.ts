// Types and small helpers shared by the Worker's modules.

export interface Env {
  DB: D1Database;
  ASSETS: Fetcher;
  // Editorials (editorials/<challenge>/<slug>.json) and submissions (submissions/...).
  PRO: R2Bucket;
  GITHUB_CLIENT_ID: string;
  GITHUB_CLIENT_SECRET?: string;
  // "1" turns on /auth/dev?login=name[&plan=pro], which signs in without GitHub.
  // Local only: set it in .dev.vars, never in production.
  DEV_LOGIN?: string;

  // Stripe. The secret key and webhook secret are Cloudflare secrets.
  STRIPE_SECRET_KEY?: string;
  STRIPE_WEBHOOK_SECRET?: string;
  STRIPE_PRICE_MONTHLY?: string;
  STRIPE_PRICE_YEARLY?: string;
  STRIPE_PRICE_LIFETIME?: string;
  // "1" turns on Stripe Tax in Checkout.
  STRIPE_AUTOMATIC_TAX?: string;
  // Tests only: a fake Stripe server instead of https://api.stripe.com.
  STRIPE_API_BASE?: string;

  // Cloudflare Stream: the customer code from the Stream dashboard
  // (customer-<code>.cloudflarestream.com), and a signing key (a secret)
  // made with the Stream keys API: its id and its base64 JWK.
  STREAM_CUSTOMER_CODE?: string;
  STREAM_KEY_ID?: string;
  STREAM_SIGNING_JWK?: string;
}

export type User = {
  id: number;
  github_id: number;
  login: string;
  name: string | null;
  avatar_url: string | null;
  email: string | null;
  plan: string;
  stripe_customer_id: string | null;
  created_at: number;
};
export type Session = { token_hash: string; id: string; user_id: number; kind: "web" | "cli"; window_start: number; window_count: number };
export type Auth = { user: User; session: Session };
export type Manifest = Record<string, { title: string; stages: { slug: string; title: string; order: number }[] }>;

export const DAY = 86400;
export const now = () => Math.floor(Date.now() / 1000);

export class HttpError extends Error {
  constructor(public status: number, message: string, public extra: Record<string, unknown> = {}) {
    super(message);
  }
}

export function json(body: unknown, status = 200, headers: HeadersInit = {}): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "content-type": "application/json; charset=utf-8", "cache-control": "no-store", ...headers },
  });
}

export function redirect(to: string, headers: Record<string, string | string[]> = {}): Response {
  const h = new Headers({ location: to, "cache-control": "no-store" });
  for (const [k, v] of Object.entries(headers)) for (const one of [v].flat()) h.append(k, one);
  return new Response(null, { status: 302, headers: h });
}

export function randomToken(bytes = 32): string {
  const b = crypto.getRandomValues(new Uint8Array(bytes));
  return b64url(b);
}

export function b64url(b: Uint8Array): string {
  let s = "";
  for (const x of b) s += String.fromCharCode(x);
  return btoa(s).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
}

export async function sha256(s: string): Promise<string> {
  const d = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(s));
  return hex(new Uint8Array(d));
}

export const hex = (b: Uint8Array) => [...b].map((x) => x.toString(16).padStart(2, "0")).join("");

// Cookie-authenticated writes must come from our own pages.
export function requireSameOrigin(req: Request) {
  const origin = req.headers.get("origin");
  const site = req.headers.get("sec-fetch-site");
  if (origin ? origin !== new URL(req.url).origin : site !== null && site !== "same-origin") {
    throw new HttpError(403, "Cross-site request refused.");
  }
}

export async function readJSON<T>(req: Request): Promise<T> {
  try {
    return (await req.json()) as T;
  } catch {
    throw new HttpError(400, "Send a JSON body.");
  }
}

let manifestCache: { at: number; data: Manifest } | null = null;

// The stage list comes from the built site (src/pages/progress-manifest.json.ts),
// so it always matches the pages that are deployed.
export async function manifest(env: Env, req: Request): Promise<Manifest> {
  if (manifestCache && Date.now() - manifestCache.at < 60_000) return manifestCache.data;
  const res = await env.ASSETS.fetch(new Request(new URL("/progress-manifest.json", req.url)));
  if (!res.ok) throw new Error(`progress-manifest.json: ${res.status}`);
  manifestCache = { at: Date.now(), data: (await res.json()) as Manifest };
  return manifestCache.data;
}
