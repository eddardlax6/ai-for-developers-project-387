import { useState, type FormEvent } from "react";
import { FormField } from "./FormField";
import { ApiError, DefaultService } from "./sdk";
import { fieldErrorsOf, fieldSetter, isApiErrorBody } from "./validation";

/*
Правила полей те же, что сервер проверяет в internal/calendar/meeting_type.go — и те же, что в спецификации:
название и описание обязательны (строка из пробелов не годится), длительность — положительное целое,
ограничений длины нет. Единственное ограничение — идентификатор: он попадает в адрес страницы встречи
и в путь API, поэтому пробелы и разделители URL запрещены.
Форма проверяет правила до отправки, а ошибки сервера показывает у тех же полей его же сообщениями.
*/
const ID_PATTERN = /^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$/;
const MAX_ID_LENGTH = 64;
const MIN_DURATION_MINUTES = 1;

const FIELDS = ["id", "title", "description", "durationMinutes"] as const;
type Field = (typeof FIELDS)[number];
type FieldErrors = Partial<Record<Field, string>>;
type FormValues = Record<Field, string>;

const EMPTY_VALUES: FormValues = { id: "", title: "", description: "", durationMinutes: "" };

type Outcome =
  | { status: "idle" }
  | { status: "submitting" }
  | { status: "created"; title: string }
  | { status: "failed"; message: string };

function validate(values: FormValues): FieldErrors {
  const errors: FieldErrors = {};
  if (!ID_PATTERN.test(values.id)) {
    errors.id = `Идентификатор — от 1 до ${MAX_ID_LENGTH} символов: латинские буквы, цифры, дефис и подчёркивание; первый символ — буква или цифра`;
  }
  if (values.title.trim() === "") {
    errors.title = "Название обязательно";
  }
  if (values.description.trim() === "") {
    errors.description = "Описание обязательно";
  }
  const duration = Number(values.durationMinutes.trim());
  if (!Number.isInteger(duration) || duration < MIN_DURATION_MINUTES) {
    errors.durationMinutes = "Длительность должна быть целым положительным числом минут";
  }
  return errors;
}

export function MeetingTypeForm() {
  const [values, setValues] = useState<FormValues>(EMPTY_VALUES);
  const [fieldErrors, setFieldErrors] = useState<FieldErrors>({});
  const [outcome, setOutcome] = useState<Outcome>({ status: "idle" });

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const errors = validate(values);
    setFieldErrors(errors);
    setOutcome({ status: "idle" });
    if (Object.keys(errors).length > 0) return;

    setOutcome({ status: "submitting" });
    try {
      const created = await DefaultService.createMeetingType({
        id: values.id,
        title: values.title.trim(),
        description: values.description.trim(),
        durationMinutes: Number(values.durationMinutes),
      });
      setFieldErrors({});
      setValues(EMPTY_VALUES);
      setOutcome({ status: "created", title: created.title });
    } catch (error) {
      const body = error instanceof ApiError && isApiErrorBody(error.body) ? error.body : undefined;
      const serverErrors: FieldErrors = fieldErrorsOf(body, FIELDS);
      // Повторный идентификатор знает только сервер: его сообщение показываем у поля «Идентификатор».
      if (error instanceof ApiError && error.status === 409) {
        serverErrors.id = body?.message ?? "Тип встречи с таким идентификатором уже существует";
      }
      setFieldErrors(serverErrors);
      setOutcome(
        Object.keys(serverErrors).length > 0
          ? { status: "idle" }
          : { status: "failed", message: body?.message ?? "Не удалось создать тип встречи. Попробуйте ещё раз." },
      );
    }
  }

  return (
    <>
      <form className="meeting-type-form" noValidate onSubmit={handleSubmit}>
        <h2>Новый тип встречи</h2>
        <FormField
          id="id"
          label="Идентификатор"
          value={values.id}
          onChange={fieldSetter(values, setValues, "id")}
          error={fieldErrors.id}
          maxLength={MAX_ID_LENGTH}
          hint="Латинские буквы, цифры, дефис и подчёркивание, до 64 символов, первый — буква или цифра. Идентификатор попадает в адрес страницы встречи и в путь API, поэтому пробелы и разделители URL запрещены"
        />
        <FormField
          id="title"
          label="Название"
          value={values.title}
          onChange={fieldSetter(values, setValues, "title")}
          error={fieldErrors.title}
        />
        <FormField
          id="description"
          label="Описание"
          value={values.description}
          onChange={fieldSetter(values, setValues, "description")}
          error={fieldErrors.description}
          multiline
        />
        <FormField
          id="durationMinutes"
          label="Длительность в минутах"
          value={values.durationMinutes}
          onChange={fieldSetter(values, setValues, "durationMinutes")}
          error={fieldErrors.durationMinutes}
          type="number"
          min={MIN_DURATION_MINUTES}
        />
        <button type="submit" disabled={outcome.status === "submitting"}>
          Создать
        </button>
      </form>
      {outcome.status === "created" && (
        <output className="success">
          Тип встречи «{outcome.title}» создан. <a href="/meetings">Показать в каталоге</a>
        </output>
      )}
      {outcome.status === "failed" && (
        <p className="error" role="alert">
          {outcome.message}
        </p>
      )}
    </>
  );
}
