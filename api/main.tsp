import "@typespec/http";
import "@typespec/openapi";

using TypeSpec.Http;
using TypeSpec.OpenAPI;

@service(#{ title: "Календарь звонков" })
namespace Calendar;

model Health {
  status: "ok";
}

@route("/api/health")
@get
@operationId("getHealth")
op getHealth(): Health;

model MeetingType {
  id: string;
  title: string;
  description: string;
  durationMinutes: int32;
}

model CreateMeetingType {
  /**
   * Уникальный идентификатор, задаваемый владельцем календаря: 1–64 символа латиницы,
   * цифр, дефиса и подчёркивания, первый символ — буква или цифра. Идентификатор попадает
   * в адрес страницы встречи (/booking?type=<id>) и в путь API (/api/event-types/{id}/slots),
   * поэтому пробелы и разделители URL запрещены.
   */
  id: string;
  /**
   * Обязательное название; строка из пробелов недопустима. Ограничения длины нет —
   * размер защищает только лимит тела запроса.
   */
  title: string;
  /**
   * Обязательное описание; строка из пробелов недопустима. Ограничения длины нет —
   * размер защищает только лимит тела запроса.
   */
  description: string;
  /** Положительная длительность в целых минутах; верхней границы нет. */
  durationMinutes: int32;
}

model Slot {
  /** Момент начала в UTC; клиент отображает его в Europe/Moscow. */
  startsAt: utcDateTime;
  /** Момент окончания в UTC. */
  endsAt: utcDateTime;
}

model CreateBooking {
  /** Идентификатор существующего типа встречи; непустая строка. */
  meetingTypeId: string;
  /** Момент начала в UTC (RFC 3339): свободный старт, подходящий длительности типа встречи. */
  startsAt: utcDateTime;
  /**
   * Обязательное имя гостя; строка из пробелов недопустима, краевые пробелы обрезаются.
   * Ограничения длины нет — размер защищает только лимит тела запроса.
   */
  guestName: string;
  /**
   * Обязательный email гостя базовой формы: текст, `@`, домен с точкой, без пробелов; краевые
   * пробелы обрезаются. Ограничения длины нет — размер защищает только лимит тела запроса.
   */
  guestEmail: string;
  /** До 200 кодовых точек Unicode после обрезки краевых пробелов. Пустая строка равнозначна отсутствию темы. */
  topic?: string;
}

model BookingConfirmation {
  /** Идентификатор записи; генерируется сервером. */
  id: string;
  meetingTypeId: string;
  meetingTypeTitle: string;
  startsAt: utcDateTime;
  /** Момент окончания в UTC: startsAt плюс длительность типа встречи. */
  endsAt: utcDateTime;
  guestName: string;
}

model OwnerBooking extends BookingConfirmation {
  guestEmail: string;
  /** Тема встречи без краевых пробелов. Пустую тему пропускаем. */
  @maxLength(200)
  topic?: string;
}

model FieldError {
  field: string;
  message: string;
}

model ApiErrorBody {
  /** INVALID_REQUEST, MEETING_TYPE_EXISTS, MEETING_TYPE_NOT_FOUND или SLOT_UNAVAILABLE. */
  code: string;
  message: string;
  fieldErrors?: FieldError[];
}

model CreatedMeetingTypeResponse {
  @statusCode statusCode: 201;
  @body body: MeetingType;
}

model CreatedBookingResponse {
  @statusCode statusCode: 201;
  @body body: BookingConfirmation;
}

model BadRequestResponse {
  @statusCode statusCode: 400;
  @body body: ApiErrorBody;
}

model NotFoundResponse {
  @statusCode statusCode: 404;
  @body body: ApiErrorBody;
}

model ConflictResponse {
  @statusCode statusCode: 409;
  @body body: ApiErrorBody;
}

@route("/api/event-types")
interface MeetingTypes {
  @get
  @operationId("listMeetingTypes")
  list(): MeetingType[];

  @post
  @operationId("createMeetingType")
  create(@body input: CreateMeetingType): CreatedMeetingTypeResponse | BadRequestResponse | ConflictResponse;
}

@route("/api/event-types/{meetingTypeId}/slots")
interface AvailableSlots {
  /**
   * Возвращает только свободные старты. Даты from и to включительны,
   * диапазон не превышает 14 календарных дней в Europe/Moscow. В ответ попадают
   * старты внутри окна записи: сегодняшний день и следующие 13 дней по Europe/Moscow;
   * будни, 09:00–18:00, старт кратен 15 минутам и строго позже текущего момента,
   * встреча заканчивается не позже 18:00 и не пересекает существующие записи.
   */
  @get
  @operationId("listAvailableSlots")
  list(
    @path meetingTypeId: string,
    @query from: plainDate,
    @query to: plainDate,
  ): Slot[] | BadRequestResponse | NotFoundResponse;
}

@route("/api/bookings")
interface Bookings {
  /**
   * Записывает гостя на свободный старт. Сервер проверяет поля, существование типа встречи
   * и доступность слота по правилам listAvailableSlots: недоступный или пересекающийся
   * с существующей записью интервал даёт 409 SLOT_UNAVAILABLE; интервалы полуоткрытые,
   * примыкание разрешено. Проверка доступности и сохранение атомарны. Ответ не раскрывает
   * email гостя и чужие записи.
   */
  @post
  @operationId("createBooking")
  create(@body input: CreateBooking): CreatedBookingResponse | BadRequestResponse | NotFoundResponse | ConflictResponse;
}

@route("/api/owner/bookings")
interface OwnerBookings {
  /** Список предстоящих встреч единственного заранее заданного владельца. */
  @get
  @operationId("listOwnerBookings")
  list(): OwnerBooking[];
}
