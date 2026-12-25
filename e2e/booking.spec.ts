import { expect, test } from "@playwright/test";
import {
  addDays,
  addMinutes,
  chooseDay,
  createMeetingType,
  firstDayMatching,
  firstStartTime,
  isWeekend,
  lastWeekday,
  moscowDate,
  moscowTimestamp,
  startButton,
  startButtons,
  uniqueId,
} from "./helpers";

// Время на странице — московское независимо от пояса браузера: сценарий идёт в чужом поясе.
test.use({ timezoneId: "Pacific/Honolulu" });

test("гость выбирает тип встречи в каталоге и видит свободное время", async ({ page, request }) => {
  // Сервер стартует с пустым каталогом: тип встречи создаём через настоящий API с уникальным идентификатором —
  // от прошлых запусков в каталоге могли остаться одноимённые.
  const id = uniqueId("calendar");
  await createMeetingType(request, {
    id,
    title: "Консультация",
    description: "Разберём вопрос и наметим шаги",
    durationMinutes: 60,
  });

  await page.goto("/meetings");
  const card = page.locator("li").filter({ has: page.locator(`a[href="/booking?type=${id}"]`) });
  await card.getByRole("link", { name: "Выбрать «Консультация»" }).click();
  await expect(page).toHaveURL(new RegExp(`/booking\\?type=${id}$`));
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Выбор времени");
  await expect(page.getByRole("heading", { level: 2, name: "Консультация" })).toBeVisible();
  await expect(page.getByText("60 минут", { exact: true })).toBeVisible();

  // Окно записи начинается с сегодняшнего дня по Москве и занимает 14 дней.
  const today = moscowDate(new Date());
  const days = page.getByRole("group", { name: "День встречи" }).getByRole("button");
  await expect(days).toHaveCount(14);
  await expect(days.first().locator("time")).toHaveAttribute("datetime", today);

  // Будний день впереди: целые рабочие сутки «Консультации» — с 09:00 до 17:00 по Москве.
  const weekday = firstDayMatching(today, (date) => date !== today && !isWeekend(date));
  await chooseDay(page, weekday);
  const times = startButtons(page);
  await expect(times).toHaveCount(33);
  await expect(times.first()).toHaveText("09:00");
  await expect(times.last()).toHaveText("17:00");

  // Выбранное время помечается; запись на него — в сквозном сценарии owner-bookings.spec.ts.
  await page.getByRole("button", { name: "10:00", exact: true }).click();
  await expect(page.getByRole("button", { name: "10:00", exact: true })).toHaveAttribute("aria-pressed", "true");

  // Выходной внутри окна — свободного времени нет.
  const weekend = firstDayMatching(today, isWeekend);
  await chooseDay(page, weekend);
  await expect(page.getByRole("status")).toHaveText("На этот день свободного времени нет");
  await expect(times).toHaveCount(0);

  await page.getByRole("link", { name: "Все типы встреч" }).click();
  await expect(page).toHaveURL(/\/meetings$/);
});

test("неизвестный тип встречи объясняет ошибку и возвращает в каталог", async ({ page }) => {
  await page.goto("/booking?type=no-such-type");

  await expect(page.getByRole("status")).toContainText("Этот тип встречи не найден");
  await page.getByRole("link", { name: "Все типы встреч" }).click();
  await expect(page).toHaveURL(/\/meetings$/);
});

test("гость видит понятное сообщение, если выбранное время успели занять", async ({ page, request }) => {
  const id = uniqueId("clash");
  const title = `Разбор задачи ${id}`;
  const originalTopic = "План проекта";
  const conflictingTopic = "Другая встреча";
  await createMeetingType(request, {
    id,
    title,
    description: "Сорок пять минут на одну задачу",
    durationMinutes: 45,
  });

  // Страница открыта и показывает свободные времена; затем это же время занимает другой гость через настоящий API.
  await page.goto(`/booking?type=${id}`);
  const weekday = lastWeekday(moscowDate(new Date()));
  await chooseDay(page, weekday);
  const start = await firstStartTime(page);
  const booked = await request.post("/api/bookings", {
    data: {
      meetingTypeId: id,
      startsAt: moscowTimestamp(weekday, start),
      guestName: "Борис",
      guestEmail: "boris@example.com",
      topic: originalTopic,
    },
  });
  expect(booked.status()).toBe(201);

  // На открытой странице гость выбирает уже занятое время и отправляет форму.
  await startButton(page, start).click();
  await page.getByLabel("Имя").fill("Анна");
  await page.getByLabel("Email").fill("anna@example.com");
  await page.getByLabel("Тема встречи").fill(conflictingTopic);
  await page.getByRole("button", { name: "Записаться" }).click();

  await expect(page.getByRole("alert")).toHaveText("Это время уже заняли. Выберите другое время.");
  // Список времён обновился: занятое время исчезло, выбор сброшен — формы нет.
  await expect(startButton(page, start)).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Записаться" })).toHaveCount(0);
  await expect(page.getByRole("status")).toHaveCount(0);

  await page.goto("/owner");
  const list = page.getByRole("region", { name: "Предстоящие встречи" });
  const item = list.getByRole("listitem").filter({ has: page.getByRole("heading", { name: title, exact: true }) });
  await expect(item).toHaveCount(1);
  await expect(item).toContainText("Борис");
  await expect(item).toContainText("boris@example.com");
  await expect(item).toContainText(originalTopic);
  await expect(item).not.toContainText(conflictingTopic);
});

test("форма гостя показывает ошибки у полей и не ограничивает длину имени и email", async ({ page, request }) => {
  const id = uniqueId("form");
  await createMeetingType(request, {
    id,
    title: "Экспресс-встреча",
    description: "Короткий разговор на 15 минут",
    durationMinutes: 15,
  });

  await page.goto(`/booking?type=${id}`);
  await chooseDay(page, lastWeekday(moscowDate(new Date())));
  await startButtons(page).first().click();

  // Пустые имя и email форма замечает до отправки: ошибки видны у тех же полей.
  await page.getByRole("button", { name: "Записаться" }).click();
  await expect(page.getByLabel("Имя")).toHaveAttribute("aria-describedby", "guestName-error");
  await expect(page.getByText("Имя обязательно")).toBeVisible();
  await expect(page.getByLabel("Имя")).toHaveAttribute("aria-invalid", "true");
  await expect(page.getByLabel("Email")).toHaveAttribute("aria-describedby", "guestEmail-error");
  await expect(page.getByText("Email обязателен")).toBeVisible();
  await expect(page.getByRole("status")).toHaveCount(0);
  await expect(page.getByRole("alert")).toHaveCount(0);

  // Email без точки в домене форма замечает тоже; имя уже верное, и форма снова готова к отправке.
  await page.getByLabel("Имя").fill("Анна");
  await page.getByLabel("Email").fill("anna@localhost");
  await page.getByRole("button", { name: "Записаться" }).click();
  await expect(page.getByText("Email должен выглядеть как адрес: текст, «@» и домен с точкой, без пробелов")).toBeVisible();
  await expect(page.getByLabel("Email")).toHaveAttribute("aria-invalid", "true");
  await expect(page.getByLabel("Имя")).not.toHaveAttribute("aria-invalid", "true");
  await expect(page.getByRole("button", { name: "Записаться" })).toBeEnabled();

  // Ограничений длины нет: длинные имя и email форма принимает, и сервер отвечает подтверждением.
  await page.getByLabel("Имя").fill("Анна".repeat(100));
  await page.getByLabel("Email").fill(`${"anna".repeat(100)}@example.com`);
  await page.getByRole("button", { name: "Записаться" }).click();
  await expect(page.getByRole("status")).toContainText("вы записаны");
});

test("после московской полуночи окно записи сдвигается без перезагрузки", async ({ page, request }) => {
  const id = uniqueId("midnight");
  await createMeetingType(request, { id, title: "Звонок", description: "Обсуждение", durationMinutes: 30 });
  const today = moscowDate(new Date());
  const yesterday = addDays(today, -1);
  await page.clock.install({ time: new Date(`${yesterday}T23:59:30+03:00`) });
  await page.goto(`/booking?type=${id}`);
  const days = page.getByRole("group", { name: "День встречи" }).locator("time");
  await expect(days.first()).toHaveAttribute("datetime", yesterday);
  await page.clock.fastForward(31000);
  await expect(days.first()).toHaveAttribute("datetime", today);
  await expect(days.last()).toHaveAttribute("datetime", addDays(today, 13));
  await expect(page.locator(".days button[aria-pressed=true] time")).toHaveAttribute("datetime", today);
});
