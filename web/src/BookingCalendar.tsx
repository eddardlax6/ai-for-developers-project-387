import { useCallback, useEffect, useMemo, useState } from "react";
import { BookingForm, EMPTY_GUEST, type Guest } from "./BookingForm";
import { formatDayLabel, formatMinutes, formatMoscowInterval, formatMoscowTime, moscowDate } from "./format";
import { ApiError, DefaultService, type BookingConfirmation, type MeetingType, type Slot } from "./sdk";
import { BOOKING_WINDOW_DAYS, bookingWindow } from "./bookingWindow";

/*
Страница /booking?type=<идентификатор>: гость выбирает день окна записи и свободное время,
указывает имя и email и получает подтверждение. Данные приходят только через SDK;
окно записи считается на клиенте по московской дате — так же, как на сервере.
*/
type ReadyBooking = { meetingType: MeetingType; slots: Slot[] };

type BookingState =
  | { status: "loading" }
  | { status: "missing" }
  | { status: "failed" }
  | ({ status: "ready" } & ReadyBooking);

type Outcome =
  | { status: "idle" }
  | { status: "unavailable" }
  | { status: "booked"; confirmation: BookingConfirmation };

// fetchBooking загружает тип встречи и его свободные слоты за всё окно записи; null — тип не найден.
async function fetchBooking(meetingTypeId: string, days: string[]): Promise<ReadyBooking | null> {
  const types = await DefaultService.listMeetingTypes();
  const meetingType = types.find((type) => type.id === meetingTypeId);
  if (!meetingType) return null;
  const slots = await DefaultService.listAvailableSlots(meetingType.id, days[0], days[days.length - 1]);
  return { meetingType, slots };
}

// groupByDay раскладывает слоты по московским датам: дата → слоты по возрастанию.
function groupByDay(slots: Slot[]): Map<string, Slot[]> {
  const byDay = new Map<string, Slot[]>();
  for (const slot of slots) {
    const day = moscowDate(new Date(slot.startsAt));
    const daySlots = byDay.get(day) ?? [];
    daySlots.push(slot);
    byDay.set(day, daySlots);
  }
  return byDay;
}

export function BookingCalendar({ meetingTypeId }: { meetingTypeId: string | null }) {
  const [days, setDays] = useState(() => bookingWindow());
  const [selectedDay, setSelectedDay] = useState(days[0]);
  const [chosenStart, setChosenStart] = useState<string | null>(null);
  const [guest, setGuest] = useState<Guest>(EMPTY_GUEST);
  const [state, setState] = useState<BookingState>({ status: "loading" });
  const [outcome, setOutcome] = useState<Outcome>({ status: "idle" });

  const refreshWindow = useCallback(() => {
    const next = bookingWindow();
    if (!next.includes(selectedDay)) {
      setSelectedDay(next[0]);
      setChosenStart(null);
    }
    setDays(next);
  }, [selectedDay]);

  useEffect(() => {
    if (outcome.status === "booked") return;
    const checkDate = () => {
      if (moscowDate(new Date()) !== days[0]) refreshWindow();
    };
    const midnight = Date.parse(`${days[1]}T00:00:00+03:00`);
    const timer = window.setTimeout(checkDate, Math.max(0, midnight - Date.now()));
    document.addEventListener("visibilitychange", checkDate);
    return () => {
      window.clearTimeout(timer);
      document.removeEventListener("visibilitychange", checkDate);
    };
  }, [days, outcome.status, refreshWindow]);

  useEffect(() => {
    if (!meetingTypeId) {
      setState({ status: "missing" });
      return;
    }
    let cancelled = false;
    fetchBooking(meetingTypeId, days).then(
      (booking) => {
        if (cancelled) return;
        setState(booking ? { status: "ready", ...booking } : { status: "missing" });
      },
      (error) => {
        if (cancelled) return;
        setState(error instanceof ApiError && error.status === 404 ? { status: "missing" } : { status: "failed" });
      },
    );
    return () => {
      cancelled = true;
    };
  }, [meetingTypeId, days]);

  const slotsByDay = useMemo(
    () => (state.status === "ready" ? groupByDay(state.slots) : new Map<string, Slot[]>()),
    [state],
  );

  function selectDay(day: string) {
    setSelectedDay(day);
    setChosenStart(null);
    setOutcome({ status: "idle" });
  }

  function selectStart(startsAt: string) {
    setChosenStart(startsAt);
    setOutcome({ status: "idle" });
  }

  // Время успели занять: показываем объяснение, сбрасываем выбор и обновляем список свободных времён.
  function handleUnavailable() {
    setOutcome({ status: "unavailable" });
    setChosenStart(null);
    refreshWindow();
  }

  if (state.status === "loading") {
    return <p className="empty">Загружаем свободное время…</p>;
  }
  if (state.status === "missing") {
    return (
      <output className="empty">
        Этот тип встречи не найден. Выберите другой в <a href="/meetings">каталоге</a>.
      </output>
    );
  }
  if (state.status === "failed") {
    return (
      <p className="error" role="alert">
        Не удалось загрузить свободное время. Попробуйте обновить страницу.
      </p>
    );
  }

  if (outcome.status === "booked") {
    const { confirmation } = outcome;
    return (
      <div className="booking confirmation">
        <h2>Вы записаны</h2>
        <output className="success">
          {confirmation.guestName}, вы записаны на «{confirmation.meetingTypeTitle}» —{" "}
          {formatDayLabel(moscowDate(new Date(confirmation.startsAt)))},{" "}
          {formatMoscowInterval(confirmation.startsAt, confirmation.endsAt)} по Москве.{" "}
          <a href="/meetings">Записаться на другую встречу</a>
        </output>
      </div>
    );
  }

  const daySlots = slotsByDay.get(selectedDay) ?? [];
  return (
    <div className="booking">
      <h2>{state.meetingType.title}</h2>
      <p className="duration">{formatMinutes(state.meetingType.durationMinutes)}</p>
      <p className="hint">Запись открыта на {BOOKING_WINDOW_DAYS} дней вперёд, время московское</p>
      {outcome.status === "unavailable" && (
        <p className="error" role="alert">
          Это время уже заняли. Выберите другое время.
        </p>
      )}
      <fieldset className="days">
        <legend>День встречи</legend>
        <div className="options">
          {days.map((day) => (
            <button key={day} type="button" aria-pressed={day === selectedDay} onClick={() => selectDay(day)}>
              <time dateTime={day}>{formatDayLabel(day)}</time>
            </button>
          ))}
        </div>
      </fieldset>
      <fieldset className="slots">
        <legend>Время начала, {formatDayLabel(selectedDay)}</legend>
        {daySlots.length === 0 ? (
          <output className="empty">На этот день свободного времени нет</output>
        ) : (
          <div className="options">
            {daySlots.map((slot) => (
              <button
                key={slot.startsAt}
                type="button"
                aria-pressed={slot.startsAt === chosenStart}
                onClick={() => selectStart(slot.startsAt)}
              >
                {formatMoscowTime(slot.startsAt)}
              </button>
            ))}
          </div>
        )}
      </fieldset>
      {chosenStart && (
        <BookingForm
          meetingTypeId={state.meetingType.id}
          startsAt={chosenStart}
          durationMinutes={state.meetingType.durationMinutes}
          guest={guest}
          onGuestChange={setGuest}
          onBooked={(confirmation) => setOutcome({ status: "booked", confirmation })}
          onUnavailable={handleUnavailable}
          onMissing={() => setState({ status: "missing" })}
        />
      )}
    </div>
  );
}
