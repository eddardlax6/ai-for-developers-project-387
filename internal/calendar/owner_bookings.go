package calendar

import (
	"net/http"
	"time"
)

type ownerBooking struct {
	ID               string    `json:"id"`
	MeetingTypeID    string    `json:"meetingTypeId"`
	MeetingTypeTitle string    `json:"meetingTypeTitle"`
	StartsAt         time.Time `json:"startsAt"`
	EndsAt           time.Time `json:"endsAt"`
	GuestName        string    `json:"guestName"`
	GuestEmail       string    `json:"guestEmail"`
	Topic            string    `json:"topic,omitempty"`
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
			Topic:            booking.Topic,
		})
	}
	writeJSON(w, http.StatusOK, body)
}
