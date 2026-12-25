import { useCallback, useEffect, useState } from "react";
import { formatDayLabel, formatMoscowTime, moscowDate } from "./format";
import { DefaultService, type OwnerBooking } from "./sdk";

/*
Секция «Предстоящие встречи» на странице владельца: встречи всех типов, которые ещё не закончились,
по возрастанию времени начала. Для каждой — тип, дата и время по Москве, имя и email гостя.
Список загружается при открытии страницы и по кнопке «Обновить»; данные приходят только через SDK.
Email гостя здесь единственное место, где он виден, — гостевые ответы его не раскрывают.
*/
type State = { status: "loading" } | { status: "failed" } | { status: "ready"; bookings: OwnerBooking[] };

export function OwnerBookings() {
  const [state, setState] = useState<State>({ status: "loading" });

  // Во время обновления показываем сообщение о загрузке; предыдущий список не сохраняем —
  // владелец должен видеть актуальное состояние, а не смесь старого и нового.
  const load = useCallback(async () => {
    setState({ status: "loading" });
    try {
      const bookings = await DefaultService.listOwnerBookings();
      setState({ status: "ready", bookings });
    } catch {
      setState({ status: "failed" });
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  return (
    <div className="owner-bookings">
      <div className="owner-bookings-header">
        <h2 id="owner-bookings-title">Предстоящие встречи</h2>
        <button type="button" onClick={load} disabled={state.status === "loading"}>
          Обновить
        </button>
      </div>
      {state.status === "loading" && <p className="empty">Загружаем встречи…</p>}
      {state.status === "failed" && (
        <p className="error" role="alert">
          Не удалось загрузить встречи. Попробуйте ещё раз.
        </p>
      )}
      {state.status === "ready" && state.bookings.length === 0 && <p className="empty">Пока нет записей</p>}
      {state.status === "ready" && state.bookings.length > 0 && (
        <ul className="owner-bookings-list">
          {state.bookings.map((booking) => (
            <li key={booking.id} className="owner-booking">
              <h3>{booking.meetingTypeTitle}</h3>
              <p className="when">
                <time dateTime={booking.startsAt}>{formatDayLabel(moscowDate(new Date(booking.startsAt)))}</time>,{" "}
                <time dateTime={booking.startsAt}>{formatMoscowTime(booking.startsAt)}</time>–
                <time dateTime={booking.endsAt}>{formatMoscowTime(booking.endsAt)}</time> по Москве
              </p>
              <p className="guest">
                {booking.guestName}, <a href={`mailto:${booking.guestEmail}`}>{booking.guestEmail}</a>
              </p>
              {booking.topic && <p className="topic">Тема встречи — {booking.topic}</p>}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
