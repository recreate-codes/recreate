// Renders Pro editorials to HTML and puts them in the recreate-pro R2 bucket,
// where only the Worker reads them. They never go into dist/ or this repo.
//
//   node scripts/upload-editorials.mjs <editorials dir> [--local | --remote] [--dry-run] [--persist-to <dir>]
//
// The directory holds <challenge>/<stage slug>.md (the private recreate-pro
// repo's editorials/ folder). Optional frontmatter:
//   ---
//   teaser: One line free users see above the Unlock button.
//   video: <Cloudflare Stream video id>
//   ---
import { execFileSync } from "node:child_process";
import { mkdtempSync, readdirSync, readFileSync, statSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { basename, join, resolve } from "node:path";
import { Marked } from "marked";
import { createHighlighter } from "shiki";
import { parse as parseYAML } from "yaml";

const args = process.argv.slice(2);
const persistAt = args.indexOf("--persist-to");
const persist = persistAt >= 0 ? ["--persist-to", args.splice(persistAt, 2)[1]] : [];
const dir = args.find((a) => !a.startsWith("--"));
const where = args.includes("--remote") ? "--remote" : "--local";
const dryRun = args.includes("--dry-run");
if (!dir) {
  console.error("usage: node scripts/upload-editorials.mjs <editorials dir> [--local | --remote] [--dry-run]");
  process.exit(2);
}
const BUCKET = process.env.PRO_BUCKET ?? "recreate-pro";
const challengesDir = resolve(import.meta.dirname, "../../challenges");

// Stage slugs per challenge, from the stage MDX frontmatter, to catch typos.
function stageSlugs(challenge) {
  const d = join(challengesDir, challenge, "stages");
  const slugs = new Set();
  for (const f of readdirSync(d)) {
    const m = readFileSync(join(d, f), "utf8").match(/^slug:\s*(\S+)/m);
    if (m) slugs.add(m[1]);
  }
  return slugs;
}

const langs = ["go", "python", "javascript", "typescript", "rust", "java", "c", "cpp", "zig", "sh", "bash", "text", "diff", "json", "toml"];
const highlighter = await createHighlighter({ themes: ["github-dark"], langs });
const marked = new Marked({
  renderer: {
    code({ text, lang }) {
      const l = langs.includes(lang) ? lang : "text";
      return highlighter.codeToHtml(text, { lang: l, theme: "github-dark" });
    },
  },
});

function splitFrontmatter(src) {
  const m = src.match(/^---\n([\s\S]*?)\n---\n?/);
  return m ? [parseYAML(m[1]) ?? {}, src.slice(m[0].length)] : [{}, src];
}

const tmp = mkdtempSync(join(tmpdir(), "editorials-"));
let count = 0;
const problems = [];
for (const challenge of readdirSync(dir)) {
  if (!statSync(join(dir, challenge)).isDirectory()) continue;
  let slugs;
  try {
    slugs = stageSlugs(challenge);
  } catch {
    problems.push(`${challenge}/: no such challenge in challenges/`);
    continue;
  }
  for (const file of readdirSync(join(dir, challenge)).filter((f) => f.endsWith(".md"))) {
    const slug = basename(file, ".md");
    if (!slugs.has(slug)) {
      problems.push(`${challenge}/${file}: no stage has slug ${slug}`);
      continue;
    }
    const [front, body] = splitFrontmatter(readFileSync(join(dir, challenge, file), "utf8"));
    const out = { html: await marked.parse(body) };
    if (front.teaser) out.teaser = String(front.teaser);
    if (front.video) out.video = String(front.video);
    const path = join(tmp, `${challenge}-${slug}.json`);
    writeFileSync(path, JSON.stringify(out));
    const key = `${BUCKET}/editorials/${challenge}/${slug}.json`;
    if (dryRun) console.log(`would put ${key}`);
    else execFileSync("npx", ["wrangler", "r2", "object", "put", key, "--file", path, "--content-type", "application/json", where, ...persist], { stdio: ["ignore", "ignore", "inherit"] });
    count++;
  }
}
if (problems.length) {
  console.error(problems.join("\n"));
  process.exit(1);
}
console.log(`${dryRun ? "Checked" : "Uploaded"} ${count} editorial${count === 1 ? "" : "s"} (${where.slice(2)}).`);
