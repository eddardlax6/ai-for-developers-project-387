package calendar

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func post(t *testing.T, handler http.Handler, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
	return response
}

func TestCreateMeetingTypeReturnsCreatedType(t *testing.T) {
	handler := catalogWith(t, consultation)

	response := post(t, handler, "/api/event-types",
		`{"id":"intro","title":"Знакомство","description":"Обсудим задачу","durationMinutes":30}`)
	if response.Code != http.StatusCreated || response.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected response: %d %s %v", response.Code, response.Body.String(), response.Header())
	}

	var body meetingTypeBody
	decodeJSON(t, response, &body)
	intro := meetingTypeBody{ID: "intro", Title: "Знакомство", Description: "Обсудим задачу", DurationMinutes: 30}
	if body != intro {
		t.Fatalf("unexpected response body:\n got %+v\nwant %+v", body, intro)
	}

	var catalog []meetingTypeBody
	decodeJSON(t, get(t, handler, "/api/event-types"), &catalog)
	if !slices.Equal(catalog, []meetingTypeBody{consultation, intro}) {
		t.Fatalf("created type is not in the catalog:\n got %+v\nwant %+v", catalog, []meetingTypeBody{consultation, intro})
	}
}

func TestCreateMeetingTypeTrimsTitleAndDescription(t *testing.T) {
	response := post(t, emptyCatalog(), "/api/event-types",
		`{"id":"intro","title":"  Знакомство\t\n","description":"\n\tОбсудим задачу  ","durationMinutes":30}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
	}

	var body meetingTypeBody
	decodeJSON(t, response, &body)
	want := meetingTypeBody{ID: "intro", Title: "Знакомство", Description: "Обсудим задачу", DurationMinutes: 30}
	if body != want {
		t.Fatalf("unexpected response body:\n got %+v\nwant %+v", body, want)
	}
}

// meetingTypeJSON собирает тело POST по контракту из готовых значений.
func meetingTypeJSON(id, title, description string, durationMinutes int) string {
	body, err := json.Marshal(meetingTypeBody{ID: id, Title: title, Description: description, DurationMinutes: durationMinutes})
	if err != nil {
		panic(err)
	}
	return string(body)
}

// apiErrorBody и fieldErrorBody повторяют модель ApiErrorBody контракта.
type apiErrorBody struct {
	Code        string           `json:"code"`
	Message     string           `json:"message"`
	FieldErrors []fieldErrorBody `json:"fieldErrors"`
}

type fieldErrorBody struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func decodeError(t *testing.T, response *httptest.ResponseRecorder) apiErrorBody {
	t.Helper()
	var body apiErrorBody
	decodeJSON(t, response, &body)
	if body.Code == "" || body.Message == "" {
		t.Fatalf("error body must have code and message: %s", response.Body.String())
	}
	for _, fieldError := range body.FieldErrors {
		if fieldError.Field == "" || fieldError.Message == "" {
			t.Fatalf("field error must have field and message: %s", response.Body.String())
		}
	}
	return body
}

func errorFields(body apiErrorBody) []string {
	fields := make([]string, 0, len(body.FieldErrors))
	for _, fieldError := range body.FieldErrors {
		fields = append(fields, fieldError.Field)
	}
	return fields
}

func TestCreateMeetingTypeRejectsInvalidFields(t *testing.T) {
	cases := []struct {
		name       string
		body       string
		wantFields []string
	}{
		{"empty id", meetingTypeJSON("", "Знакомство", "Обсудим задачу", 30), []string{"id"}},
		{"id with cyrillic letters", meetingTypeJSON("знакомство", "Знакомство", "Обсудим задачу", 30), []string{"id"}},
		{"id starting with hyphen", meetingTypeJSON("-intro", "Знакомство", "Обсудим задачу", 30), []string{"id"}},
		{"id with a dot", meetingTypeJSON("intro.1", "Знакомство", "Обсудим задачу", 30), []string{"id"}},
		{"id with a slash", meetingTypeJSON("intro/1", "Знакомство", "Обсудим задачу", 30), []string{"id"}},
		{"id with a space", meetingTypeJSON("intro 1", "Знакомство", "Обсудим задачу", 30), []string{"id"}},
		{"id with a question mark", meetingTypeJSON("intro?1", "Знакомство", "Обсудим задачу", 30), []string{"id"}},
		{"id longer than 64 characters", meetingTypeJSON(strings.Repeat("a", 65), "Знакомство", "Обсудим задачу", 30), []string{"id"}},
		{"empty title", meetingTypeJSON("intro", "", "Обсудим задачу", 30), []string{"title"}},
		{"whitespace-only title", meetingTypeJSON("intro", " \t\n ", "Обсудим задачу", 30), []string{"title"}},
		{"empty description", meetingTypeJSON("intro", "Знакомство", "", 30), []string{"description"}},
		{"whitespace-only description", meetingTypeJSON("intro", "Знакомство", " \t\n ", 30), []string{"description"}},
		{"zero duration", meetingTypeJSON("intro", "Знакомство", "Обсудим задачу", 0), []string{"durationMinutes"}},
		{"negative duration", meetingTypeJSON("intro", "Знакомство", "Обсудим задачу", -5), []string{"durationMinutes"}},
		{"several invalid fields are reported together", meetingTypeJSON("", "", "", 0), []string{"id", "title", "description", "durationMinutes"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			handler := emptyCatalog()

			response := post(t, handler, "/api/event-types", tc.body)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
			}
			body := decodeError(t, response)
			if body.Code != "INVALID_REQUEST" {
				t.Fatalf("unexpected error code: %s", body.Code)
			}
			if fields := errorFields(body); !slices.Equal(fields, tc.wantFields) {
				t.Fatalf("unexpected fields with errors:\n got %v\nwant %v", fields, tc.wantFields)
			}
			if catalog := get(t, handler, "/api/event-types"); strings.TrimSpace(catalog.Body.String()) != "[]" {
				t.Fatalf("invalid type must not be stored: %s", catalog.Body.String())
			}
		})
	}
}

/*
Ограничений длины и верхней границы длительности нет — спецификация требует только обязательности
и положительного целого; защита от чрезмерных тел остаётся лимитом размера запроса.
*/
func TestCreateMeetingTypeAcceptsLongTextsAndAnyPositiveDuration(t *testing.T) {
	cases := []struct {
		name string
		body string
		want meetingTypeBody
	}{
		{"id of 64 characters with letters, digits, hyphen and underscore",
			meetingTypeJSON("intro_2024-"+strings.Repeat("a", 53), "Знакомство", "Обсудим задачу", 30),
			meetingTypeBody{ID: "intro_2024-" + strings.Repeat("a", 53), Title: "Знакомство", Description: "Обсудим задачу", DurationMinutes: 30}},
		{"title of 5000 characters",
			meetingTypeJSON("intro", strings.Repeat("я", 5000), "Обсудим задачу", 30),
			meetingTypeBody{ID: "intro", Title: strings.Repeat("я", 5000), Description: "Обсудим задачу", DurationMinutes: 30}},
		{"description of 10 000 characters",
			meetingTypeJSON("intro", "Знакомство", strings.Repeat("я", 10_000), 30),
			meetingTypeBody{ID: "intro", Title: "Знакомство", Description: strings.Repeat("я", 10_000), DurationMinutes: 30}},
		{"duration of one minute",
			meetingTypeJSON("intro", "Знакомство", "Обсудим задачу", 1),
			meetingTypeBody{ID: "intro", Title: "Знакомство", Description: "Обсудим задачу", DurationMinutes: 1}},
		{"duration of a working day",
			meetingTypeJSON("intro", "Знакомство", "Обсудим задачу", 540),
			meetingTypeBody{ID: "intro", Title: "Знакомство", Description: "Обсудим задачу", DurationMinutes: 540}},
		{"duration longer than a working day",
			meetingTypeJSON("intro", "Знакомство", "Обсудим задачу", 541),
			meetingTypeBody{ID: "intro", Title: "Знакомство", Description: "Обсудим задачу", DurationMinutes: 541}},
		{"duration of the whole int32 range",
			meetingTypeJSON("intro", "Знакомство", "Обсудим задачу", 2147483647),
			meetingTypeBody{ID: "intro", Title: "Знакомство", Description: "Обсудим задачу", DurationMinutes: 2147483647}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			response := post(t, emptyCatalog(), "/api/event-types", tc.body)
			if response.Code != http.StatusCreated {
				t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
			}
			var body meetingTypeBody
			decodeJSON(t, response, &body)
			if body != tc.want {
				t.Fatalf("unexpected response body:\n got %+v\nwant %+v", body, tc.want)
			}
		})
	}
}

func TestCreateMeetingTypeRejectsBodyOutsideContract(t *testing.T) {
	valid := `{"id":"intro","title":"Знакомство","description":"Обсудим задачу","durationMinutes":30}`
	cases := []struct {
		name string
		body string
	}{
		{"not JSON", `not json`},
		{"empty body", ``},
		{"JSON array", `[]`},
		{"wrong field case", `{"ID":"intro","title":"Знакомство","description":"Обсудим задачу","durationMinutes":30}`},
		{"unknown field", `{"id":"intro","title":"Знакомство","description":"Обсудим задачу","durationMinutes":30,"color":"red"}`},
		{"missing id", `{"title":"Знакомство","description":"Обсудим задачу","durationMinutes":30}`},
		{"missing title", `{"id":"intro","description":"Обсудим задачу","durationMinutes":30}`},
		{"missing description", `{"id":"intro","title":"Знакомство","durationMinutes":30}`},
		{"missing durationMinutes", `{"id":"intro","title":"Знакомство","description":"Обсудим задачу"}`},
		{"null title", `{"id":"intro","title":null,"description":"Обсудим задачу","durationMinutes":30}`},
		{"fractional duration", `{"id":"intro","title":"Знакомство","description":"Обсудим задачу","durationMinutes":30.5}`},
		{"duration as string", `{"id":"intro","title":"Знакомство","description":"Обсудим задачу","durationMinutes":"30"}`},
		{"duration in exponent notation", `{"id":"intro","title":"Знакомство","description":"Обсудим задачу","durationMinutes":3e1}`},
		{"duration beyond int32 declared by the contract", `{"id":"intro","title":"Знакомство","description":"Обсудим задачу","durationMinutes":2147483648}`},
		{"title as number", `{"id":"intro","title":1,"description":"Обсудим задачу","durationMinutes":30}`},
		{"two JSON objects", valid + valid},
		{"body larger than the limit", `{"id":"intro","title":"Знакомство","description":"` + strings.Repeat("a", 70<<10) + `","durationMinutes":30}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			handler := emptyCatalog()

			response := post(t, handler, "/api/event-types", tc.body)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
			}
			body := decodeError(t, response)
			if body.Code != "INVALID_REQUEST" {
				t.Fatalf("unexpected error code: %s", body.Code)
			}
			if len(body.FieldErrors) != 0 {
				t.Fatalf("a body outside the contract must not produce field errors: %+v", body.FieldErrors)
			}
			if catalog := get(t, handler, "/api/event-types"); strings.TrimSpace(catalog.Body.String()) != "[]" {
				t.Fatalf("invalid type must not be stored: %s", catalog.Body.String())
			}
		})
	}
}

func TestCreateMeetingTypeRejectsDuplicateId(t *testing.T) {
	handler := catalogWith(t, consultation, express)

	response := post(t, handler, "/api/event-types", meetingTypeJSON("express", "Ещё одна экспресс-встреча", "Короткий разговор", 15))
	if response.Code != http.StatusConflict {
		t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
	}
	body := decodeError(t, response)
	if body.Code != "MEETING_TYPE_EXISTS" || len(body.FieldErrors) != 0 {
		t.Fatalf("unexpected error body: %+v", body)
	}
	if !strings.Contains(body.Message, "express") {
		t.Fatalf("error message must name the duplicate id: %q", body.Message)
	}

	var catalog []meetingTypeBody
	decodeJSON(t, get(t, handler, "/api/event-types"), &catalog)
	if !slices.Equal(catalog, []meetingTypeBody{consultation, express}) {
		t.Fatalf("duplicate must not change the catalog:\n got %+v\nwant %+v", catalog, []meetingTypeBody{consultation, express})
	}
}

func TestCreateMeetingTypeReportsFieldErrorsBeforeDuplicateId(t *testing.T) {
	handler := catalogWith(t, consultation, express)

	response := post(t, handler, "/api/event-types", meetingTypeJSON("express", "", "Обсудим задачу", 30))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
	}
	body := decodeError(t, response)
	if body.Code != "INVALID_REQUEST" || !slices.Equal(errorFields(body), []string{"title"}) {
		t.Fatalf("unexpected error body: %+v", body)
	}
}
