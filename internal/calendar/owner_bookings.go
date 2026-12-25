package calendar

import (
	"net/http"
	"time"
)

/*
ownerBooking повторяет модель OwnerBooking контракта: подтверждение записи плюс email гостя.
Email гостя видит только владелец — в гостевые ответы (bookingConfirmation) он не входит.
*/
type ownerBooking struct {
	ID               string    `json:"id"`
	MeetingTypeID    string    `json:"meetingTypeId"`
	MeetingTypeTitle string    `json:"meetingTypeTitle"`
	StartsAt         time.Time `json:"startsAt"`
	EndsAt           time.Time `json:"endsAt"`
	GuestName        string    `json:"guestName"`
	GuestEmail       string    `json:"guestEmail"`
}

func handleListOwnerBookings(w http.ResponseWriter, _ *http.Request, store *Store, now func() time.Time) {
	bookings := store.UpcomingBookings(now())
	body := make([]ownerBooking, 0, len(bookings))
	for _, booking := range bookings {
		body = append(body, ownerBooking{
			ID:               booking.ID,
			MeetingTypeID:    booking.MeetingTypeID,
			MeetingTypeTitle: booking.MeetingTypeTitle,
			StartsAt:         booking.StartsAt,
			EndsAt:           booking.EndsAt,
			GuestName:        booking.GuestName,
			GuestEmail:       booking.GuestEmail,
		})
	}
	writeJSON(w, http.StatusOK, body)
}
