package calendar

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxCreateBookingBody = 8 << 10
	maxTopicLength       = 200
)

// guestEmailPattern — базовая форма почтового адреса: текст, «@», домен с точкой, без пробелов.
var guestEmailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

// createBookingRequest — тело POST /api/bookings. Поля-указатели отличают отсутствующее поле от пустого.
type createBookingRequest struct {
	MeetingTypeID *string
	StartsAt      *string
	GuestName     *string
	GuestEmail    *string
	Topic         *string
}

/*
decodeCreateBookingRequest разбирает тело строго по контракту: не JSON, неизвестное
или отсутствующее обязательное поле дают errBodyOutsideContract.
*/
func decodeCreateBookingRequest(w http.ResponseWriter, r *http.Request) (createBookingRequest, error) {
	request := createBookingRequest{Topic: new(string)}
	if err := decodeStrict(w, r, maxCreateBookingBody, map[string]any{
		"meetingTypeId": &request.MeetingTypeID,
		"startsAt":      &request.StartsAt,
		"guestName":     &request.GuestName,
		"guestEmail":    &request.GuestEmail,
		"topic":         &request.Topic,
	}); err != nil {
		return request, err
	}
	if request.MeetingTypeID == nil || request.StartsAt == nil || request.GuestName == nil || request.GuestEmail == nil || request.Topic == nil {
		return request, errBodyOutsideContract
	}
	return request, nil
}

/*
validate проверяет поля запроса и возвращает запись с обрезанными краевыми пробелами и меткой старта в UTC
(без названия типа встречи, окончания и идентификатора — их добавит обработчик и хранилище)
вместе с ошибками — по одной на каждое неверное поле, в порядке контракта.
*/
func (request createBookingRequest) validate() (Booking, []fieldError) {
	booking := Booking{
		MeetingTypeID: strings.TrimSpace(*request.MeetingTypeID),
		GuestName:     strings.TrimSpace(*request.GuestName),
		GuestEmail:    strings.TrimSpace(*request.GuestEmail),
		Topic:         strings.TrimSpace(*request.Topic),
	}
	var fieldErrors []fieldError

	if booking.MeetingTypeID == "" {
		fieldErrors = append(fieldErrors, fieldError{"meetingTypeId", "Тип встречи обязателен"})
	}
	if startsAt, err := time.Parse(time.RFC3339, strings.TrimSpace(*request.StartsAt)); err != nil {
		fieldErrors = append(fieldErrors, fieldError{"startsAt", "Ожидается метка времени RFC 3339, например 2026-01-16T07:00:00Z"})
	} else {
		booking.StartsAt = startsAt.UTC()
	}
	if booking.GuestName == "" {
		fieldErrors = append(fieldErrors, fieldError{"guestName", "Имя обязательно"})
	}
	if booking.GuestEmail == "" {
		fieldErrors = append(fieldErrors, fieldError{"guestEmail", "Email обязателен"})
	} else if !guestEmailPattern.MatchString(booking.GuestEmail) {
		fieldErrors = append(fieldErrors, fieldError{"guestEmail", "Email должен выглядеть как адрес: текст, «@» и домен с точкой, без пробелов"})
	}
	if utf8.RuneCountInString(booking.Topic) > maxTopicLength {
		fieldErrors = append(fieldErrors, fieldError{"topic", fmt.Sprintf("Тема встречи не должна превышать %d символов", maxTopicLength)})
	}

	return booking, fieldErrors
}

// bookingConfirmation повторяет модель BookingConfirmation контракта: без email гостя и без чужих записей.
type bookingConfirmation struct {
	ID               string    `json:"id"`
	MeetingTypeID    string    `json:"meetingTypeId"`
	MeetingTypeTitle string    `json:"meetingTypeTitle"`
	StartsAt         time.Time `json:"startsAt"`
	EndsAt           time.Time `json:"endsAt"`
	GuestName        string    `json:"guestName"`
}

func handleCreateBooking(w http.ResponseWriter, r *http.Request, store *Store, now func() time.Time) {
	request, err := decodeCreateBookingRequest(w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST",
			"Тело запроса не соответствует контракту: ожидается JSON с полями meetingTypeId, startsAt, guestName, guestEmail и необязательной строкой topic", nil)
		return
	}
	booking, fieldErrors := request.validate()
	if len(fieldErrors) > 0 {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Запись заполнена неверно", fieldErrors)
		return
	}

	// Сначала неизвестный тип встречи, затем недоступное время.
	meetingType, found := store.MeetingType(booking.MeetingTypeID)
	if !found {
		writeError(w, http.StatusNotFound, "MEETING_TYPE_NOT_FOUND",
			fmt.Sprintf("Тип встречи с идентификатором «%s» не найден", booking.MeetingTypeID), nil)
		return
	}
	duration, fits := meetingType.slotDuration()
	if !fits {
		writeSlotUnavailable(w)
		return
	}
	booking.MeetingTypeTitle = meetingType.Title
	booking.EndsAt = booking.StartsAt.Add(duration)

	// Хранилище проверяет доступность интервала и сохраняет запись атомарно; единственная ошибка — ErrSlotUnavailable.
	stored, err := store.AddBooking(booking, now())
	if errors.Is(err, ErrSlotUnavailable) {
		writeSlotUnavailable(w)
		return
	}
	writeJSON(w, http.StatusCreated, bookingConfirmation{
		ID:               stored.ID,
		MeetingTypeID:    stored.MeetingTypeID,
		MeetingTypeTitle: stored.MeetingTypeTitle,
		StartsAt:         stored.StartsAt,
		EndsAt:           stored.EndsAt,
		GuestName:        stored.GuestName,
	})
}

func writeSlotUnavailable(w http.ResponseWriter) {
	writeError(w, http.StatusConflict, "SLOT_UNAVAILABLE", "Выбранное время недоступно для записи. Выберите другое время.", nil)
}
