package calendar

import (
	"fmt"
	"net/http"
	"time"

	// В образе golang:alpine нет zoneinfo, а Europe/Moscow нужен и серверу, и его тестам.
	_ "time/tzdata"
)

/*
Окно записи и рабочее время считаются в Europe/Moscow. Окно включает текущий календарный день
и следующие 13 дней; рабочие дни — понедельник–пятница, рабочие часы — 09:00–18:00,
старт кратен 15 минутам, и встреча должна закончиться не позже 18:00.
*/
const (
	bookingWindowDays = 14
	maxSlotRangeDays  = 14
	workStartHour     = 9
	workEndHour       = 18
	slotStepMinutes   = 15
	slotStep          = slotStepMinutes * time.Minute
)

// moscow — календарный пояс сервиса: даты окна записи и рабочие часы считаются по нему.
var moscow = mustLoadLocation("Europe/Moscow")

func mustLoadLocation(name string) *time.Location {
	location, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return location
}

// Slot — свободный интервал встречи; метки в UTC, клиент показывает их в Europe/Moscow.
type Slot struct {
	StartsAt time.Time `json:"startsAt"`
	EndsAt   time.Time `json:"endsAt"`
}

// Interval — полуоткрытый интервал [Start, End).
type Interval struct {
	Start time.Time
	End   time.Time
}

// overlaps — правило пересечения из спецификации: startA < endB && startB < endA; примыкание не конфликт.
func (interval Interval) overlaps(other Interval) bool {
	return interval.Start.Before(other.End) && other.Start.Before(interval.End)
}

func handleListAvailableSlots(w http.ResponseWriter, r *http.Request, store *Store, now func() time.Time) {
	query := r.URL.Query()
	from, fromErr := parseDate(query.Get("from"))
	to, toErr := parseDate(query.Get("to"))

	// Сначала формат и диапазон дат, затем существование типа встречи.
	var fieldErrors []fieldError
	if fromErr != nil {
		fieldErrors = append(fieldErrors, fieldError{"from", "Ожидается дата в формате ГГГГ-ММ-ДД"})
	}
	if toErr != nil {
		fieldErrors = append(fieldErrors, fieldError{"to", "Ожидается дата в формате ГГГГ-ММ-ДД"})
	}
	if len(fieldErrors) == 0 {
		switch {
		case to.Before(from):
			fieldErrors = append(fieldErrors, fieldError{"to", "Дата «по» не может быть раньше даты «с»"})
		case to.After(from.AddDate(0, 0, maxSlotRangeDays-1)):
			fieldErrors = append(fieldErrors, fieldError{"to", fmt.Sprintf("Диапазон не может быть длиннее %d календарных дней", maxSlotRangeDays)})
		}
	}
	if len(fieldErrors) > 0 {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "Диапазон дат задан неверно", fieldErrors)
		return
	}

	meetingTypeID := r.PathValue("meetingTypeId")
	meetingType, found := store.MeetingType(meetingTypeID)
	if !found {
		writeError(w, http.StatusNotFound, "MEETING_TYPE_NOT_FOUND",
			fmt.Sprintf("Тип встречи с идентификатором «%s» не найден", meetingTypeID), nil)
		return
	}

	duration, fits := meetingType.slotDuration()
	if !fits {
		writeJSON(w, http.StatusOK, []Slot{})
		return
	}
	slots := availableSlots(from, to, duration, now(), store.BusyIntervals())
	writeJSON(w, http.StatusOK, slots)
}

func (m MeetingType) slotDuration() (time.Duration, bool) {
	if m.DurationMinutes <= 0 || m.DurationMinutes > (workEndHour-workStartHour)*60 {
		return 0, false
	}
	return time.Duration(m.DurationMinutes) * time.Minute, true
}

// parseDate разбирает дату YYYY-MM-DD и возвращает полночь этого дня по Москве.
func parseDate(value string) (time.Time, error) {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}, err
	}
	return moscowMidnight(parsed), nil
}

// moscowMidnight возвращает полночь календарного дня, в который попадает момент по Москве.
func moscowMidnight(moment time.Time) time.Time {
	local := moment.In(moscow)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, moscow)
}

/*
availableSlots перебирает старты в запрошенном диапазоне дат (обе даты включительны),
пересечённом с окном записи, и оставляет доступные по slotAvailable. Диапазон вне окна даёт пустой срез.
*/
func availableSlots(from, to time.Time, duration time.Duration, now time.Time, busy []Interval) []Slot {
	windowStart := moscowMidnight(now)
	windowEnd := windowStart.AddDate(0, 0, bookingWindowDays-1)
	if from.Before(windowStart) {
		from = windowStart
	}
	if to.After(windowEnd) {
		to = windowEnd
	}

	slots := make([]Slot, 0)
	for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
		if isWeekend(day) {
			continue
		}
		workEnd := time.Date(day.Year(), day.Month(), day.Day(), workEndHour, 0, 0, 0, moscow)
		for start := time.Date(day.Year(), day.Month(), day.Day(), workStartHour, 0, 0, 0, moscow); !start.Add(duration).After(workEnd); start = start.Add(slotStep) {
			end := start.Add(duration)
			if slotAvailable(start, end, now, busy) {
				slots = append(slots, Slot{StartsAt: start.UTC(), EndsAt: end.UTC()})
			}
		}
	}
	return slots
}

/*
slotAvailable — единое правило доступности слота для списка слотов и записи гостя.
Интервал [start, end) доступен, только если одновременно:
  - его дата по Москве лежит в окне записи — с сегодняшнего дня по сегодняшний + 13 дней;
  - день будний, старт не раньше 09:00 и кратен 15 минутам (без секунд);
  - старт строго позже now;
  - встреча заканчивается не позже 18:00 того же дня;
  - интервал не пересекает существующие записи.
*/
func slotAvailable(start, end, now time.Time, busy []Interval) bool {
	day := moscowMidnight(start)
	windowStart := moscowMidnight(now)
	if day.Before(windowStart) || day.After(windowStart.AddDate(0, 0, bookingWindowDays-1)) {
		return false
	}
	if isWeekend(day) || !start.After(now) {
		return false
	}
	local := start.In(moscow)
	if local.Hour() < workStartHour || local.Minute()%slotStepMinutes != 0 || local.Second() != 0 || local.Nanosecond() != 0 {
		return false
	}
	workEnd := time.Date(day.Year(), day.Month(), day.Day(), workEndHour, 0, 0, 0, moscow)
	if !end.After(start) || end.After(workEnd) {
		return false
	}
	return !intersects(busy, Interval{Start: start, End: end})
}

// isWeekend сообщает, что календарный день по Москве — суббота или воскресенье.
func isWeekend(day time.Time) bool {
	return day.Weekday() == time.Saturday || day.Weekday() == time.Sunday
}

// intersects сообщает, пересекает ли интервал хотя бы один занятый.
func intersects(busy []Interval, interval Interval) bool {
	for _, booked := range busy {
		if interval.overlaps(booked) {
			return true
		}
	}
	return false
}
