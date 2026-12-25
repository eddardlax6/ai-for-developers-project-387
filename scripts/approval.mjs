import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";

export function verify(event, read) {
  const owner = event.repository.owner.login;
  const match = event.comment.body.trim().match(/^\/(?:oc|opencode) implement-spec #([1-9]\d*) (https:\/\/github\.com\/[^\s]+#issuecomment-([1-9]\d*))$/);
  if (!match) throw Error("Ожидается /oc implement-spec #номер ссылка-на-согласование");
  const [, spec, link, id] = match;
  const approval = read(id);
  const prefix = "Согласовано #" + spec + " ";
  if (approval.html_url !== link || link !== event.issue.html_url + "#issuecomment-" + id ||
      approval.user.login !== owner || approval.user.type !== "User" ||
      !approval.body.startsWith(prefix) || !/^#\d+( #\d+)*$/.test(approval.body.slice(prefix.length).trim())) {
    throw Error("Нужно согласование владельца в исходном issue со списком тикетов");
  }
}

if (import.meta.main) {
  const event = JSON.parse(readFileSync(process.env.GITHUB_EVENT_PATH, "utf8"));
  verify(event, id => JSON.parse(execFileSync("gh", [
    "api", "repos/" + event.repository.full_name + "/issues/comments/" + id,
  ], { encoding: "utf8" })));
}
