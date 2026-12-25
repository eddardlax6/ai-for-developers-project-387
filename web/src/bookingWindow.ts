import { moscowDate } from "./format";

/*
Окно записи — те же 14 дней, что считает сервер: сегодняшний день по Москве и следующие 13.
Страница запрашивает слоты один раз за всё окно и раскладывает их по дням.
*/
export const BOOKING_WINDOW_DAYS = 14;

// parseDate читает YYYY-MM-DD как полночь UTC: с датой без времени работаем как с календарной.
function parseDate(date: string): Date {
  const [year, month, day] = date.split("-").map(Number);
  return new Date(Date.UTC(year, month - 1, day));
}

// formatDate — обратное к parseDate.
function formatDate(date: Date): string {
  return date.toISOString().slice(0, 10);
}

// bookingWindow перечисляет дни окна записи, начиная с сегодняшнего дня по Москве.
export function bookingWindow(today = moscowDate(new Date())): string[] {
  return Array.from({ length: BOOKING_WINDOW_DAYS }, (_, offset) =>
    formatDate(new Date(parseDate(today).getTime() + offset * 24 * 60 * 60 * 1000)),
  );
}
