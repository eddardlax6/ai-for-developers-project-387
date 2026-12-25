import { expect, type APIRequestContext, type Page } from "@playwright/test";

/*
Общие помощники браузерных сценариев: календарные даты и времена по Москве, данные через настоящий API
и локаторы страницы выбора времени. Сервер стартует с пустым каталогом, поэтому каждый сценарий создаёт
свой тип встречи с уникальным идентификатором. Сценарии записи берут последний будний день окна и первое
свободное время — так они повторяемы против того же сервера и не мешают проверке 33 слотов на первом
буднем дне вперёд.
*/

// moscowDate — календарная дата момента по Москве в виде YYYY-MM-DD.
export function moscowDate(moment: Date): string {
  const parts = new Intl.DateTimeFormat("en-US", {
    timeZone: "Europe/Moscow",
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).formatToParts(moment);
  const get = (type: string) => parts.find((part) => part.type === type)?.value;
  return `${get("year")}-${get("month")}-${get("day")}`;
}

export function addDays(date: string, days: number): string {
  const [year, month, day] = date.split("-").map(Number);
  return new Date(Date.UTC(year, month - 1, day + days)).toISOString().slice(0, 10);
}

export function isWeekend(date: string): boolean {
  const weekday = new Date(`${date}T00:00:00Z`).getUTCDay();
  return weekday === 0 || weekday === 6;
}

// dayMatching — день окна записи (сегодня и следующие 13), удовлетворяющий условию: первый от начала или от конца.
function dayMatching(today: string, matches: (date: string) => boolean, from: "start" | "end"): string {
  const offsets = Array.from({ length: 14 }, (_, offset) => offset);
  if (from === "end") offsets.reverse();
  for (const offset of offsets) {
    const date = addDays(today, offset);
    if (matches(date)) return date;
  }
  throw new Error("в окне записи нет такого дня");
}

export function firstDayMatching(today: string, matches: (date: string) => boolean): string {
  return dayMatching(today, matches, "start");
}

// lastWeekday — последний будний день окна записи: сценарии записи уходят туда, чтобы не трогать
// первый будний день, на который опирается проверка 33 слотов.
export function lastWeekday(today: string): string {
  return dayMatching(today, (date) => !isWeekend(date), "end");
}

/*
dayLabel — подпись календарной даты дня окна: «пт, 16 января». Ожидание форматирует платформа
внутри страницы теста (Intl.DateTimeFormat по локали ru-RU), а не код приложения из web/src/format.ts,
поэтому ошибка форматирования в приложении замечается. Вызывать после открытия страницы.
*/
export function dayLabel(page: Page, date: string): Promise<string> {
  return page.evaluate(
    (date) =>
      new Intl.DateTimeFormat("ru-RU", { timeZone: "UTC", weekday: "short", day: "numeric", month: "long" }).format(
        new Date(`${date}T00:00:00Z`),
      ),
    date,
  );
}

// addMinutes — календарное время через minutes минут: «09:45» → «10:15».
export function addMinutes(time: string, minutes: number): string {
  const [hours, mins] = time.split(":").map(Number);
  const total = hours * 60 + mins + minutes;
  return `${String(Math.floor(total / 60)).padStart(2, "0")}:${String(total % 60).padStart(2, "0")}`;
}

/*
moscowTimestamp — метка UTC для календарных времени и даты по Москве в том же виде, что отдаёт сервер
(RFC 3339 без долей секунды): «2026-01-16», «10:00» → «2026-01-16T07:00:00Z». У Москвы нет перехода на летнее время.
*/
export function moscowTimestamp(date: string, time: string): string {
  return new Date(`${date}T${time}:00+03:00`).toISOString().replace(/\.\d{3}Z$/, "Z");
}

// uniqueId — идентификатор типа встречи, уникальный на запуск: данные живут в памяти сервера,
// и повторный запуск сценария против того же сервера не должен спотыкаться о повторный идентификатор.
export function uniqueId(prefix: string): string {
  return `${prefix}-${Date.now()}`;
}

// createMeetingType создаёт тип встречи через настоящий API и требует 201.
export async function createMeetingType(
  request: APIRequestContext,
  type: { id: string; title: string; description: string; durationMinutes: number },
): Promise<void> {
  const created = await request.post("/api/event-types", { data: type });
  expect(created.status()).toBe(201);
}

// chooseDay открывает день окна записи на странице выбора времени.
export async function chooseDay(page: Page, date: string) {
  await page.locator("button", { has: page.locator(`time[datetime="${date}"]`) }).click();
}

// startButtons — кнопки-времена выбранного дня.
export function startButtons(page: Page) {
  return page.getByRole("group", { name: /^Время начала/ }).getByRole("button");
}

// startButton — кнопка-время с данным текстом среди кнопок-времён выбранного дня.
export function startButton(page: Page, start: string) {
  return page.getByRole("group", { name: /^Время начала/ }).getByRole("button", { name: start, exact: true });
}

// firstStartTime — первое свободное время выбранного дня: его текст «ЧЧ:ММ».
export async function firstStartTime(page: Page): Promise<string> {
  const first = startButtons(page).first();
  await expect(first).toBeVisible();
  const start = (await first.textContent()) ?? "";
  expect(start).toMatch(/^\d{2}:\d{2}$/);
  return start;
}
