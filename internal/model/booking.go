package model

import "time"

const (
	BookingStatusConfirmed = "confirmed"
	BookingStatusCancelled = "cancelled"
)

var ValidBookingStatuses = []string{BookingStatusConfirmed, BookingStatusCancelled}

type Booking struct {
	ID              int        `json:"id"`
	AttendeeID      int        `json:"attendee_id"`
	EventID         int        `json:"event_id"`
	NumberOfTickets int        `json:"number_of_tickets"`
	BookingDate     time.Time  `json:"booking_date"`
	Status          string     `json:"status"`
	CancelledAt     *time.Time `json:"cancelled_at,omitempty"`
	Attendee        *Attendee  `json:"attendee,omitempty"` // eager loaded
	Event           *Event     `json:"event,omitempty"`    // eager loaded
	UpdatedAt       time.Time  `json:"updated_at"`
}

type BookingInput struct {
	AttendeeID      int
	EventID         int
	NumberOfTickets int
}

type BookingFilter struct {
	EventID    int
	AttendeeID int
	Status     string
	Pagination
}
