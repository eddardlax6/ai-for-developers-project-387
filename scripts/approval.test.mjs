import assert from "node:assert/strict";
import test from "node:test";
import { verify } from "./approval.mjs";

const issue = "https://github.com/owner/calendar/issues/1";
const link = issue + "#issuecomment-42";
const event = {
  repository: { owner: { login: "owner" } },
  issue: { html_url: issue },
  comment: { body: "/oc implement-spec #2 " + link },
};
const approval = {
  html_url: link,
  user: { login: "owner", type: "User" },
  body: "Согласовано #2 #3 #4",
};

test("Владелец подтвердил спецификацию и тикеты в исходном обсуждении", () => {
  verify(event, id => {
    assert.equal(id, "42");
    return approval;
  });
});

test("Отказ при подмене автора, ссылки, спецификации или отсутствии тикетов", () => {
  for (const change of [
    { user: { login: "other", type: "User" } },
    { user: { login: "owner", type: "Bot" } },
    { html_url: link + "0" },
    { body: "Согласовано #20 #3" },
    { body: "Согласовано #2" },
  ]) assert.throws(() => verify(event, () => ({ ...approval, ...change })));
  assert.throws(() => verify({ ...event, issue: { html_url: issue + "0" } }, () => approval));
});
