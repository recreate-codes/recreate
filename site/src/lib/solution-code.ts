// The file browser in the Editorial tab: a tree of the solution's files on the
// left, and on the right the open file as a diff against the stage before, or
// whole. Read-only. The data comes from scripts/stage-code.mjs, whose lines are
// already highlighted, escaped HTML.
import { el } from "./account";

type File = { path: string; status: "added" | "modified" | "deleted" | "same"; old?: string[]; new?: string[]; diff?: string };
export type Code = { language: string; base: number | null; files: File[] };
type View = "unified" | "split" | "file";
type Row = { kind: " " | "+" | "-"; a?: number; b?: number; html: string };

const KEY = "recreate:code-view";
const VIEWS: [View, string][] = [["unified", "Unified"], ["split", "Split"], ["file", "Full file"]];
const BADGE = { added: "A", modified: "M", deleted: "D", same: "" };
const LABEL = { added: "New file", modified: "Changed", deleted: "Deleted", same: "Not changed in this stage" };
const CONTEXT = 3;

export function showCode(box: HTMLElement, code: Code[]) {
  let lang = code[0];
  let file: File;
  let view = "unified" as View;
  try {
    const saved = localStorage.getItem(KEY);
    if (VIEWS.some(([v]) => v === saved)) view = saved as View;
  } catch {}

  const about = el("p", { class: "muted" });
  const picker = el("select", { "aria-label": "Language" }, ...code.map((c, i) => el("option", { value: String(i), text: c.language })));
  picker.hidden = code.length < 2;
  const tree = el("nav", { class: "code-tree", "aria-label": "Files" });
  const name = el("span", { class: "code-path" });
  const views = el("div", { class: "code-views", role: "group", "aria-label": "View" });
  const body = el("div", { class: "code-body", tabindex: "0", role: "region", "aria-label": "Code" });
  const buttons = VIEWS.map(([v, text]) => {
    const b = el("button", { type: "button", text, "data-view": v });
    b.addEventListener("click", () => {
      view = v;
      try {
        localStorage.setItem(KEY, v);
      } catch {}
      drawFile();
    });
    return b;
  });
  views.append(...buttons);
  box.replaceChildren(
    el("div", { class: "code-title" }, el("h2", { text: "Solution code" }), picker),
    about,
    el("div", { class: "code-browser" }, tree, el("div", { class: "code-pane" }, el("div", { class: "code-bar" }, name, views), body)),
  );

  picker.addEventListener("change", () => openLanguage(code[Number(picker.value)]));

  function openLanguage(next: Code) {
    lang = next;
    const changed = lang.files.filter((f) => f.status !== "same");
    about.textContent = `${changed.length} of ${lang.files.length} files changed, compared with ${lang.base ? `the solution of stage ${lang.base}` : "the starter code"}.`;
    file = changed[0] ?? lang.files[0];
    drawTree();
    drawFile();
  }

  function drawTree() {
    type Folder = { folders: Map<string, Folder>; files: File[] };
    const empty = (): Folder => ({ folders: new Map(), files: [] });
    const root = empty();
    for (const f of lang.files) {
      let at = root;
      for (const part of f.path.split("/").slice(0, -1)) {
        if (!at.folders.has(part)) at.folders.set(part, empty());
        at = at.folders.get(part)!;
      }
      at.files.push(f);
    }
    const list = (d: Folder): HTMLElement =>
      el(
        "ul",
        {},
        ...[...d.folders].map(([folder, inside]) => el("li", {}, el("details", { open: "" }, el("summary", { text: folder }), list(inside)))),
        ...d.files.map((f) => {
          const b = el("button", { type: "button", class: `is-${f.status}`, "data-path": f.path, title: LABEL[f.status] }, el("span", { class: "code-name", text: f.path.split("/").at(-1)! }));
          if (f.status !== "same") b.append(el("span", { class: "code-badge", text: BADGE[f.status] }));
          b.addEventListener("click", () => {
            file = f;
            drawFile();
          });
          return el("li", {}, b);
        }),
      );
    tree.replaceChildren(list(root));
  }

  function drawFile() {
    for (const b of tree.querySelectorAll<HTMLElement>("[data-path]")) {
      if (b.dataset.path === file.path) b.setAttribute("aria-current", "true");
      else b.removeAttribute("aria-current");
    }
    // Only a changed file has two versions to compare.
    const narrow = matchMedia("(max-width: 720px)").matches;
    const shown = file.status !== "modified" ? "file" : view === "split" && narrow ? "unified" : view;
    views.hidden = file.status !== "modified";
    for (const b of buttons) b.setAttribute("aria-pressed", String(b.dataset.view === shown));

    const rows = toRows(file);
    const count = (kind: string) => rows.filter((r) => r.kind === kind).length;
    name.replaceChildren(el("code", { text: file.path }));
    if (file.status === "same") name.append(el("span", { class: "muted", text: LABEL.same }));
    else name.append(el("span", { class: "code-adds", text: `+${count("+")}` }), el("span", { class: "code-dels", text: `−${count("-")}` }));

    const table = el("table", { class: `code-table is-${shown}` });
    const tbody = el("tbody");
    // The first row can be a fold across all columns, so the widths are set here.
    if (shown === "split") table.append(el("colgroup", {}, ...["code-num", "", "code-num", ""].map((c) => el("col", { class: c }))));
    table.append(tbody);
    if (shown === "file") tbody.append(...(file.new ?? file.old ?? []).map((html, i) => el("tr", {}, num(i + 1), line(html))));
    else tbody.append(...folded(rows, shown === "split" ? splitRows : unifiedRows));
    body.replaceChildren(table);
    body.scrollTo(0, 0);
  }

  openLanguage(lang);
}

function toRows(f: File): Row[] {
  if (f.status !== "modified") {
    const kind = f.status === "added" ? "+" : f.status === "deleted" ? "-" : " ";
    return (f.new ?? f.old ?? []).map((html) => ({ kind, html }));
  }
  let a = 0;
  let b = 0;
  return [...f.diff!].map((c) => {
    if (c === "-") return { kind: "-", a: ++a, html: f.old![a - 1] };
    if (c === "+") return { kind: "+", b: ++b, html: f.new![b - 1] };
    return { kind: " ", a: ++a, b: ++b, html: f.new![b - 1] };
  });
}

// Long runs of unchanged lines are folded behind a button.
function folded(rows: Row[], draw: (rows: Row[]) => HTMLElement[]): HTMLElement[] {
  const out: HTMLElement[] = [];
  for (let i = 0; i < rows.length; ) {
    let end = i;
    const same = rows[i].kind === " ";
    while (end < rows.length && (rows[end].kind === " ") === same) end++;
    const run = rows.slice(i, end);
    const before = same && i > 0 ? CONTEXT : 0;
    const after = same && end < rows.length ? CONTEXT : 0;
    const hidden = run.slice(before, run.length - after);
    if (same && hidden.length > 3) {
      const show = el("button", { type: "button", text: `Show ${hidden.length} unchanged lines` });
      const fold = el("tr", { class: "code-fold" }, el("td", { colspan: "4" }, show));
      show.addEventListener("click", () => fold.replaceWith(...draw(hidden)));
      out.push(...draw(run.slice(0, before)), fold, ...draw(run.slice(run.length - after)));
    } else out.push(...draw(run));
    i = end;
  }
  return out;
}

const tint = (kind: string) => (kind === "+" ? "add" : kind === "-" ? "del" : "");
// Line numbers and signs are drawn with CSS, so copying code leaves them out.
const num = (n?: number, kind = " ") => el("td", { class: `code-num ${tint(kind)}`, "data-n": n ? String(n) : "" });
function line(html: string, kind = " ") {
  const td = el("td", { class: `code-line ${tint(kind)}` });
  td.innerHTML = html || "\n";
  return td;
}

const unifiedRows = (rows: Row[]) => rows.map((r) => el("tr", {}, num(r.a, r.kind), num(r.b, r.kind), line(r.html, r.kind)));

// Removed lines on the left, next to the added lines that replaced them.
function splitRows(rows: Row[]) {
  const out: HTMLElement[] = [];
  const blank = () => [el("td", { class: "code-num blank" }), el("td", { class: "code-line blank" })];
  for (let i = 0; i < rows.length; ) {
    if (rows[i].kind === " ") {
      const r = rows[i++];
      out.push(el("tr", {}, num(r.a), line(r.html), num(r.b), line(r.html)));
      continue;
    }
    const dels: Row[] = [];
    const adds: Row[] = [];
    for (; i < rows.length && rows[i].kind !== " "; i++) (rows[i].kind === "-" ? dels : adds).push(rows[i]);
    for (let n = 0; n < Math.max(dels.length, adds.length); n++) {
      const [d, a] = [dels[n], adds[n]];
      out.push(el("tr", {}, ...(d ? [num(d.a, "-"), line(d.html, "-")] : blank()), ...(a ? [num(a.b, "+"), line(a.html, "+")] : blank())));
    }
  }
  return out;
}
