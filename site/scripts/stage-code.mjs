// The code part of a Pro solution: what a stage changed, and all the code after
// it. It comes from the reference solutions in the private recreate-pro repo:
//
//   solutions/<challenge>/<language>/stages/<stage page's file name>/   the code after that stage
//   solutions/<challenge>/<language>/app/                               the code after the newest stage
//
// A solution without a stages/ folder shows no code.
import { execFileSync } from "node:child_process";
import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { basename, extname, join, resolve } from "node:path";

const names = { go: "Go", node: "Node", python: "Python", rust: "Rust" };
const langs = { ".go": "go", ".js": "javascript", ".mjs": "javascript", ".ts": "typescript", ".py": "python", ".rs": "rust", ".toml": "toml", ".json": "json" };
const escape = (s) => s.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;");

const dirs = (d) => (existsSync(d) ? readdirSync(d).filter((f) => statSync(join(d, f)).isDirectory()).sort() : []);
const files = (d) => (existsSync(d) ? readdirSync(d, { recursive: true }).filter((f) => statSync(join(d, f)).isFile()).sort() : []);

// Each language's code per stage, oldest first. `pages` are the challenge's
// stage pages in order, as { file, slug }.
export function readSnapshots(solutions, templates, pages, problems) {
  return dirs(solutions)
    .filter((language) => existsSync(join(solutions, language, "stages")))
    .map((language) => {
      const root = join(solutions, language);
      const found = dirs(join(root, "stages"));
      for (const name of found) {
        if (!pages.some((p) => p.file === name)) problems.push(`${join(root, "stages", name)}: no stage page is called ${name}.mdx`);
      }
      const stages = pages.filter((p) => found.includes(p.file)).map((p) => ({ slug: p.slug, dir: join(root, "stages", p.file) }));
      const newest = pages[pages.findLastIndex((p) => found.includes(p.file)) + 1];
      if (newest && existsSync(join(root, "app"))) stages.push({ slug: newest.slug, dir: join(root, "app") });
      return { language, start: join(templates, language, "app"), stages };
    });
}

export function stageCode(snapshots, slug, highlighter) {
  const withStage = snapshots.filter((s) => s.stages.some((stage) => stage.slug === slug));
  return withStage
    .map(({ language, start, stages }) => {
      const i = stages.findIndex((stage) => stage.slug === slug);
      const from = i > 0 ? stages[i - 1].dir : start;
      const to = stages[i].dir;
      const where = withStage.length > 1 ? ` in ${names[language] ?? language}` : "";
      const changes = [...new Set([...files(from), ...files(to)])].sort().map((f) => fileChange(from, to, f, highlighter));
      const all = files(to).map((f) => {
        const code = readFileSync(join(to, f), "utf8").trimEnd();
        return box(`<code>${escape(join("app", f))}</code>`, highlight(highlighter, code, f));
      });
      return [
        `<h2>What changed${where}</h2>`,
        `<p>Compared with ${i > 0 ? "the solution of the stage before" : "the starter code"}.</p>`,
        ...changes,
        `<h2>All the code after this stage${where}</h2>`,
        ...all,
      ].join("\n");
    })
    .join("\n");
}

const box = (summary, body, open = false) => `<details class="code-file"${open ? " open" : ""}><summary>${summary}</summary>${body}</details>`;

function highlight(highlighter, code, file, transformers = []) {
  return highlighter.codeToHtml(code, { lang: langs[extname(file)] ?? "text", theme: "github-dark", transformers });
}

// One changed file as a diff, or nothing if it is the same.
function fileChange(from, to, file, highlighter) {
  const [a, b] = [join(from, file), join(to, file)].map((f) => (existsSync(f) ? resolve(f) : "/dev/null"));
  let patch = "";
  try {
    execFileSync("git", ["diff", "--no-index", "--no-color", "--no-ext-diff", "--unified=3", a, b], { encoding: "utf8", stdio: "pipe" });
  } catch (e) {
    if (e.status !== 1) throw e; // 1 means that they differ
    patch = e.stdout;
  }
  if (!patch) return "";
  const count = { "+": 0, "-": 0 };
  const hunks = [];
  for (const line of patch.trimEnd().split("\n")) {
    if (line.startsWith("@@")) hunks.push([]);
    else if (hunks.length && line[0] !== "\\") {
      hunks.at(-1).push(line);
      if (line[0] in count) count[line[0]]++;
    }
  }
  const body = hunks.map((lines) => {
    const mark = {
      line(node, n) {
        const sign = lines[n - 1][0];
        if (sign === "+") this.addClassToHast(node, "add");
        if (sign === "-") this.addClassToHast(node, "del");
      },
      pre(node) {
        this.addClassToHast(node, "diff");
      },
    };
    return highlight(highlighter, lines.map((l) => l.slice(1)).join("\n"), file, [mark]);
  });
  const what = a === "/dev/null" ? " new" : b === "/dev/null" ? " deleted" : "";
  const summary = `<code>${escape(join("app", file))}</code>${what} <span class="added">+${count["+"]}</span> <span class="deleted">−${count["-"]}</span>`;
  return box(summary, body.join("\n"), true);
}

export const stagePages = (dir) =>
  readdirSync(dir)
    .sort()
    .map((f) => ({ file: basename(f, ".mdx"), slug: readFileSync(join(dir, f), "utf8").match(/^slug:\s*(\S+)/m)?.[1] }))
    .filter((p) => p.slug);
