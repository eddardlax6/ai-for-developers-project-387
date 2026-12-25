package calendar

import (
	"errors"
	"slices"
	"strconv"
	"sync"
	"time"
)

// MeetingType — вариант звонка с названием, описанием и длительностью, который гость выбирает перед выбором времени.
type MeetingType struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	Description     string `json:"description"`
	DurationMinutes int    `json:"durationMinutes"`
}

// Booking — запись гостя на интервал встречи. Email и тема входят только в список владельца, доступный без авторизации.
type Booking struct {
	ID               string
	MeetingTypeID    string
	MeetingTypeTitle string
	StartsAt         time.Time
	EndsAt           time.Time
	GuestName        string
	GuestEmail       string
	Topic            string
}

/*
Store держит данные календаря в памяти процесса и стартует пустым: каталог наполняет владелец.
Одна блокировка на все данные: проверка и запись бронирования выполняются атомарно.
*/
type Store struct {
	mu           sync.RWMutex
	meetingTypes []MeetingType
	bookings     []Booking
	// busy — занятые интервалы существующих записей; занятость общая для всех типов встреч.
	busy []Interval
	// lastBookingID — номер последней сохранённой записи; идентификатор записи — следующий номер.
	lastBookingID uint64
}

// NewStore возвращает пустое хранилище.
func NewStore() *Store {
	return &Store{}
}

// MeetingTypes возвращает копию каталога в порядке добавления; пустой каталог — пустой срез, не nil.
func (s *Store) MeetingTypes() []MeetingType {
	s.mu.RLock()
	defer s.mu.RUnlock()
	types := make([]MeetingType, 0, len(s.meetingTypes))
	return append(types, s.meetingTypes...)
}

// MeetingType возвращает тип встречи по идентификатору.
func (s *Store) MeetingType(id string) (MeetingType, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, meetingType := range s.meetingTypes {
		if meetingType.ID == id {
			return meetingType, true
		}
	}
	return MeetingType{}, false
}

// BusyIntervals возвращает копию занятых интервалов — они исключаются при расчёте свободных слотов.
func (s *Store) BusyIntervals() []Interval {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]Interval{}, s.busy...)
}

// ErrMeetingTypeExists возвращается при попытке добавить тип встречи с уже занятым идентификатором.
var ErrMeetingTypeExists = errors.New("meeting type already exists")

// AddMeetingType добавляет тип встречи в конец каталога; проверка уникальности идентификатора и запись атомарны.
func (s *Store) AddMeetingType(meetingType MeetingType) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.meetingTypes {
		if existing.ID == meetingType.ID {
			return ErrMeetingTypeExists
		}
	}
	s.meetingTypes = append(s.meetingTypes, meetingType)
	return nil
}

// ErrSlotUnavailable возвращается, когда интервал записи не проходит правило доступности слота slotAvailable.
var ErrSlotUnavailable = errors.New("slot is unavailable")

/*
AddBooking проверяет доступность интервала по slotAvailable и сохраняет запись атомарно, под одной блокировкой:
из одновременных пересекающихся запросов успех получает ровно один. Идентификатор записи — порядковый номер
счётчика под той же блокировкой, поэтому он безотказен и не повторяется. Возвращает сохранённую запись
с присвоенным идентификатором; единственная ошибка — ErrSlotUnavailable.
*/
func (s *Store) AddBooking(booking Booking, now time.Time) (Booking, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	interval := Interval{Start: booking.StartsAt, End: booking.EndsAt}
	if !slotAvailable(interval.Start, interval.End, now, s.busy) {
		return Booking{}, ErrSlotUnavailable
	}
	s.lastBookingID++
	booking.ID = strconv.FormatUint(s.lastBookingID, 10)
	s.bookings = append(s.bookings, booking)
	s.busy = append(s.busy, interval)
	return booking, nil
}

/*
UpcomingBookings возвращает предстоящие записи для списка владельца — те, что ещё не закончились:
endsAt строго позже now, поэтому идущая прямо сейчас встреча считается предстоящей.
Записи отсортированы по возрастанию времени начала; пустой список — пустой срез, не nil.
*/
func (s *Store) UpcomingBookings(now time.Time) []Booking {
	s.mu.RLock()
	defer s.mu.RUnlock()
	bookings := make([]Booking, 0, len(s.bookings))
	for _, booking := range s.bookings {
		if booking.EndsAt.After(now) {
			bookings = append(bookings, booking)
		}
	}
	slices.SortStableFunc(bookings, func(a, b Booking) int { return a.StartsAt.Compare(b.StartsAt) })
	return bookings
}
