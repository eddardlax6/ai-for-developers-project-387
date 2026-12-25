import { execFileSync } from "node:child_process";
import { appendFileSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";

const { RUNNER_TEMP, GITHUB_SERVER_URL, GITHUB_REPOSITORY, GITHUB_RUN_ID } = process.env;
const run = `${GITHUB_SERVER_URL}/${GITHUB_REPOSITORY}/actions/runs/${GITHUB_RUN_ID}`;
const endpoint = "/api/health";
const expected = 'HTTP 200 и JSON {"status":"ok"}';
const journal = "Аудит календаря — последняя проверка";
const problem = "Проверить нарушение контракта /api/health";

export async function collect(origin, training, request = fetch) {
  const url = new URL(endpoint, origin);
  if (!/^https:\/\/[a-z0-9.-]+(:\d+)?$/i.test(url.origin)) throw Error("Нужен HTTPS-адрес приложения");
  const report = { url: url.href, expected, training };
  if (training) return { ...report, status: 200, observed: '{"status":"degraded"}', valid: false, result: "Учебное нарушение контракта" };

  let response;
  try {
    response = await request(url, { signal: AbortSignal.timeout(90000), redirect: "manual" });
    report.status = response.status;
    if (response.status >= 500) return { ...report, result: "Нет данных" };
    const body = await response.text();
    report.observed = "Ответ не является JSON";
    try {
      const data = JSON.parse(body);
      report.observed = data?.status !== "ok" ? "status отсутствует или отличается от ok"
        : Object.keys(data).length !== 1 ? "Лишние поля JSON" : "JSON соответствует контракту";
      report.valid = response.status === 200 && data?.status === "ok" && Object.keys(data).length === 1;
    } catch {
      report.valid = false;
    }
  } catch {
    return { ...report, result: "Нет данных" };
  }
  return { ...report, result: report.valid ? "Находок нет" : "Нарушение контракта" };
}

function gh(...args) {
  return execFileSync("gh", args, { encoding: "utf8" }).trim();
}

export function publish(report, conclusion, command = gh) {
  const text = conclusion.replace(/\x1b\[[0-9;]*m/g, "").trim();
  if (!text || text.length > 800 || /[@`<>]|:\/\/|\x1b/.test(text)) throw Error("Некорректный вывод агента");
  const issues = JSON.parse(command("api", "--paginate", "--slurp",
    "repos/{owner}/{repo}/issues?state=all&per_page=100")).flat().filter(issue => !issue.pull_request);
  const marker = `<!-- calendar-audit:${report.url}:${report.training ? "training" : "live"} -->`;
  const title = report.training ? `[Учебная задача] ${problem}` : problem;
  let body = [
    marker,
    report.training ? "**Учебный пример. Приложение не проверялось, дефект не подтверждён.**" : "Календарь звонков",
    `${report.url} — ${report.result}. HTTP ${report.status ?? "без ответа"}. ${report.observed ?? ""} Ожидается ${expected}.`,
    `Вывод OpenCode\n\n\`\`\`text\n${text}\n\`\`\``,
    `[Прогон и отчёт calendar-audit/report.json](${run})`,
  ].join("\n\n");
  if (report.valid === false) {
    const existing = issues.find(issue => issue.title === title ||
      (issue.body?.startsWith(marker) && issue.title !== journal));
    const task = existing?.html_url ?? command("issue", "create", "--title", title, "--body",
      body + "\n\nВоспроизвести ответ, сверить обработчик с контрактом и добавить регрессионный тест.");
    body += `\n\nЗадача по находке — ${task}`;
  }
  body = "<!-- calendar-audit-log -->\n" + body;
  const log = issues.find(issue => issue.body?.startsWith("<!-- calendar-audit-log -->") && issue.user.login === "github-actions[bot]");
  if (log) command("issue", "edit", String(log.number), "--body", body);
  else command("issue", "create", "--title", journal, "--body", body);
  return body;
}

if (import.meta.main) {
  const file = join(RUNNER_TEMP, "report.json");
  if (process.argv[2] === "collect") {
    const report = await collect(process.env.APP_URL, process.env.TRAINING === "true");
    writeFileSync(file, JSON.stringify(report, null, 2));
  } else if (process.argv[2] === "publish") {
    const body = publish(JSON.parse(readFileSync(file)), readFileSync(join(RUNNER_TEMP, "conclusion.txt"), "utf8"));
    appendFileSync(process.env.GITHUB_STEP_SUMMARY, body);
  } else throw Error("Ожидается collect или publish");
}
