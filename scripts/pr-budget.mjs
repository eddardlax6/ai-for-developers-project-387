import { execFileSync } from "node:child_process";
import { appendFileSync } from "node:fs";

const limit = 3;
const {
  GITHUB_REPOSITORY: repository,
  GITHUB_RUN_ID: runId,
  GITHUB_RUN_ATTEMPT: attempt,
  PR_NUMBER: pr,
  GITHUB_OUTPUT: output,
} = process.env;

function positiveInteger(value) {
  return Number.isSafeInteger(value) && value > 0;
}

function countAttempts(pages) {
  const title = `oc-pr-${pr}`;
  const total = pages[0]?.total_count;
  const seen = new Set();
  let current = false;
  let attempts = 0;

  for (const page of pages) {
    if (page.total_count !== total || !Array.isArray(page.workflow_runs)) {
      throw new Error("Inconsistent workflow history");
    }
    for (const run of page.workflow_runs) {
      if (!positiveInteger(run.id) || seen.has(run.id) || typeof run.display_title !== "string") {
        throw new Error("Invalid or duplicate workflow run");
      }
      seen.add(run.id);
      if (run.display_title !== title) continue;
      if (!positiveInteger(run.run_attempt)) {
        throw new Error("Invalid workflow attempt");
      }
      attempts += run.run_attempt;
      if (String(run.id) === runId && String(run.run_attempt) === attempt) {
        current = true;
      }
    }
  }
  if (!current || seen.size !== total) {
    throw new Error("Incomplete workflow history or missing current attempt");
  }
  return attempts;
}

if (!repository || !output || !process.env.GH_TOKEN || ![pr, runId, attempt].every(
  (value) => /^[1-9]\d*$/.test(value),
)) {
  throw new Error("Missing or invalid workflow environment");
}

const history = execFileSync("gh", [
  "api", "--paginate", "--slurp",
  `repos/${repository}/actions/workflows/opencode.yml/runs?per_page=100`,
], { encoding: "utf8", maxBuffer: 128 * 1024 * 1024 });
const attempts = countAttempts(JSON.parse(history));
appendFileSync(output, `allowed=${attempts <= limit}\nattempts=${attempts}\n`);
