// Checks what the site shows when a challenge has lost stages.
//   npm run test:scripts
import assert from "node:assert/strict";
import { test } from "node:test";
import { withStages } from "../worker/progress.ts";

const stages = [{ slug: "one" }, { slug: "two" }];
const attempt = { project_id: "p", challenge: "c", current_stage: 2, updated_at: 50, finished_at: null };
const completed = [{ slug: "one", at: 10 }, { slug: "two", at: 20 }, { slug: "gone", at: 30 }];

test("a learner in the middle stays there", () => {
  const a = withStages(attempt, completed.slice(0, 1), stages);
  assert.deepEqual(a, { ...attempt, completed: completed.slice(0, 1) });
});

test("a learner past the last stage has finished", () => {
  const a = withStages({ ...attempt, current_stage: 4 }, completed, stages);
  assert.equal(a.current_stage, 2);
  assert.equal(a.finished_at, 50);
  assert.deepEqual(a.completed.map((c) => c.slug), ["one", "two"]);
});

test("a finished learner keeps the date", () => {
  assert.equal(withStages({ ...attempt, current_stage: 3, finished_at: 40 }, completed, stages).finished_at, 40);
});
