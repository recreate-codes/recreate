// Runs the API checks against a throwaway local Worker with a fake Stripe:
// its own database and R2 under .wrangler/test-state, a test signing key for
// videos, and one fixture editorial with a fixture solution.
//   npm run test:local
import { spawn, execFileSync } from "node:child_process";
import { mkdirSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";

const site = join(import.meta.dirname, "..");
const state = join(site, ".wrangler/test-state");
const port = Number(process.env.PORT ?? 8788);
const run = (cmd, args) => execFileSync(cmd, args, { cwd: site, stdio: "inherit" });

rmSync(state, { recursive: true, force: true });
mkdirSync(state, { recursive: true });

const { publicKey, privateKey } = await crypto.subtle.generateKey(
  { name: "RSASSA-PKCS1-v1_5", modulusLength: 2048, publicExponent: new Uint8Array([1, 0, 1]), hash: "SHA-256" },
  true,
  ["sign", "verify"],
);
const priv = await crypto.subtle.exportKey("jwk", privateKey);
const pub = await crypto.subtle.exportKey("jwk", publicKey);
const vars = {
  DEV_LOGIN: "1",
  STRIPE_SECRET_KEY: "sk_test_fake",
  STRIPE_WEBHOOK_SECRET: "whsec_test",
  STRIPE_API_BASE: "http://127.0.0.1:12111",
  STRIPE_PRICE_MONTHLY: "price_monthly",
  STRIPE_PRICE_YEARLY: "price_yearly",
  STRIPE_PRICE_LIFETIME: "price_lifetime",
  STREAM_CUSTOMER_CODE: "testcode",
  STREAM_KEY_ID: "testkid",
  STREAM_SIGNING_JWK: Buffer.from(JSON.stringify(priv)).toString("base64"),
};
const envFile = join(state, "test.vars");
writeFileSync(envFile, Object.entries(vars).map(([k, v]) => `${k}=${v}`).join("\n") + "\n");

if (!process.env.SKIP_BUILD) run("npm", ["run", "build", "--silent"]);
run("npx", ["wrangler", "d1", "migrations", "apply", "recreate", "--local", "--persist-to", state]);
run("node", ["scripts/upload-editorials.mjs", "scripts/fixtures/editorials", "--local", "--persist-to", state]);

const dev = spawn("npx", ["wrangler", "dev", "--local", "--port", String(port), "--persist-to", state, "--env-file", envFile], {
  cwd: site,
  stdio: ["ignore", "pipe", "pipe"],
  env: { ...process.env, NO_PROXY: "127.0.0.1,localhost", no_proxy: "127.0.0.1,localhost" },
  detached: true,
});
let log = "";
dev.stdout.on("data", (d) => (log += d));
dev.stderr.on("data", (d) => (log += d));
const stop = () => {
  try {
    process.kill(-dev.pid);
  } catch {}
};

const base = `http://127.0.0.1:${port}`;
let up = false;
for (let i = 0; i < 60 && !up; i++) {
  await new Promise((r) => setTimeout(r, 1000));
  up = await fetch(`${base}/api/me`).then((r) => r.ok, () => false);
}
if (!up) {
  console.error(log);
  stop();
  process.exit(1);
}
const test = spawn("node", ["scripts/api-test.mjs"], {
  cwd: site,
  stdio: "inherit",
  env: { ...process.env, BASE: base, STRIPE_TEST: "1", STRIPE_WEBHOOK_SECRET: vars.STRIPE_WEBHOOK_SECRET, TEST_STREAM_PUBLIC_JWK: JSON.stringify(pub) },
});
const code = await new Promise((r) => test.on("exit", r));
if (code !== 0 && process.env.SHOW_LOG) console.error(log);
stop();
process.exit(code ?? 1);
