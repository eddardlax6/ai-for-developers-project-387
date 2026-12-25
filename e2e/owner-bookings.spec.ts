import { expect, test } from "@playwright/test";
import {
  addMinutes,
  chooseDay,
  createMeetingType,
  dayLabel,
  firstStartTime,
  lastWeekday,
  moscowDate,
  moscowTimestamp,
  startButton,
} from "./helpers";

// Время на странице владельца — московское независимо от пояса браузера: сценарий идёт в чужом поясе.
test.use({ timezoneId: "Pacific/Honolulu" });

/*
Сквозной сценарий из спецификации: гость открывает каталог, выбирает тип, день и свободное время,
вводит имя и email, подтверждает запись — затем владелец видит её в общем списке. Один непрерывный
сценарий без подмены API: тип встречи создаём через настоящий API, остальное — через интерфейс.
*/
test("гость записывается через каталог, и владелец видит встречу в списке предстоящих", async ({ page, request }) => {
  // Название уникально на запуск: карточку в списке владельца ищем по названию.
  const stamp = Date.now();
  const id = `flow-${stamp}`;
  const title = `Стратегическая сессия ${stamp}`;
  await createMeetingType(request, { id, title, description: "Разберём цели и наметим шаги", durationMinutes: 30 });

  // Каталог: главная → «Записаться» → карточка типа → страница выбора времени.
  await page.goto("/");
  await page.getByRole("link", { name: "Записаться" }).click();
  await expect(page).toHaveURL(/\/meetings$/);
  const card = page.locator("li").filter({ has: page.locator(`a[href="/booking?type=${id}"]`) });
  await expect(card).toHaveCount(1);
  await card.getByRole("link", { name: `Выбрать «${title}»` }).click();
  await expect(page).toHaveURL(new RegExp(`/booking\\?type=${id}$`));
  await expect(page.getByRole("heading", { level: 2, name: title })).toBeVisible();

  // День и время: последний будний день окна, первое свободное время — от прошлых запусков могли остаться записи.
  const weekday = lastWeekday(moscowDate(new Date()));
  await chooseDay(page, weekday);
  const start = await firstStartTime(page);

  // До выбора времени формы нет; после выбора гость указывает имя и email.
  await expect(page.getByRole("button", { name: "Записаться" })).toHaveCount(0);
  await startButton(page, start).click();
  await page.getByLabel("Имя").fill("Анна Смирнова");
  await page.getByLabel("Email").fill("anna@example.com");
  await page.getByRole("button", { name: "Записаться" }).click();

  // Подтверждение называет гостя, тип, день и время по Москве; подпись дня форматирует платформа в браузере.
  const confirmation = page.getByRole("status");
  await expect(confirmation).toContainText("вы записаны");
  await expect(confirmation).toContainText(title);
  await expect(confirmation).toContainText(await dayLabel(page, weekday));
  await expect(confirmation).toContainText(`${start}–${addMinutes(start, 30)} по Москве`);
  await expect(confirmation).toContainText("Анна Смирнова");
  await expect(confirmation).not.toContainText("anna@example.com");

  // Владелец открывает свою страницу: список загружается сам, встреча — с типом, временем и контактами гостя.
  await page.goto("/owner");
  const list = page.getByRole("region", { name: "Предстоящие встречи" });
  const item = list.locator("li").filter({ has: page.getByRole("heading", { name: title, exact: true }) });
  await expect(item).toHaveCount(1);
  // Дату сверяем с меткой, которую отдаёт API (атрибут datetime), а подпись — с форматом платформы, не приложения.
  await expect(item.locator("time").first()).toHaveAttribute("datetime", moscowTimestamp(weekday, start));
  await expect(item.locator("time").first()).toHaveText(await dayLabel(page, weekday));
  await expect(item).toContainText(`${start}–${addMinutes(start, 30)}`);
  await expect(item).toContainText("по Москве");
  await expect(item).toContainText("Анна Смирнова");
  await expect(item).toContainText("anna@example.com");

  await expect(item).not.toContainText("Тема встречи");
  // Кнопка «Обновить» перезагружает список, не теряя встречу.
  await list.getByRole("button", { name: "Обновить" }).click();
  await expect(list.getByRole("button", { name: "Обновить" })).toBeEnabled();
  await expect(item).toContainText("anna@example.com");
});

test("гость исправляет длинную тему, владелец видит её только у этой встречи после обновления", async ({ page, request }) => {
  const id = `topic-${Date.now()}`;
  const title = `Обсуждение ${id}`;
  await createMeetingType(request, { id, title, description: "Вопросы команды", durationMinutes: 30 });
  await page.goto(`/booking?type=${id}`);
  await chooseDay(page, lastWeekday(moscowDate(new Date())));
  await startButton(page, await firstStartTime(page)).click();
  await page.getByLabel("Имя").fill("Вера");
  await page.getByLabel("Email").fill("vera@example.com");

  const topic = page.getByLabel("Тема встречи");
  await expect(topic).toHaveAccessibleDescription(/необязательно.*200/i);
  await expect(topic).toHaveAccessibleDescription(/список встреч открыт.*не указывайте конфиденциальные данные/i);
  const prefix = `<b>План</b> ${id} `;
  const text = `${prefix}${"💬".repeat(200 - prefix.length)}`;
  const posts: string[] = [];
  page.on("request", (req) => {
    if (req.method() === "POST") posts.push(req.url());
  });
  const submit = page.getByRole("button", { name: "Записаться" });
  await expect(page.getByText("Осталось символов: 200", { exact: true })).toBeVisible();
  await topic.press("a");
  await expect(page.getByText("Осталось символов: 199", { exact: true })).toBeVisible();
  await topic.press("b");
  await expect(page.getByText("Осталось символов: 198", { exact: true })).toBeVisible();
  await topic.press("Backspace");
  await expect(page.getByText("Осталось символов: 199", { exact: true })).toBeVisible();
  await topic.fill("💬");
  await expect(page.getByText("Осталось символов: 199", { exact: true })).toBeVisible();
  await topic.fill("   ");
  await expect(page.getByText("Осталось символов: 200", { exact: true })).toBeVisible();
  await topic.fill("!!!");
  await topic.selectText();
  await topic.press("ControlOrMeta+c");
  await topic.fill(text);
  await expect(page.getByText("Осталось символов: 0", { exact: true })).toBeVisible();
  await topic.press("End");
  await topic.press("ControlOrMeta+v");
  await expect(page.getByText("Превышение лимита: 3", { exact: true })).toBeVisible();
  await expect(topic).toHaveValue(`${text}!!!`);
  await topic.fill(`${text}!`);
  const excess = page.getByText("Превышение лимита: 1", { exact: true });
  await expect(excess).toBeVisible();
  await expect(topic).toHaveValue(`${text}!`);
  await submit.click();
  await expect(topic).toHaveAttribute("aria-invalid", "true");
  await expect(topic).toHaveAccessibleDescription(/не должна превышать 200/i);
  await expect(topic).toHaveAccessibleDescription(/список встреч открыт/i);
  await expect(excess).toBeVisible();
  await expect(topic).toHaveValue(`${text}!`);
  await topic.fill(`${text}!!`);
  await expect(page.getByText("Превышение лимита: 2", { exact: true })).toBeVisible();
  await expect(topic).toHaveAttribute("aria-invalid", "true");
  expect(posts).toHaveLength(0);

  await topic.fill(`  \u0085${text}  `);
  await expect(page.getByText("Осталось символов: 0", { exact: true })).toBeVisible();
  await expect(topic).not.toHaveAttribute("aria-invalid", "true");
  await submit.click();
  await expect(page.getByRole("status")).toContainText("вы записаны");
  await expect(page.getByRole("status")).not.toContainText(text);

  await page.goto("/owner");
  const list = page.getByRole("region", { name: "Предстоящие встречи" });
  const item = list.getByRole("listitem").filter({ hasText: title });
  await expect(item).toContainText("vera@example.com");
  await list.getByRole("button", { name: "Обновить" }).click();
  await expect(item).toContainText(text);
  await expect(list.getByRole("listitem").filter({ hasText: text })).toHaveCount(1);
});
