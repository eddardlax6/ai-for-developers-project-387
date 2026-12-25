import assert from "node:assert/strict";
import test from "node:test";
import { canEdit } from "./commands.mjs";

test("Только явный запрос исправления разрешает публикацию коммита в PR", () => {
  for (const text of ["/oc объясни diff", "/opencode explain", "/oc исправь", "/oc исправься", "/oc вопрос\n/oc исправь текст"]) {
    assert.equal(canEdit(text), false, text);
  }
  assert.equal(canEdit("/oc исправь подсказку"), true);
  assert.equal(canEdit("/opencode исправь тест"), true);
});
