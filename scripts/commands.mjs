import { readFileSync } from "node:fs";

export function canEdit(body) {
  return /^\/(?:oc|opencode) исправь[ \t]+\S/u.test(body);
}

if (import.meta.main) {
  const { comment } = JSON.parse(readFileSync(process.env.GITHUB_EVENT_PATH, "utf8"));
  console.log("edit=" + canEdit(comment.body));
}
