package calendar

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

/*
ownerBookingBody повторяет модель OwnerBooking контракта, не опираясь на типы сервера.
Модель содержит guestEmail: декодирование запрещает неизвестные поля, поэтому лишнее поле будет замечено.
*/
type ownerBookingBody struct {
	ID               string `json:"id"`
	MeetingTypeID    string `json:"meetingTypeId"`
	MeetingTypeTitle string `json:"meetingTypeTitle"`
	StartsAt         string `json:"startsAt"`
	EndsAt           string `json:"endsAt"`
	GuestName        string `json:"guestName"`
	GuestEmail       string `json:"guestEmail"`
	Topic            string `json:"topic"`
}

// listOwnerBookings запрашивает список предстоящих встреч владельца.
func listOwnerBookings(t *testing.T, handler http.Handler) *httptest.ResponseRecorder {
	t.Helper()
	return get(t, handler, "/api/owner/bookings")
}

// decodeOwnerBookings требует 200 и тело строго по контракту; пустой список — [].
func decodeOwnerBookings(t *testing.T, response *httptest.ResponseRecorder) []ownerBookingBody {
	t.Helper()
	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected response: %d %s %v", response.Code, response.Body.String(), response.Header())
	}
	var body []ownerBookingBody
	decodeJSON(t, response, &body)
	if len(body) == 0 && strings.TrimSpace(response.Body.String()) != "[]" {
		t.Fatalf("expected empty JSON array, got %q", response.Body.String())
	}
	return body
}

func TestListOwnerBookingsReturnsEmptyArrayWhenStoreHasNoBookings(t *testing.T) {
	response := listOwnerBookings(t, catalogWith(t, consultation, express))

	// Строковая проверка отличает пустой массив [] от null.
	if body := strings.TrimSpace(response.Body.String()); response.Code != http.StatusOK || body != "[]" {
		t.Fatalf("expected empty JSON array, got %d %q", response.Code, body)
	}
}

func TestListOwnerBookingsReturnsBookingsOfEveryTypeSortedByStart(t *testing.T) {
	handler := catalogWith(t, consultation, intro)

	/*
		Записи создаются не в хронологическом порядке: сначала вторник 20 января, затем пятница 16 января.
		Идентификаторы генерирует сервер — берём их из подтверждений.
	*/
	boris := decodeConfirmation(t, createBooking(t, handler, bookingJSON("consultation", "2026-01-20T09:00:00Z", "Борис", "boris@example.com")))
	anna := decodeConfirmation(t, createBooking(t, handler, bookingJSON("consultation", "2026-01-16T07:00:00Z", "Анна", "anna@example.com")))
	vera := decodeConfirmation(t, createBooking(t, handler, bookingJSON("intro", "2026-01-16T08:00:00Z", "Вера", "vera@example.com")))

	got := decodeOwnerBookings(t, listOwnerBookings(t, handler))
	want := []ownerBookingBody{
		{ID: anna.ID, MeetingTypeID: "consultation", MeetingTypeTitle: "Консультация", StartsAt: "2026-01-16T07:00:00Z", EndsAt: "2026-01-16T08:00:00Z", GuestName: "Анна", GuestEmail: "anna@example.com"},
		{ID: vera.ID, MeetingTypeID: "intro", MeetingTypeTitle: "Знакомство", StartsAt: "2026-01-16T08:00:00Z", EndsAt: "2026-01-16T08:30:00Z", GuestName: "Вера", GuestEmail: "vera@example.com"},
		{ID: boris.ID, MeetingTypeID: "consultation", MeetingTypeTitle: "Консультация", StartsAt: "2026-01-20T09:00:00Z", EndsAt: "2026-01-20T10:00:00Z", GuestName: "Борис", GuestEmail: "boris@example.com"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("unexpected owner bookings:\n got %+v\nwant %+v", got, want)
	}
}

// settableClock возвращает внедряемые часы, которые тест передвигает присваиванием *now.
func settableClock(now *time.Time) func() time.Time {
	return func() time.Time { return *now }
}

func TestListOwnerBookingsExcludesEndedMeetings(t *testing.T) {
	// Записи создаются 15 января в 09:30; затем часы идут вперёд — до начала встреч, во время и после окончания.
	now := fixedNow
	handler := NewHandler(NewStore(), settableClock(&now))
	createMeetingTypes(t, handler, consultation, intro)
	// Анна — «Консультация» с 10:00 до 11:00 по Москве; Борис — «Знакомство» с 11:00 до 11:30.
	anna := decodeConfirmation(t, createBooking(t, handler, bookingJSON("consultation", "2026-01-16T07:00:00Z", "Анна", "anna@example.com")))
	boris := decodeConfirmation(t, createBooking(t, handler, bookingJSON("intro", "2026-01-16T08:00:00Z", "Борис", "boris@example.com")))

	cases := []struct {
		name string
		now  string
		want []string
	}{
		{"the day before", "2026-01-15T18:00:00+03:00", []string{anna.ID, boris.ID}},
		{"before both meetings", "2026-01-16T09:00:00+03:00", []string{anna.ID, boris.ID}},
		{"while the first meeting is running", "2026-01-16T10:30:00+03:00", []string{anna.ID, boris.ID}},
		{"when the first meeting has just ended", "2026-01-16T11:00:00+03:00", []string{boris.ID}},
		{"while the second meeting is running", "2026-01-16T11:10:00+03:00", []string{boris.ID}},
		{"when the second meeting has just ended", "2026-01-16T11:30:00+03:00", []string{}},
		{"the next day", "2026-01-17T09:00:00+03:00", []string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			now = parseTime(t, tc.now)
			got := decodeOwnerBookings(t, listOwnerBookings(t, handler))
			ids := make([]string, 0, len(got))
			for _, booking := range got {
				ids = append(ids, booking.ID)
			}
			if !slices.Equal(ids, tc.want) {
				t.Fatalf("unexpected bookings at %s:\n got %v\nwant %v", tc.now, ids, tc.want)
			}
		})
	}
}

func TestGuestResponsesDoNotRevealGuestEmailOrOtherBookings(t *testing.T) {
	handler := catalogWith(t, consultation, intro)

	// Анна записана первой: её email, имя и идентификатор записи не должны появляться ни в одном гостевом ответе.
	annaResponse := createBooking(t, handler, bookingJSON("consultation", "2026-01-16T07:00:00Z", "Анна", "anna@example.com"))
	anna := decodeConfirmation(t, annaResponse)
	borisResponse := createBooking(t, handler, bookingJSON("intro", "2026-01-16T08:00:00Z", "Борис", "boris@example.com"))
	boris := decodeConfirmation(t, borisResponse)

	// Подтверждение Бориса не раскрывает ни его собственный email, ни запись Анны.
	for _, secret := range []string{"boris@example.com", "anna@example.com", "Анна"} {
		if strings.Contains(borisResponse.Body.String(), secret) {
			t.Fatalf("confirmation reveals %q: %s", secret, borisResponse.Body.String())
		}
	}
	for _, value := range jsonStrings(t, borisResponse.Body.String()) {
		if value == anna.ID {
			t.Fatalf("confirmation reveals Anna's booking id %q: %s", value, borisResponse.Body.String())
		}
	}

	/*
		Каталог и свободные слоты — гостевые операции; в них нет почты, имён и идентификаторов записей.
		Идентификаторы записей — короткие числа, поэтому их ищем среди строк документа, а не подстрокой:
		«1» содержится в любой метке времени.
	*/
	responses := map[string]*httptest.ResponseRecorder{
		"catalog": get(t, handler, "/api/event-types"),
		"slots":   listSlots(t, handler, "consultation", "2026-01-16", "2026-01-16"),
		"health":  get(t, handler, "/api/health"),
	}
	for name, response := range responses {
		body := response.Body.String()
		for _, secret := range []string{"boris@example.com", "anna@example.com", "Борис", "Анна"} {
			if strings.Contains(body, secret) {
				t.Fatalf("%s reveals %q: %s", name, secret, body)
			}
		}
		for _, value := range jsonStrings(t, body) {
			if value == anna.ID || value == boris.ID {
				t.Fatalf("%s reveals booking id %q: %s", name, value, body)
			}
		}
	}

	// Сами записи при этом существуют и видны владельцу — со всеми контактными данными.
	got := decodeOwnerBookings(t, listOwnerBookings(t, handler))
	if len(got) != 2 || got[0].GuestEmail != "anna@example.com" || got[1].GuestEmail != "boris@example.com" {
		t.Fatalf("owner must see guest emails:\n got %+v", got)
	}
}

func TestBookingTopicIsOnlyVisibleToOwner(t *testing.T) {
	handler := catalogWith(t, consultation)
	body := strings.TrimSuffix(bookingJSON("consultation", "2026-01-16T07:00:00Z", "Анна", "anna@example.com"), "}")
	topic := strings.Repeat("💬", 200)
	confirmed := decodeConfirmation(t, createBooking(t, handler, body+`,"topic":"  `+topic+`  "}`))
	assertSlotUnavailable(t, createBooking(t, handler, body+`,"topic":"Другая тема"}`))
	got := decodeOwnerBookings(t, listOwnerBookings(t, handler))
	if len(got) != 1 || got[0].ID != confirmed.ID || got[0].Topic != topic {
		t.Fatalf("unexpected owner bookings: %+v", got)
	}
}

func TestEmptyTopicIsOmittedFromOwnerBookings(t *testing.T) {
	for _, value := range []string{"", "   "} {
		handler := catalogWith(t, consultation)
		body := strings.TrimSuffix(bookingJSON("consultation", "2026-01-16T07:00:00Z", "Анна", "anna@example.com"), "}")
		decodeConfirmation(t, createBooking(t, handler, body+`,"topic":"`+value+`"}`))
		response := listOwnerBookings(t, handler)
		if strings.Contains(response.Body.String(), `"topic"`) || len(decodeOwnerBookings(t, response)) != 1 {
			t.Fatalf("unexpected owner bookings: %s", response.Body.String())
		}
	}
}
