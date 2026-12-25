import { useEffect, useState } from "react";
import { DefaultService, type MeetingType } from "./sdk";
import { formatMinutes } from "./format";

type CatalogState =
  | { status: "loading" }
  | { status: "ready"; types: MeetingType[] }
  | { status: "failed" };

export function MeetingTypeCatalog() {
  const [state, setState] = useState<CatalogState>({ status: "loading" });

  useEffect(() => {
    DefaultService.listMeetingTypes().then(
      (types) => setState({ status: "ready", types }),
      () => setState({ status: "failed" }),
    );
  }, []);

  if (state.status === "failed") {
    return (
      <p className="error" role="alert">
        Не удалось загрузить типы встреч. Попробуйте обновить страницу.
      </p>
    );
  }

  // Пока каталог не загрузился или оказался пуст, гостю видно одно и то же понятное состояние.
  const types = state.status === "ready" ? state.types : [];
  if (types.length === 0) {
    return <p className="empty">Пока нет доступных типов встреч</p>;
  }

  /*
  Имя ссылки называет тип встречи: в списке ссылок экранного диктора однообразные «Выбрать»
  были бы неразличимы. Видимое слово «Выбрать» остаётся частью имени.
  */
  return (
    <ul className="meeting-types">
      {types.map((type) => (
        <li key={type.id} className="meeting-type">
          <h2>{type.title}</h2>
          <p>{type.description}</p>
          <p className="duration">{formatMinutes(type.durationMinutes)}</p>
          <a className="primary" href={`/booking?type=${encodeURIComponent(type.id)}`} aria-label={`Выбрать «${type.title}»`}>
            Выбрать
          </a>
        </li>
      ))}
    </ul>
  );
}
