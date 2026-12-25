package calendar

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

// slotBody повторяет модель Slot контракта, не опираясь на типы сервера.
type slotBody struct {
	StartsAt string `json:"startsAt"`
	EndsAt   string `json:"endsAt"`
}

// listSlots запрашивает слоты типа встречи за включительный диапазон дат.
func listSlots(t *testing.T, handler http.Handler, meetingTypeID, from, to string) *httptest.ResponseRecorder {
	t.Helper()
	return get(t, handler, "/api/event-types/"+meetingTypeID+"/slots?from="+from+"&to="+to)
}

func decodeSlots(t *testing.T, response *httptest.ResponseRecorder) []slotBody {
	t.Helper()
	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected response: %d %s %v", response.Code, response.Body.String(), response.Header())
	}
	var slots []slotBody
	decodeJSON(t, response, &slots)
	for _, slot := range slots {
		if slot.StartsAt == "" || slot.EndsAt == "" {
			t.Fatalf("slot must have startsAt and endsAt: %s", response.Body.String())
		}
	}
	return slots
}

func parseTime(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatalf("expected RFC 3339 timestamp, got %q", value)
	}
	return parsed
}

/*
assertSlotGrid проверяет, что слоты идут по возрастанию по сетке 15 минут, каждый длится duration
и лежит в рабочие часы буднего дня по Москве (метки в ответе — в UTC).
*/
func assertSlotGrid(t *testing.T, slots []slotBody, duration time.Duration) {
	t.Helper()
	moscow, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		t.Fatal(err)
	}
	for i, slot := range slots {
		start := parseTime(t, slot.StartsAt)
		end := parseTime(t, slot.EndsAt)
		if end.Sub(start) != duration {
			t.Fatalf("slot %d must last %v: %+v", i, duration, slot)
		}
		local := start.In(moscow)
		localEnd := end.In(moscow)
		if local.Hour() < 9 || local.Minute()%15 != 0 || localEnd.Hour() > 18 || (localEnd.Hour() == 18 && localEnd.Minute() > 0) {
			t.Fatalf("slot %d lies outside working hours or off the 15-minute grid: %+v", i, slot)
		}
		if local.Weekday() == time.Saturday || local.Weekday() == time.Sunday {
			t.Fatalf("slot %d falls on a weekend: %+v", i, slot)
		}
		if i > 0 {
			gap := start.Sub(parseTime(t, slots[i-1].StartsAt))
			if gap <= 0 || gap%(15*time.Minute) != 0 {
				t.Fatalf("slot %d is not after the previous one on the 15-minute grid: %+v", i, slot)
			}
		}
	}
}

func TestListAvailableSlotsReturnsWholeWorkingDay(t *testing.T) {
	handler := catalogWith(t, consultation)

	// Пятница, 16 января 2026 года — целый рабочий день для «Консультации» (60 минут).
	got := decodeSlots(t, listSlots(t, handler, "consultation", "2026-01-16", "2026-01-16"))

	// 09:00, 09:15, …, 17:00 — 33 старта, последний заканчивается ровно в 18:00.
	if len(got) != 33 {
		t.Fatalf("unexpected number of slots: %d", len(got))
	}
	wantEdges := []slotBody{
		{StartsAt: "2026-01-16T06:00:00Z", EndsAt: "2026-01-16T07:00:00Z"},
		{StartsAt: "2026-01-16T06:15:00Z", EndsAt: "2026-01-16T07:15:00Z"},
		{StartsAt: "2026-01-16T13:45:00Z", EndsAt: "2026-01-16T14:45:00Z"},
		{StartsAt: "2026-01-16T14:00:00Z", EndsAt: "2026-01-16T15:00:00Z"},
	}
	gotEdges := []slotBody{got[0], got[1], got[len(got)-2], got[len(got)-1]}
	if !slices.Equal(gotEdges, wantEdges) {
		t.Fatalf("unexpected first and last slots:\n got %+v\nwant %+v", gotEdges, wantEdges)
	}
	assertSlotGrid(t, got, 60*time.Minute)
}

func TestListAvailableSlotsEndsLastSlotAtSixPmForAnyDuration(t *testing.T) {
	fortyFiveMinutes := meetingTypeBody{ID: "intro", Title: "Знакомство", Description: "Обсудим задачу", DurationMinutes: 45}
	handler := catalogWith(t, fortyFiveMinutes)

	// Длительность слота равна длительности типа; последний старт для 45 минут — 17:15, окончание ровно в 18:00.
	got := decodeSlots(t, listSlots(t, handler, "intro", "2026-01-16", "2026-01-16"))
	if len(got) != 34 {
		t.Fatalf("unexpected number of slots: %d", len(got))
	}
	wantEdges := []slotBody{
		{StartsAt: "2026-01-16T06:00:00Z", EndsAt: "2026-01-16T06:45:00Z"},
		{StartsAt: "2026-01-16T14:15:00Z", EndsAt: "2026-01-16T15:00:00Z"},
	}
	if gotEdges := []slotBody{got[0], got[len(got)-1]}; !slices.Equal(gotEdges, wantEdges) {
		t.Fatalf("unexpected first and last slots:\n got %+v\nwant %+v", gotEdges, wantEdges)
	}
	assertSlotGrid(t, got, 45*time.Minute)
}

func TestListAvailableSlotsExcludesStartsUpToNow(t *testing.T) {
	handler := catalogWith(t, consultation)

	// Сегодня четверг 15 января, сейчас 09:30: старты 09:00, 09:15 и 09:30 уже недоступны, первый — 09:45.
	got := decodeSlots(t, listSlots(t, handler, "consultation", "2026-01-15", "2026-01-15"))
	if len(got) != 30 {
		t.Fatalf("unexpected number of slots: %d", len(got))
	}
	want := slotBody{StartsAt: "2026-01-15T06:45:00Z", EndsAt: "2026-01-15T07:45:00Z"}
	if got[0] != want {
		t.Fatalf("unexpected first slot of today:\n got %+v\nwant %+v", got[0], want)
	}
	assertSlotGrid(t, got, 60*time.Minute)
}

func TestListAvailableSlotsReturnsNoSlotsOutsideBookingWindow(t *testing.T) {
	handler := catalogWith(t, consultation)

	// Окно записи — 15–28 января: вчерашний день и день через 14 дней не дают слотов.
	for _, day := range []string{"2026-01-14", "2026-01-29"} {
		response := listSlots(t, handler, "consultation", day, day)
		if response.Code != http.StatusOK {
			t.Fatalf("%s: unexpected response: %d %s", day, response.Code, response.Body.String())
		}
		// Строковая проверка отличает пустой массив [] от null.
		if body := strings.TrimSpace(response.Body.String()); body != "[]" {
			t.Fatalf("%s: expected empty JSON array, got %q", day, body)
		}
	}
}

func TestListAvailableSlotsKeepsOnlyDaysInsideBookingWindow(t *testing.T) {
	handler := catalogWith(t, consultation)

	// Диапазон 10–23 января: слоты начинаются с сегодняшних 09:45, дни 10–14 отрезаны окном.
	got := decodeSlots(t, listSlots(t, handler, "consultation", "2026-01-10", "2026-01-23"))
	// 30 сегодняшних + 6 полных будней (16, 19, 20, 21, 22, 23 января) по 33.
	if len(got) != 228 || got[0].StartsAt != "2026-01-15T06:45:00Z" {
		t.Fatalf("unexpected slots for a range starting before the window: %d slots, first %+v", len(got), got[0])
	}

	// Диапазон 20 января – 2 февраля: последний слот — 28 января, дни 29 января – 2 февраля отрезаны окном.
	got = decodeSlots(t, listSlots(t, handler, "consultation", "2026-01-20", "2026-02-02"))
	// 7 полных будней (20, 21, 22, 23, 26, 27, 28 января) по 33.
	if len(got) != 231 || got[len(got)-1].StartsAt != "2026-01-28T14:00:00Z" {
		t.Fatalf("unexpected slots for a range ending after the window: %d slots, last %+v", len(got), got[len(got)-1])
	}
}

func TestListAvailableSlotsSkipsWeekendsAndSortsByStart(t *testing.T) {
	handler := catalogWith(t, consultation)

	// Пятница 16 января и понедельник 19 января: между ними выходные, слоты идут по возрастанию.
	got := decodeSlots(t, listSlots(t, handler, "consultation", "2026-01-16", "2026-01-19"))
	if len(got) != 66 {
		t.Fatalf("unexpected number of slots: %d", len(got))
	}
	wantBoundaries := []slotBody{
		{StartsAt: "2026-01-16T14:00:00Z", EndsAt: "2026-01-16T15:00:00Z"}, // пятница, 17:00
		{StartsAt: "2026-01-19T06:00:00Z", EndsAt: "2026-01-19T07:00:00Z"}, // понедельник, 09:00
	}
	if gotBoundaries := []slotBody{got[32], got[33]}; !slices.Equal(gotBoundaries, wantBoundaries) {
		t.Fatalf("unexpected slots around the weekend:\n got %+v\nwant %+v", gotBoundaries, wantBoundaries)
	}
	assertSlotGrid(t, got, 60*time.Minute)

	// Одни только выходные — суббота 17 и воскресенье 18 января — дают пустой массив.
	response := listSlots(t, handler, "consultation", "2026-01-17", "2026-01-18")
	if body := strings.TrimSpace(response.Body.String()); response.Code != http.StatusOK || body != "[]" {
		t.Fatalf("weekend must give an empty array: %d %s", response.Code, body)
	}
}

func TestListAvailableSlotsCoversWholeBookingWindow(t *testing.T) {
	handler := catalogWith(t, consultation)

	// Окно записи целиком, 15–28 января: 30 сегодняшних слотов и 9 полных будней по 33.
	got := decodeSlots(t, listSlots(t, handler, "consultation", "2026-01-15", "2026-01-28"))
	if len(got) != 327 {
		t.Fatalf("unexpected number of slots: %d", len(got))
	}
	if got[0].StartsAt != "2026-01-15T06:45:00Z" || got[len(got)-1].StartsAt != "2026-01-28T14:00:00Z" {
		t.Fatalf("unexpected window boundaries: first %+v, last %+v", got[0], got[len(got)-1])
	}
	assertSlotGrid(t, got, 60*time.Minute)
}

func TestListAvailableSlotsRejectsInvalidDateRange(t *testing.T) {
	cases := []struct {
		name       string
		query      string
		wantFields []string
	}{
		{"missing from and to", "", []string{"from", "to"}},
		{"missing from", "to=2026-01-16", []string{"from"}},
		{"missing to", "from=2026-01-15", []string{"to"}},
		{"empty from", "from=&to=2026-01-16", []string{"from"}},
		{"from in DD.MM.YYYY", "from=16.01.2026&to=2026-01-16", []string{"from"}},
		{"to without zero padding", "from=2026-01-15&to=2026-1-6", []string{"to"}},
		{"from is not a calendar date", "from=2026-02-30&to=2026-03-01", []string{"from"}},
		{"to is a timestamp", "from=2026-01-15&to=2026-01-16T00:00:00Z", []string{"to"}},
		{"both dates invalid are reported together", "from=yesterday&to=tomorrow", []string{"from", "to"}},
		{"to before from", "from=2026-01-16&to=2026-01-15", []string{"to"}},
		{"range longer than 14 days", "from=2026-01-15&to=2026-01-29", []string{"to"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			response := get(t, emptyCatalog(), "/api/event-types/consultation/slots?"+tc.query)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
			}
			body := decodeError(t, response)
			if body.Code != "INVALID_REQUEST" || !slices.Equal(errorFields(body), tc.wantFields) {
				t.Fatalf("unexpected error body: %+v", body)
			}
		})
	}
}

func TestListAvailableSlotsReturnsNotFoundForUnknownMeetingType(t *testing.T) {
	response := listSlots(t, catalogWith(t, consultation), "unknown", "2026-01-16", "2026-01-16")

	if response.Code != http.StatusNotFound {
		t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
	}
	body := decodeError(t, response)
	if body.Code != "MEETING_TYPE_NOT_FOUND" || len(body.FieldErrors) != 0 || !strings.Contains(body.Message, "unknown") {
		t.Fatalf("unexpected error body: %+v", body)
	}
}

func TestListAvailableSlotsReportsInvalidDatesBeforeUnknownMeetingType(t *testing.T) {
	response := get(t, emptyCatalog(), "/api/event-types/unknown/slots?from=2026-01-16&to=2026-01-01")

	if response.Code != http.StatusBadRequest {
		t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
	}
	body := decodeError(t, response)
	if body.Code != "INVALID_REQUEST" || !slices.Equal(errorFields(body), []string{"to"}) {
		t.Fatalf("unexpected error body: %+v", body)
	}
}
