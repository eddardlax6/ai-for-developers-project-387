import assert from "node:assert/strict";
import test from "node:test";

const origin = "http://127.0.0.1:5173";

const homeHeading = "<h1>Запись на звонок</h1>";
const catalogHeading = "<h1>Выберите тип встречи</h1>";
const emptyCatalog = '<p class="empty">Пока нет доступных типов встреч</p>';

test("календарь открывается и получает ответ API через фронтенд", async () => {
  const page = await fetch(origin);
  assert.equal(page.status, 200);
  assert.match(await page.text(), /<title>Календарь звонков<\/title>/);

  const health = await fetch(new URL("/api/health", origin));
  assert.equal(health.status, 200);
  assert.deepEqual(await health.json(), { status: "ok" });
});

test("каталог типов встреч отдаётся через фронтенд по контракту", async () => {
  // Сервер стартует с пустым каталогом: тип создаём сами с уникальным идентификатором — тест повторяем без перезапуска.
  const meetingType = { id: `smoke-${Date.now()}`, title: "Демонстрация", description: "Покажем, как работает сервис", durationMinutes: 60 };
  const created = await fetch(new URL("/api/event-types", origin), {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify(meetingType),
  });
  assert.equal(created.status, 201);
  assert.match(created.headers.get("content-type") ?? "", /^application\/json/);
  assert.deepEqual(await created.json(), meetingType);

  const response = await fetch(new URL("/api/event-types", origin));
  assert.equal(response.status, 200);
  assert.match(response.headers.get("content-type") ?? "", /^application\/json/);

  const types = await response.json();
  assert.ok(Array.isArray(types), "каталог — массив, а не null");
  for (const type of types) {
    assert.deepEqual(Object.keys(type).sort(), ["description", "durationMinutes", "id", "title"]);
  }
  assert.ok(types.some((type) => type.id === meetingType.id), "созданный тип входит в каталог");
});

test("страница каталога подключает скрипт и показывает пустое состояние до загрузки", async () => {
  const meetings = await fetch(new URL("/meetings", origin));
  assert.equal(meetings.status, 200);
  const content = await meetings.text();
  assert.ok(content.includes(catalogHeading));
  assert.ok(content.includes(emptyCatalog), "Пустое состояние каталога видно без JavaScript");
  assert.match(content, /<script\b[^>]*type="module"[^>]*src="\/src\/meetings\.tsx"[^>]*><\/script>/);
});

test("гость переходит к выбору типа встречи и возвращается на главную", async () => {
  const home = await fetch(origin);
  assert.equal(home.status, 200);
  const html = await home.text();
  assert.ok(html.includes(homeHeading));
  assert.ok(html.includes("<p>Выберите тип встречи и удобное время. Регистрация не нужна</p>"));

  const booking = html.match(/<a\b[^>]*\shref="([^"]+)"[^>]*>Записаться<\/a>/);
  assert.ok(booking, "На главной есть ссылка «Записаться»");
  const destination = new URL(booking[1], home.url);
  assert.equal(destination.href, origin + "/meetings");
  const meetings = await fetch(destination);
  assert.equal(meetings.status, 200);
  const content = await meetings.text();
  assert.ok(content.includes(catalogHeading));
  assert.ok(content.includes(emptyCatalog));

  const back = content.match(/<a\b[^>]*\shref="([^"]+)"[^>]*>На главную<\/a>/);
  assert.ok(back, "На странице выбора есть ссылка «На главную»");
  const returned = await fetch(new URL(back[1], meetings.url));
  assert.equal(returned.url, origin + "/");
  const returnedHtml = await returned.text();
  assert.ok(returnedHtml.includes(homeHeading));
});

test("владелец приходит с главной на страницу создания типа встречи", async () => {
  const home = await fetch(origin);
  assert.equal(home.status, 200);
  const html = await home.text();
  const owner = html.match(/<a\b[^>]*\shref="([^"]+)"[^>]*>Для владельца<\/a>/);
  assert.ok(owner, "На главной есть ссылка «Для владельца»");
  const destination = new URL(owner[1], home.url);
  assert.equal(destination.href, origin + "/owner");

  const page = await fetch(destination);
  assert.equal(page.status, 200);
  const content = await page.text();
  assert.ok(content.includes("<h1>Для владельца</h1>"));
  assert.match(content, /<script\b[^>]*type="module"[^>]*src="\/src\/owner\.tsx"[^>]*><\/script>/);
  // Секция предстоящих встреч — отдельный узел монтирования со своей точкой входа.
  assert.ok(content.includes('<section id="owner-bookings"'), "На странице владельца есть секция предстоящих встреч");
  assert.match(content, /<script\b[^>]*type="module"[^>]*src="\/src\/owner-bookings\.tsx"[^>]*><\/script>/);
});

test("предстоящие встречи владельца отдаются через фронтенд по контракту", async () => {
  const response = await fetch(new URL("/api/owner/bookings", origin));
  assert.equal(response.status, 200);
  assert.match(response.headers.get("content-type") ?? "", /^application\/json/);

  // На свежем стеке записей нет; после браузерных сценариев они появляются — проверяем форму каждого элемента.
  const bookings = await response.json();
  assert.ok(Array.isArray(bookings), "список — массив, а не null");
  for (const booking of bookings) {
    assert.deepEqual(Object.keys(booking).sort(), [
      "endsAt",
      "guestEmail",
      "guestName",
      "id",
      "meetingTypeId",
      "meetingTypeTitle",
      "startsAt",
    ]);
  }
});

test("страница выбора времени подключает скрипт и ведёт назад в каталог", async () => {
  const booking = await fetch(new URL("/booking?type=demo", origin));
  assert.equal(booking.status, 200);
  const content = await booking.text();
  assert.ok(content.includes("<h1>Выбор времени</h1>"));
  assert.ok(content.includes("Загружаем свободное время"), "Состояние загрузки видно без JavaScript");
  assert.match(content, /<script\b[^>]*type="module"[^>]*src="\/src\/booking\.tsx"[^>]*><\/script>/);

  const back = content.match(/<a\b[^>]*\shref="([^"]+)"[^>]*>Все типы встреч<\/a>/);
  assert.ok(back, "На странице выбора времени есть ссылка в каталог");
  const catalog = await fetch(new URL(back[1], booking.url));
  assert.equal(catalog.url, origin + "/meetings");
  assert.equal(catalog.status, 200);
});

test("слоты типа встречи отдаются через фронтенд по контракту", async () => {
  // Свой тип встречи на 60 минут с уникальным идентификатором и первый будний день вперёд по Москве:
  // браузерные сценарии записывают на последний будний день окна, поэтому здесь всегда 33 старта с 09:00 до 17:00.
  const id = `smoke-slots-${Date.now()}`;
  const created = await fetch(new URL("/api/event-types", origin), {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({ id, title: "Консультация", description: "Разберём вопрос и наметим шаги", durationMinutes: 60 }),
  });
  assert.equal(created.status, 201);

  const weekday = firstWeekdayAhead();
  const response = await fetch(new URL(`/api/event-types/${id}/slots?from=${weekday}&to=${weekday}`, origin));
  assert.equal(response.status, 200);
  assert.match(response.headers.get("content-type") ?? "", /^application\/json/);

  const slots = await response.json();
  assert.equal(slots.length, 33);
  const starts = slots.map(({ startsAt }) => startsAt);
  assert.deepEqual(starts, [...starts].sort(), "слоты отсортированы по возрастанию");
  assert.deepEqual(slots[0], { startsAt: `${weekday}T06:00:00Z`, endsAt: `${weekday}T07:00:00Z` });
  assert.deepEqual(slots.at(-1), { startsAt: `${weekday}T14:00:00Z`, endsAt: `${weekday}T15:00:00Z` });
  for (const { startsAt, endsAt } of slots) {
    assert.match(startsAt, /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$/, "метки в UTC");
    assert.equal(Date.parse(endsAt) - Date.parse(startsAt), 60 * 60 * 1000, "длительность слота равна длительности типа");
  }
});

// moscowDate — календарная дата момента по Москве в виде YYYY-MM-DD.
function moscowDate(moment) {
  const parts = new Intl.DateTimeFormat("en-US", { timeZone: "Europe/Moscow", year: "numeric", month: "2-digit", day: "2-digit" }).formatToParts(moment);
  const get = (type) => parts.find((part) => part.type === type).value;
  return `${get("year")}-${get("month")}-${get("day")}`;
}

// firstWeekdayAhead — первый будний день после сегодняшнего по Москве.
function firstWeekdayAhead() {
  for (let offset = 1; offset < 14; offset += 1) {
    const date = moscowDate(new Date(Date.now() + offset * 24 * 60 * 60 * 1000));
    const weekday = new Date(`${date}T00:00:00Z`).getUTCDay();
    if (weekday !== 0 && weekday !== 6) return date;
  }
  throw new Error("впереди нет буднего дня");
}
