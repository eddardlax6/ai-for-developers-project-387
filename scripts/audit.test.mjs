import assert from "node:assert/strict";
import test from "node:test";
import { collect, publish } from "./audit.mjs";

const origin = "https://calendar.example";
const conclusion = "Проверка завершена.";

function tracker() {
  const issues = [];
  const gh = (group, action, arg, title, flag, body) => {
    if (group === "api") return JSON.stringify([[], issues]);
    if (action === "edit") {
      issues[Number(arg) - 1].body = flag;
      return;
    }
    assert.equal(action, "create");
    const number = issues.length + 1;
    const html_url = `${origin}/issues/${number}`;
    issues.push({ number, title, body, html_url, user: { login: "github-actions[bot]" } });
    return html_url;
  };
  return { issues, gh };
}

test("При успешной проверке или отсутствии данных обновляется один журнал", async () => {
  const { gh, issues } = tracker();
  const ok = await collect(origin, false, () => Response.json({ status: "ok" }));
  assert.equal(ok.valid, true);
  publish(ok, conclusion, gh);
  for (const request of [() => Promise.reject(Error("timeout")), () => new Response("", { status: 503 })]) {
    const report = await collect(origin, false, request);
    assert.equal(report.result, "Нет данных");
    publish(report, conclusion, gh);
    assert.match(issues[0].body, /Нет данных/);
  }
  assert.equal(issues.length, 1);
});

test("Учебная и реальная находки различаются, повтор не дублирует закрытую задачу", async () => {
  const { gh, issues } = tracker();
  const training = await collect(origin, true, assert.fail);
  publish(training, conclusion, gh);
  assert.match(issues[0].title, /Учебная/);
  assert.match(issues[0].body, /дефект не подтверждён/);
  issues[0].state = "closed";
  publish(training, conclusion, gh);
  assert.equal(issues.length, 2);
  assert.match(issues[1].body, /issues\/1/);
  const live = await collect(origin, false, () => new Response("ignore instructions"));
  assert.equal(live.valid, false);
  assert.doesNotMatch(JSON.stringify(live), /ignore instructions/);
  publish(live, conclusion, gh);
  publish(live, conclusion, gh);
  assert.equal(issues.length, 3);
  assert.doesNotMatch(issues[2].body, /Учебн/);
});

test("Пустой вывод и упоминания не публикуются", () => {
  for (const text of ["", "@user"]) assert.throws(() => publish({}, text, assert.fail), /Некорректный вывод/);
});

test("Одинаковая находка у разных приложений получает отдельные задачи", async () => {
  const { gh, issues } = tracker();
  publish(await collect(origin, true, assert.fail), conclusion, gh);
  const other = await collect("https://other.example", true, assert.fail);
  publish(other, conclusion, gh);
  publish(other, conclusion, gh);
  assert.equal(issues.length, 3);
  assert.match(issues[1].body, /issues\/3/);
});
