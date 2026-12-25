import assert from "node:assert/strict";
import test from "node:test";
import { reviewContext } from "./review.mjs";

test("Длинное обсуждение сохраняет спецификацию, тикет, решение и статусы CI", () => {
  const long = "я".repeat(9000);
  const pr = { title: "Тема", body: long, comments: [{ body: long }],
    reviews: [{ body: "Исправить" }], statusCheckRollup: [{ name: "check", conclusion: "SUCCESS" }] };
  const issues = [
    { number: 1, body: long, comments: [long, "Согласовано #5 #6"] },
    { number: 5, body: "Спецификация" }, { number: 6, body: "Тикет" },
  ];
  const result = reviewContext(pr, issues, ["Недоступно #8"], [], "diff");
  const text = JSON.stringify(result);
  for (const part of ["Спецификация", "Тикет", "Согласовано #5 #6", "SUCCESS", "Исправить", "Недоступно #8"]) {
    assert.ok(text.includes(part), part);
  }
  assert.equal(result.truncated, true);
  assert.ok(text.length < 10000);
});
