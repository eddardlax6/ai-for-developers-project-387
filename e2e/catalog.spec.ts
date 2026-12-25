import { expect, test } from "@playwright/test";
import { createMeetingType, uniqueId } from "./helpers";

test("гость переходит с главной к каталогу и видит типы встреч", async ({ page, request }) => {
  // Сервер стартует с пустым каталогом: типы создаём через настоящий API с уникальными идентификаторами —
  // от прошлых запусков в каталоге могли остаться одноимённые, поэтому карточки ищем по ссылке на страницу встречи.
  const consultation = uniqueId("consultation");
  const express = uniqueId("express");
  await createMeetingType(request, {
    id: consultation,
    title: "Консультация",
    description: "Разберём вопрос и наметим шаги",
    durationMinutes: 60,
  });
  await createMeetingType(request, {
    id: express,
    title: "Экспресс-встреча",
    description: "Короткий разговор на 15 минут",
    durationMinutes: 15,
  });

  await page.goto("/");
  await page.getByRole("link", { name: "Записаться" }).click();
  await expect(page).toHaveURL(/\/meetings$/);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Выберите тип встречи");
  await expect(page.getByText("Пока нет доступных типов встреч")).toBeHidden();

  const consultationCard = page.locator("li").filter({ has: page.locator(`a[href="/booking?type=${consultation}"]`) });
  await expect(consultationCard).toHaveCount(1);
  await expect(consultationCard.getByRole("heading", { name: "Консультация" })).toBeVisible();
  await expect(consultationCard.getByText("Разберём вопрос и наметим шаги")).toBeVisible();
  await expect(consultationCard.getByText("60 минут", { exact: true })).toBeVisible();

  const expressCard = page.locator("li").filter({ has: page.locator(`a[href="/booking?type=${express}"]`) });
  await expect(expressCard).toHaveCount(1);
  await expect(expressCard.getByRole("heading", { name: "Экспресс-встреча" })).toBeVisible();
  await expect(expressCard.getByText("Короткий разговор на 15 минут")).toBeVisible();
  await expect(expressCard.getByText("15 минут", { exact: true })).toBeVisible();
});
