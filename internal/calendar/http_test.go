package calendar

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

// meetingTypeBody повторяет модель MeetingType контракта, не опираясь на типы сервера.
type meetingTypeBody struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	Description     string `json:"description"`
	DurationMinutes int    `json:"durationMinutes"`
}

// fixedNow — «сейчас» для тестов: четверг, 15 января 2026 года, 09:30 по Москве.
var fixedNow = func() time.Time {
	now, err := time.Parse(time.RFC3339, "2026-01-15T09:30:00+03:00")
	if err != nil {
		panic(err)
	}
	return now
}()

// fixedClock возвращает внедряемые часы, которые всегда показывают fixedNow.
func fixedClock() func() time.Time {
	return func() time.Time { return fixedNow }
}

// Типы встреч, которые тесты создают через API: каталог сервера стартует пустым.
var (
	consultation = meetingTypeBody{ID: "consultation", Title: "Консультация", Description: "Разберём вопрос и наметим шаги", DurationMinutes: 60}
	express      = meetingTypeBody{ID: "express", Title: "Экспресс-встреча", Description: "Короткий разговор на 15 минут", DurationMinutes: 15}
	intro        = meetingTypeBody{ID: "intro", Title: "Знакомство", Description: "Обсудим задачу", DurationMinutes: 30}
)

// emptyCatalog собирает обработчик над пустым хранилищем с фиксированными часами.
func emptyCatalog() http.Handler {
	return NewHandler(NewStore(), fixedClock())
}

// createMeetingTypes создаёт типы встреч через POST /api/event-types — так же, как это делает владелец.
func createMeetingTypes(t *testing.T, handler http.Handler, types ...meetingTypeBody) {
	t.Helper()
	for _, meetingType := range types {
		body := meetingTypeJSON(meetingType.ID, meetingType.Title, meetingType.Description, meetingType.DurationMinutes)
		response := post(t, handler, "/api/event-types", body)
		if response.Code != http.StatusCreated {
			t.Fatalf("create meeting type %q: %d %s", meetingType.ID, response.Code, response.Body.String())
		}
	}
}

/*
catalogWith собирает обработчик над пустым хранилищем с фиксированными часами и заполняет его каталог типами:
сервер стартует с пустым каталогом, поэтому тесты не опираются на предзаполненные данные.
*/
func catalogWith(t *testing.T, types ...meetingTypeBody) http.Handler {
	t.Helper()
	handler := emptyCatalog()
	createMeetingTypes(t, handler, types...)
	return handler
}

func get(t *testing.T, handler http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
	return response
}

func decodeJSON(t *testing.T, response *httptest.ResponseRecorder, v any) {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(response.Body.Bytes()))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(v); err != nil {
		t.Fatalf("decode %s: %v", response.Body.String(), err)
	}
}

func TestHealth(t *testing.T) {
	response := get(t, emptyCatalog(), "/api/health")
	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected response: %d %v", response.Code, response.Header())
	}
	var body struct{ Status string }
	decodeJSON(t, response, &body)
	if body.Status != "ok" {
		t.Fatalf("unexpected response body: %s", response.Body.String())
	}
}

func TestListMeetingTypesReturnsCreatedTypesInOrder(t *testing.T) {
	handler := catalogWith(t, consultation, express)

	response := get(t, handler, "/api/event-types")
	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected response: %d %v", response.Code, response.Header())
	}

	var body []meetingTypeBody
	decodeJSON(t, response, &body)
	if !slices.Equal(body, []meetingTypeBody{consultation, express}) {
		t.Fatalf("unexpected catalog:\n got %+v\nwant %+v", body, []meetingTypeBody{consultation, express})
	}
}

func TestListMeetingTypesReturnsEmptyArrayWhenStoreIsEmpty(t *testing.T) {
	response := get(t, emptyCatalog(), "/api/event-types")

	if response.Code != http.StatusOK {
		t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
	}
	// Строковая проверка отличает пустой массив [] от null: декодирование спутало бы их.
	if body := strings.TrimSpace(response.Body.String()); body != "[]" {
		t.Fatalf("expected empty JSON array, got %q", body)
	}
}
