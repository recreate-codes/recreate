// Checks what the file browser gets to show for each kind of file.
//   npm run test:scripts
import assert from "node:assert/strict";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { stageCode } from "./stage-code.mjs";

const highlighter = { codeToTokens: (code) => ({ tokens: code.split("\n").map((content) => [{ content, color: "#fff" }]) }) };

test("only files that differ are changed", (t) => {
  const root = mkdtempSync(join(tmpdir(), "stage-code-"));
  t.after(() => rmSync(root, { recursive: true }));
  const save = (stage, files) => {
    mkdirSync(join(root, stage));
    for (const [name, text] of Object.entries(files)) writeFileSync(join(root, stage, name), text);
    return join(root, stage);
  };
  const before = save("001", { "same.rs": "one\ntwo\n", "changed.rs": "one\ntwo\n", "gone.rs": "one\n" });
  const after = save("002", { "same.rs": "one\ntwo\n", "changed.rs": "one\nthree\n", "new.rs": "one\n" });
  const stages = [{ slug: "first", number: 1, dir: before }, { slug: "second", number: 2, dir: after }];
  const [code] = stageCode([{ language: "rust", start: before, stages }], "second", highlighter);

  assert.equal(code.base, 1);
  assert.deepEqual(
    code.files.map((f) => [f.path, f.status, f.diff]),
    [
      ["app/changed.rs", "modified", " -+"],
      ["app/gone.rs", "deleted", undefined],
      ["app/new.rs", "added", undefined],
      ["app/same.rs", "same", undefined],
    ],
  );
});
