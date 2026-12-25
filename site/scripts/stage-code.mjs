// The code part of a Pro solution: every file after a stage, and what the stage
// changed. It comes from the reference solutions in the private recreate-pro
// repo, one folder per stage, named like the stage's page:
//
//   solutions/<challenge>/<language>/001-open-a-window/
//
// The folders can also be inside stages/, with the newest stage's code in app/.
// A stage without a folder shows no code. The browser draws the result: see
// src/lib/solution-code.ts.
import { execFileSync } from "node:child_process";
import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { basename, extname, join, resolve } from "node:path";

const names = { go: "Go", node: "Node", python: "Python", rust: "Rust" };
const langs = { ".go": "go", ".js": "javascript", ".mjs": "javascript", ".ts": "typescript", ".py": "python", ".rs": "rust", ".toml": "toml", ".json": "json", ".sh": "sh" };
const escape = (s) => s.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;");

const dirs = (d) => (existsSync(d) ? readdirSync(d).filter((f) => statSync(join(d, f)).isDirectory()).sort() : []);
const files = (d) => (existsSync(d) ? readdirSync(d, { recursive: true }).filter((f) => statSync(join(d, f)).isFile()).sort() : []);

// Each language's code per stage, oldest first. `pages` are the challenge's
// stage pages in order, as { file, slug }.
export function readSnapshots(solutions, templates, pages, problems) {
  return dirs(solutions)
    .map((language) => {
      const root = join(solutions, language);
      const nested = existsSync(join(root, "stages"));
      const at = nested ? join(root, "stages") : root;
      const found = dirs(at).filter((name) => nested || /^\d+-/.test(name));
      for (const name of found) {
        if (!pages.some((p) => p.file === name)) problems.push(`${join(at, name)}: no stage page is called ${name}.mdx`);
      }
      const stages = pages.flatMap((p, i) => (found.includes(p.file) ? [{ slug: p.slug, number: i + 1, dir: join(at, p.file) }] : []));
      const next = pages.findLastIndex((p) => found.includes(p.file)) + 1;
      if (stages.length && pages[next] && existsSync(join(root, "app"))) stages.push({ slug: pages[next].slug, number: next + 1, dir: join(root, "app") });
      return { language, start: join(templates, language, "app"), stages };
    })
    .filter((s) => s.stages.length);
}

// One entry per language that has code for this stage. `base` is the number of
// the stage it's compared with, or null for the starter code.
export function stageCode(snapshots, slug, highlighter) {
  return snapshots.flatMap(({ language, start, stages }) => {
    const i = stages.findIndex((stage) => stage.slug === slug);
    if (i < 0) return [];
    const from = i > 0 ? stages[i - 1].dir : start;
    const to = stages[i].dir;
    const all = [...new Set([...files(from), ...files(to)])].sort();
    return [{ language: names[language] ?? language, base: i > 0 ? stages[i - 1].number : null, files: all.map((f) => fileChange(from, to, f, highlighter)) }];
  });
}

// `diff` has one character per row: " " for a line in both versions, "-" for one
// only in `old`, "+" for one only in `new`. Lines are highlighted HTML.
function fileChange(from, to, file, highlighter) {
  const [a, b] = [join(from, file), join(to, file)].map((f) => (existsSync(f) ? resolve(f) : null));
  const out = { path: join("app", file), status: !a ? "added" : !b ? "deleted" : "same" };
  const diff = a && b ? diffRows(a, b) : "";
  if (diff) Object.assign(out, { status: "modified", diff });
  if (a && out.status !== "same") out.old = lines(a, highlighter);
  if (b) out.new = lines(b, highlighter);
  return out;
}

function diffRows(a, b) {
  let patch = "";
  try {
    execFileSync("git", ["diff", "--no-index", "--no-color", "--no-ext-diff", "--unified=1000000", a, b], { encoding: "utf8", stdio: "pipe", maxBuffer: 1 << 26 });
  } catch (e) {
    if (e.status !== 1) throw e; // 1 means that they differ
    patch = e.stdout;
  }
  const rows = patch.trimEnd().split("\n");
  const start = rows.findIndex((l) => l.startsWith("@@"));
  if (start < 0) return ""; // the same text
  return rows
    .slice(start + 1)
    .map((l) => l[0] ?? " ")
    .filter((c) => c !== "\\")
    .join("");
}

function lines(file, highlighter) {
  const code = readFileSync(file, "utf8").replace(/\n$/, "");
  if (!code) return [];
  const { tokens } = highlighter.codeToTokens(code, { lang: langs[extname(file)] ?? "text", theme: "github-dark" });
  return tokens.map((line) => line.map((t) => (t.content.trim() ? `<span style="color:${t.color}">${escape(t.content)}</span>` : t.content)).join(""));
}

export const stagePages = (dir) =>
  readdirSync(dir)
    .sort()
    .map((f) => ({ file: basename(f, ".mdx"), slug: readFileSync(join(dir, f), "utf8").match(/^slug:\s*(\S+)/m)?.[1] }))
    .filter((p) => p.slug);
