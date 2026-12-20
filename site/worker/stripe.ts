// A small Stripe client for Workers: form-encoded REST calls with fetch, and
// webhook signature checks with Web Crypto. No SDK, so nothing Node-only.

import { HttpError, hex, type Env } from "./http";

// Pinned so a Stripe account upgrade can't change the shapes we read.
export const STRIPE_VERSION = "2026-09-30.endive";

type Params = Record<string, unknown>;

// Stripe's form encoding: nested objects and arrays become a[b][0][c]=v.
export function formEncode(params: Params, prefix = "", out = new URLSearchParams()): URLSearchParams {
  for (const [k, v] of Object.entries(params)) {
    if (v === undefined || v === null) continue;
    const key = prefix ? `${prefix}[${k}]` : k;
    if (Array.isArray(v)) v.forEach((item, i) => (typeof item === "object" ? formEncode(item as Params, `${key}[${i}]`, out) : out.append(`${key}[${i}]`, String(item))));
    else if (typeof v === "object") formEncode(v as Params, key, out);
    else out.append(key, String(v));
  }
  return out;
}

export async function stripe<T = any>(env: Env, method: "GET" | "POST" | "DELETE", path: string, params?: Params, idempotencyKey?: string): Promise<T> {
  if (!env.STRIPE_SECRET_KEY) throw new HttpError(503, "Payments aren't set up yet (STRIPE_SECRET_KEY is missing).");
  const base = (env.STRIPE_API_BASE || "https://api.stripe.com").replace(/\/$/, "");
  let url = `${base}/v1${path}`;
  const headers: Record<string, string> = { authorization: `Bearer ${env.STRIPE_SECRET_KEY}`, "stripe-version": STRIPE_VERSION };
  let body: string | undefined;
  if (params && method === "GET") url += `?${formEncode(params)}`;
  else if (params) {
    body = formEncode(params).toString();
    headers["content-type"] = "application/x-www-form-urlencoded";
  }
  if (idempotencyKey) headers["idempotency-key"] = idempotencyKey;
  const res = await fetch(url, { method, headers, body });
  const data = (await res.json().catch(() => ({}))) as any;
  if (!res.ok) {
    console.error("stripe", method, path, res.status, data?.error?.message);
    throw new StripeError(res.status, data?.error?.code, data?.error?.message ?? `Stripe answered ${res.status}`);
  }
  return data as T;
}

export class StripeError extends Error {
  constructor(public status: number, public code: string | undefined, message: string) {
    super(message);
  }
}

const TOLERANCE = 300;

// Checks the Stripe-Signature header (t=<time>,v1=<hmac>[,v1=...]) against the
// raw body, and returns the parsed event. Throws 400 when it doesn't match.
export async function verifyWebhook(rawBody: string, header: string | null, secret: string, nowSec = Math.floor(Date.now() / 1000)): Promise<any> {
  if (!header) throw new HttpError(400, "Missing Stripe-Signature.");
  let t = 0;
  const sigs: string[] = [];
  for (const part of header.split(",")) {
    const [k, v] = part.split("=", 2);
    if (k === "t") t = Number(v);
    else if (k === "v1" && v) sigs.push(v);
  }
  if (!t || !sigs.length) throw new HttpError(400, "Malformed Stripe-Signature.");
  if (Math.abs(nowSec - t) > TOLERANCE) throw new HttpError(400, "Stripe-Signature is too old.");
  const key = await crypto.subtle.importKey("raw", new TextEncoder().encode(secret), { name: "HMAC", hash: "SHA-256" }, false, ["sign"]);
  const expected = hex(new Uint8Array(await crypto.subtle.sign("HMAC", key, new TextEncoder().encode(`${t}.${rawBody}`))));
  if (!sigs.some((s) => safeEqual(s, expected))) throw new HttpError(400, "Stripe-Signature doesn't match.");
  try {
    return JSON.parse(rawBody);
  } catch {
    throw new HttpError(400, "Webhook body isn't JSON.");
  }
}

function safeEqual(a: string, b: string): boolean {
  if (a.length !== b.length) return false;
  let d = 0;
  for (let i = 0; i < a.length; i++) d |= a.charCodeAt(i) ^ b.charCodeAt(i);
  return d === 0;
}
