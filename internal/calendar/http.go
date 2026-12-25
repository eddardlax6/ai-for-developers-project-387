package calendar

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type health struct {
	Status string `json:"status"`
}

// fieldError и apiError повторяют модель ApiErrorBody контракта; массив fieldErrors необязателен.
type fieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type apiError struct {
	Code        string       `json:"code"`
	Message     string       `json:"message"`
	FieldErrors []fieldError `json:"fieldErrors,omitempty"`
}

// errBodyOutsideContract — тело запроса не разбирается как объявленная модель: ответ 400 без ошибок полей.
var errBodyOutsideContract = errors.New("request body does not match the contract")

func decodeStrict(w http.ResponseWriter, r *http.Request, limit int64, fields map[string]any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	token, err := decoder.Token()
	if err != nil || token != json.Delim('{') {
		return errBodyOutsideContract
	}
	for decoder.More() {
		key, err := decoder.Token()
		name, ok := key.(string)
		if err != nil || !ok || fields[name] == nil {
			return errBodyOutsideContract
		}
		if err := decoder.Decode(fields[name]); err != nil {
			return errBodyOutsideContract
		}
		delete(fields, name)
	}
	if token, err := decoder.Token(); err != nil || token != json.Delim('}') || len(fields) != 0 {
		return errBodyOutsideContract
	}
	if decoder.Decode(new(json.RawMessage)) != io.EOF {
		return errBodyOutsideContract
	}
	return nil
}

// NewHandler собирает маршруты API поверх хранилища; now — внедрённые часы для расчёта слотов.
func NewHandler(store *Store, now func() time.Time) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, health{Status: "ok"})
	})
	mux.HandleFunc("GET /api/event-types", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, store.MeetingTypes())
	})
	mux.HandleFunc("POST /api/event-types", func(w http.ResponseWriter, r *http.Request) {
		handleCreateMeetingType(w, r, store)
	})
	mux.HandleFunc("GET /api/event-types/{meetingTypeId}/slots", func(w http.ResponseWriter, r *http.Request) {
		handleListAvailableSlots(w, r, store, now)
	})
	mux.HandleFunc("POST /api/bookings", func(w http.ResponseWriter, r *http.Request) {
		handleCreateBooking(w, r, store, now)
	})
	mux.HandleFunc("GET /api/owner/bookings", func(w http.ResponseWriter, r *http.Request) {
		handleListOwnerBookings(w, r, store, now)
	})
	return mux
}

func handleCreateMeetingType(w http.ResponseWriter, r *http.Request, store *Store) {
	request, err := decodeCreateMeetingTypeRequest(w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST",
			"Тело запроса не соответствует контракту: ожидается JSON с полями id, title, description и durationMinutes", nil)
		return
	}
	meetingType, fieldErrors := request.validate()
	if len(fieldErrors) > 0 {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Тип встречи заполнен неверно", fieldErrors)
		return
	}
	// Хранилище возвращает единственную ошибку — ErrMeetingTypeExists.
	if err := store.AddMeetingType(meetingType); err != nil {
		writeError(w, http.StatusConflict, "MEETING_TYPE_EXISTS",
			fmt.Sprintf("Тип встречи с идентификатором «%s» уже существует", meetingType.ID), nil)
		return
	}
	writeJSON(w, http.StatusCreated, meetingType)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, code, message string, fieldErrors []fieldError) {
	writeJSON(w, status, apiError{Code: code, Message: message, FieldErrors: fieldErrors})
}
