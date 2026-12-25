import { defineConfig } from "@playwright/test";

/*
Браузерные сценарии идут против настоящего стека (api и web из compose.yaml),
без подмены ответов API: page.route в тестах запрещён спецификацией.
Один worker и без ретраев — сценарии последовательны и падают с первого раза.
Фронтенд открывается по сетевому псевдониму frontend: Chromium принудительно
переводит имя «web» на HTTPS, а dev-сервер отвечает только по HTTP.
*/
export default defineConfig({
  testDir: "./e2e",
  fullyParallel: false,
  workers: 1,
  retries: 0,
  reporter: [["list"]],
  use: {
    baseURL: process.env.BASE_URL ?? "http://frontend:5173",
    trace: "retain-on-failure",
  },
  projects: [{ name: "chromium", use: { browserName: "chromium" } }],
});
