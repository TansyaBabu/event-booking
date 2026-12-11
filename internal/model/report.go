package model

// EventTicketSummary answers "total tickets booked for each event".
type EventTicketSummary struct {
	EventID           int    `json:"event_id"`
	EventName         string `json:"event_name"`
	EventDate         Date   `json:"event_date"`
	Status            string `json:"status"`
	TotalTickets      int    `json:"total_tickets"`
	AvailableTickets  int    `json:"available_tickets"`
	BookedTickets     int    `json:"booked_tickets"`
	ConfirmedBookings int    `json:"confirmed_bookings"`
}

// AttendeeTicketTotal is the number of confirmed tickets one attendee holds.
type AttendeeTicketTotal struct {
	Attendee     Attendee `json:"attendee"`
	TotalTickets int      `json:"total_tickets"`
	BookingCount int      `json:"booking_count"`
}

// TopAttendees answers "attendees who have booked the maximum number of tickets".
type TopAttendees struct {
	MaxTickets int                   `json:"max_tickets"`
	Attendees  []AttendeeTicketTotal `json:"attendees"`
}
