import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";

const script = fileURLToPath(new URL("./pr-budget.mjs", import.meta.url));
const current = { id: 8, display_title: "oc-pr-123", run_attempt: 1 };

function check(t, pages, env = {}) {
  const dir = mkdtempSync(join(tmpdir(), "pr-budget-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  const output = join(dir, "output");
  writeFileSync(output, "");
  writeFileSync(join(dir, "gh"), `#!/bin/sh
set -eu
test "$*" = "api --paginate --slurp repos/org/repo/actions/workflows/opencode.yml/runs?per_page=100"
echo "$HISTORY"
exit "$STATUS"
`, { mode: 0o700 });
  const result = spawnSync(process.execPath, [script], {
    encoding: "utf8",
    env: {
      PATH: dir,
      GH_TOKEN: "test",
      GITHUB_REPOSITORY: "org/repo",
      GITHUB_RUN_ID: "8",
      GITHUB_RUN_ATTEMPT: "1",
      PR_NUMBER: "123",
      GITHUB_OUTPUT: output,
      HISTORY: JSON.stringify(pages),
      STATUS: "0",
      ...env,
    },
  });
  return { ...result, output: readFileSync(output, "utf8") };
}

test("the third attempt includes cancelled and timed-out runs across pages", (t) => {
  const result = check(t, [
    { total_count: 5, workflow_runs: [
      current,
      { ...current, id: 7, display_title: "oc-pr-1234" },
      { ...current, id: 6, display_title: "skipped" },
    ] },
    { total_count: 5, workflow_runs: [
      { ...current, id: 5, conclusion: "cancelled", event: "issue_comment" },
      { ...current, id: 4, conclusion: "timed_out", event: "pull_request_review_comment" },
    ] },
  ]);
  assert.equal(result.status, 0, result.stderr);
  assert.equal(result.output, "allowed=true\nattempts=3\n");
});

test("reruns of previous and current requests exhaust the budget", (t) => {
  const result = check(t, [{ total_count: 2, workflow_runs: [
    { ...current, run_attempt: 2 },
    { ...current, id: 7, run_attempt: 2 },
  ] }], { GITHUB_RUN_ATTEMPT: "2" });
  assert.equal(result.status, 0, result.stderr);
  assert.equal(result.output, "allowed=false\nattempts=4\n");
});

test("incomplete or unreliable history never grants access", (t) => {
  for (const [runs, total, env] of [
    [[current], 1, { STATUS: "1" }],
    [[current], 1, { GITHUB_RUN_ATTEMPT: "2" }],
    [[current], 2],
    [[current, current], 2],
    [[{ ...current, display_title: "oc-pr-12" }], 1],
    [[current, { ...current, id: 7, run_attempt: null }], 2],
  ]) {
    const result = check(t, [{ total_count: total, workflow_runs: runs }], env);
    assert.equal(result.status, 1, result.stderr);
    assert.equal(result.output, "");
  }
});
