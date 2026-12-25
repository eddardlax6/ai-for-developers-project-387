import { readFileSync, writeFileSync } from "node:fs";

const maxIssues = 8;

export function reviewContext(pr, issues, missing, inline, diff) {
  let truncated = false;
  function cut(text = "", limit) {
    if (text.length > limit) truncated = true;
    return text.slice(0, limit);
  }
  function discussion(items, count, size) {
    if (items.length > count) truncated = true;
    return items.slice(-count).map(({ path, line, body }) => ({ path, line, body: cut(body, size) }));
  }
  const size = Math.floor(7800 / Math.max(1, issues.length));
  return {
    title: pr.title, body: cut(pr.body, 1400),
    checks: pr.statusCheckRollup.map(({ name, status, conclusion }) => ({ name, status, conclusion })),
    comments: discussion(pr.comments, 3, 300),
    reviews: discussion(pr.reviews, 3, 300),
    inline: discussion(inline, 4, 300),
    issues: issues.map(({ number, title, body, comments = [] }) => ({
      number, title, body: cut(body, size),
      approval: cut(comments.findLast(text => /^Согласовано #/.test(text)), 150),
      latest: cut(comments.at(-1), 250),
    })),
    missing, diff: cut(diff, 10500), truncated,
  };
}

if (import.meta.main) {
  const read = file => readFileSync("review-input/" + file, "utf8");
  const lines = file => read(file).split("\n").filter(Boolean);
  const numbers = lines("issues.txt");
  const missing = numbers.slice(maxIssues).map(id => "За пределами лимита #" + id);
  const issues = [];
  for (const id of numbers.slice(0, maxIssues)) {
    const raw = read("issue-" + id + ".json");
    if (!raw.trim()) missing.push("Недоступно #" + id);
    else {
      const issue = JSON.parse(raw);
      issues.push({ ...issue, comments: issue.comments.map(comment => comment.body) });
    }
  }
  const context = reviewContext(JSON.parse(read("pr.json")), issues, missing,
    lines("inline.jsonl").map(line => JSON.parse(line)), read("changes.diff"));
  writeFileSync("review-input/context.json", JSON.stringify(context));
  if (context.truncated || missing.length) {
    console.log("Ревью охватывает выдержки из материалов PR.", ...missing);
  }
}
