// Browser-side access to the account API. Pages are static, so everything
// personal is fetched after load. With no Worker (plain `astro dev`) the calls
// fail and pages behave as signed out.

export type User = {
  login: string;
  name: string | null;
  avatar_url: string | null;
  plan: "free" | "pro";
  // How they got Pro: monthly, yearly, lifetime or grant (given by hand).
  plan_source: string | null;
  renews_at: number | null;
  // Set when Pro is ending (cancelled, or a time-limited grant).
  pro_until: number | null;
  // A renewal failed and Stripe is retrying.
  payment_failed: boolean;
  created_at: number;
};
export type Attempt = {
  project_id: string;
  challenge: string;
  language: string;
  current_stage: number;
  started_at: number;
  updated_at: number;
  finished_at: number | null;
  completed: { slug: string; at: number }[];
};

let mePromise: Promise<User | null> | undefined;

export function me(): Promise<User | null> {
  mePromise ??= fetch("/api/me", { credentials: "same-origin" })
    .then((r) => (r.ok ? r.json() : { user: null }))
    .then((b) => b.user ?? null)
    .catch(() => null);
  return mePromise;
}

export async function progress(challenge?: string): Promise<Attempt[] | null> {
  if (!(await me())) return null;
  try {
    const r = await fetch(`/api/progress${challenge ? `?challenge=${encodeURIComponent(challenge)}` : ""}`);
    return r.ok ? (await r.json()).attempts : null;
  } catch {
    return null;
  }
}

export async function api(method: string, path: string, body?: unknown): Promise<any> {
  const r = await fetch(path, {
    method,
    headers: body ? { "content-type": "application/json" } : {},
    body: body ? JSON.stringify(body) : undefined,
  });
  const data = await r.json().catch(() => ({}));
  if (!r.ok) throw new Error(data.error ?? `Request failed (${r.status})`);
  return data;
}

export function signInURL(next = location.pathname + location.search): string {
  return `/signin?next=${encodeURIComponent(next)}`;
}

// The attempt to show for a challenge: the one picked earlier in this browser,
// or the most recently active one.
export function pickAttempt(attempts: Attempt[], challenge: string): Attempt | undefined {
  const mine = attempts.filter((a) => a.challenge === challenge);
  let chosen: string | null = null;
  try {
    chosen = localStorage.getItem(`recreate:${challenge}:attempt`);
  } catch {}
  return mine.find((a) => a.project_id === chosen) ?? mine[0];
}

export function rememberAttempt(challenge: string, projectId: string) {
  try {
    localStorage.setItem(`recreate:${challenge}:attempt`, projectId);
  } catch {}
}

export const day = (t: number) => new Date(t * 1000).toLocaleDateString(undefined, { day: "numeric", month: "short", year: "numeric" });

// Opens Stripe's Billing Portal (card, invoices, cancel, Monthly and Yearly).
export async function openBillingPortal() {
  const { url } = await api("POST", "/api/billing/portal");
  location.href = url;
}

export const cap = (s: string) => (s ? s[0].toUpperCase() + s.slice(1) : s);

export function el<K extends keyof HTMLElementTagNameMap>(tag: K, props: Record<string, string> = {}, ...kids: (Node | string)[]) {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(props)) {
    if (k === "class") e.className = v;
    else if (k === "text") e.textContent = v;
    else e.setAttribute(k, v);
  }
  e.append(...kids);
  return e;
}

// Fills an avatar circle with the GitHub picture. If the picture fails to load
// (GitHub's image server sometimes refuses the first request right after
// sign-in), it retries once, then shows the first letter of the login instead
// of a broken image.
export function fillAvatar(box: HTMLElement, user: User, size = 64) {
  const letter = () => box.replaceChildren(user.login[0].toUpperCase());
  if (!user.avatar_url) return letter();
  const base = `${user.avatar_url}${user.avatar_url.includes("?") ? "&" : "?"}s=${size}`;
  const img = document.createElement("img");
  img.alt = "";
  img.referrerPolicy = "no-referrer";
  img.decoding = "async";
  let retried = false;
  img.addEventListener("error", () => {
    if (retried) return letter();
    retried = true;
    setTimeout(() => (img.src = `${base}&r=${Date.now()}`), 800);
  });
  img.src = base;
  box.replaceChildren(img);
}
