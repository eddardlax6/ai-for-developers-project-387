import { useState, type FormEvent } from "react";
import { FormField } from "./FormField";
import { addMinutes, formatDayLabel, formatMoscowInterval, moscowDate } from "./format";
import { ApiError, DefaultService, type BookingConfirmation } from "./sdk";
import { fieldErrorsOf, fieldSetter, isApiErrorBody } from "./validation";

/*
Правила полей те же, что сервер проверяет в internal/calendar/booking.go — и те же, что в спецификации:
имя и email обязательны, у email базовая форма (текст, «@», домен с точкой, без пробелов),
ограничений длины нет. Форма проверяет правила до отправки, а ошибки сервера показывает
у тех же полей его же сообщениями.
*/
// Базовая форма почтового адреса: текст, «@», домен с точкой, без пробелов.
const EMAIL_PATTERN = /^[^@\s]+@[^@\s]+\.[^@\s]+$/;

export type Guest = { guestName: string; guestEmail: string };

const FIELDS = ["guestName", "guestEmail"] as const;
type Field = (typeof FIELDS)[number];
type FieldErrors = Partial<Record<Field, string>>;

// EMPTY_GUEST — пустые данные гостя, с которых начинается форма.
export const EMPTY_GUEST: Guest = { guestName: "", guestEmail: "" };

function validate(guest: Guest): FieldErrors {
  const errors: FieldErrors = {};
  if (guest.guestName.trim() === "") {
    errors.guestName = "Имя обязательно";
  }
  const email = guest.guestEmail.trim();
  if (email === "") {
    errors.guestEmail = "Email обязателен";
  } else if (!EMAIL_PATTERN.test(email)) {
    errors.guestEmail = "Email должен выглядеть как адрес: текст, «@» и домен с точкой, без пробелов";
  }
  return errors;
}

type BookingFormProps = {
  meetingTypeId: string;
  /** Метка выбранного старта из API — уходит в запрос как есть. */
  startsAt: string;
  durationMinutes: number;
  guest: Guest;
  onGuestChange: (guest: Guest) => void;
  onBooked: (confirmation: BookingConfirmation) => void;
  /** Сервер ответил 409 SLOT_UNAVAILABLE: время успели занять. */
  onUnavailable: () => void;
  /** Тип встречи больше не существует. */
  onMissing: () => void;
};

export function BookingForm({
  meetingTypeId,
  startsAt,
  durationMinutes,
  guest,
  onGuestChange,
  onBooked,
  onUnavailable,
  onMissing,
}: BookingFormProps) {
  const [fieldErrors, setFieldErrors] = useState<FieldErrors>({});
  const [failed, setFailed] = useState(false);
  const [submitting, setSubmitting] = useState(false);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const errors = validate(guest);
    setFieldErrors(errors);
    setFailed(false);
    if (Object.keys(errors).length > 0) return;

    setSubmitting(true);
    try {
      const confirmation = await DefaultService.createBooking({
        meetingTypeId,
        startsAt,
        guestName: guest.guestName.trim(),
        guestEmail: guest.guestEmail.trim(),
      });
      onBooked(confirmation);
    } catch (error) {
      if (!(error instanceof ApiError)) {
        setFailed(true);
        return;
      }
      // Конфликт знает только сервер: страница обновит список времён и сбросит выбор.
      if (error.status === 409 && isApiErrorBody(error.body) && error.body.code === "SLOT_UNAVAILABLE") {
        onUnavailable();
        return;
      }
      if (error.status === 404) {
        onMissing();
        return;
      }
      const serverErrors = fieldErrorsOf(isApiErrorBody(error.body) ? error.body : undefined, FIELDS);
      if (Object.keys(serverErrors).length > 0) {
        setFieldErrors(serverErrors);
        return;
      }
      setFailed(true);
    } finally {
      setSubmitting(false);
    }
  }

  const day = formatDayLabel(moscowDate(new Date(startsAt)));

  return (
    <form className="guest-form" noValidate onSubmit={handleSubmit}>
      <p className="chosen">
        Вы выбрали {day}, {formatMoscowInterval(startsAt, addMinutes(startsAt, durationMinutes))}
      </p>
      <FormField
        id="guestName"
        label="Имя"
        value={guest.guestName}
        onChange={fieldSetter(guest, onGuestChange, "guestName")}
        error={fieldErrors.guestName}
        autoComplete="name"
      />
      <FormField
        id="guestEmail"
        label="Email"
        value={guest.guestEmail}
        onChange={fieldSetter(guest, onGuestChange, "guestEmail")}
        error={fieldErrors.guestEmail}
        type="email"
        autoComplete="email"
      />
      {failed && (
        <p className="error" role="alert">
          Не удалось записаться. Попробуйте ещё раз.
        </p>
      )}
      <button type="submit" disabled={submitting}>
        Записаться
      </button>
    </form>
  );
}
