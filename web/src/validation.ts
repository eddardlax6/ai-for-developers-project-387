import type { ApiErrorBody } from "./sdk";

/*
Общие помощники форм владельца и гостя: проверка тела ошибки API, разбор ошибок полей
и установщик значения поля. Правила полей повторяют сервер (internal/calendar) — формы
проверяют их до отправки, а ошибки сервера показывают у тех же полей его же сообщениями.
*/

// isApiErrorBody проверяет тело ошибки API, не доверяя типу any у ApiError.body.
export function isApiErrorBody(value: unknown): value is ApiErrorBody {
  return (
    typeof value === "object" &&
    value !== null &&
    "code" in value &&
    typeof value.code === "string" &&
    "message" in value &&
    typeof value.message === "string"
  );
}

// fieldErrorsOf собирает из тела ошибки API сообщения известных форме полей; чужие имена игнорирует.
export function fieldErrorsOf<F extends string>(body: ApiErrorBody | undefined, fields: readonly F[]): Partial<Record<F, string>> {
  const errors: Partial<Record<F, string>> = {};
  for (const { field, message } of body?.fieldErrors ?? []) {
    if ((fields as readonly string[]).includes(field)) errors[field as F] = message;
  }
  return errors;
}

// fieldSetter возвращает установщик значения одного поля: новое значение дополняет остальные поля формы.
export function fieldSetter<F extends string, V extends Record<F, string>>(
  values: V,
  set: (next: V) => void,
  field: F,
): (value: string) => void {
  return (value) => set({ ...values, [field]: value });
}
