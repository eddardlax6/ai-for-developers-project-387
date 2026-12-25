/*
Форматирование календарных величин для страниц гостя и владельца. Все даты и времена — Europe/Moscow
независимо от часового пояса браузера: метки приходят из API в UTC, а календарь живёт по Москве.
*/
const MOSCOW = "Europe/Moscow";

// moscowParts раскладывает момент в именованные части даты и времени по Москве.
function moscowParts(moment: Date, options: Intl.DateTimeFormatOptions): Record<string, string> {
  const parts: Record<string, string> = {};
  for (const part of new Intl.DateTimeFormat("en-US", { timeZone: MOSCOW, ...options }).formatToParts(moment)) {
    parts[part.type] = part.value;
  }
  return parts;
}

// moscowDate возвращает календарную дату момента по Москве в виде YYYY-MM-DD.
export function moscowDate(moment: Date): string {
  const { year, month, day } = moscowParts(moment, { year: "numeric", month: "2-digit", day: "2-digit" });
  return `${year}-${month}-${day}`;
}

// formatMoscowTime показывает время начала слота по Москве: «10:00».
export function formatMoscowTime(startsAt: string): string {
  const { hour, minute } = moscowParts(new Date(startsAt), { hour: "2-digit", minute: "2-digit", hourCycle: "h23" });
  return `${hour}:${minute}`;
}

// formatMoscowInterval показывает интервал встречи по Москве: «10:00–11:00».
export function formatMoscowInterval(startsAt: string, endsAt: string): string {
  return `${formatMoscowTime(startsAt)}–${formatMoscowTime(endsAt)}`;
}

// addMinutes сдвигает метку на целое число минут и возвращает метку в UTC (ISO) — как метки из API.
export function addMinutes(startsAt: string, minutes: number): string {
  return new Date(new Date(startsAt).getTime() + minutes * 60_000).toISOString();
}

// formatDayLabel подписывает календарную дату дня окна: «пт, 16 января». Дата без времени, поэтому пояс — UTC.
export function formatDayLabel(date: string): string {
  return new Intl.DateTimeFormat("ru-RU", { timeZone: "UTC", weekday: "short", day: "numeric", month: "long" }).format(
    new Date(`${date}T00:00:00Z`),
  );
}

export function formatMinutes(minutes: number): string {
  const lastDigit = minutes % 10;
  const lastTwo = minutes % 100;
  if (lastDigit === 1 && lastTwo !== 11) return `${minutes} минута`;
  if (lastDigit >= 2 && lastDigit <= 4 && (lastTwo < 12 || lastTwo > 14)) return `${minutes} минуты`;
  return `${minutes} минут`;
}
