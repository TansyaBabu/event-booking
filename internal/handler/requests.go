package handler

// Request bodies. `binding` tags are checked by Gin's validator before the
// service is called; the service re-checks business rules.

type VenueRequest struct {
	Name        string `json:"name" binding:"required,max=150"`
	Address     string `json:"address" binding:"required,max=500"`
	MaxCapacity int    `json:"max_capacity" binding:"required,gt=0"`
}

type EventRequest struct {
	Name         string `json:"name" binding:"required,max=200"`
	Description  string `json:"description" binding:"max=2000"`
	EventDate    string `json:"event_date" binding:"required"` // YYYY-MM-DD
	StartTime    string `json:"start_time" binding:"required"` // HH:MM
	EndTime      string `json:"end_time" binding:"required"`   // HH:MM
	VenueID      int    `json:"venue_id" binding:"required,gt=0"`
	TotalTickets int    `json:"total_tickets" binding:"required,gt=0"`
	Status       string `json:"status" binding:"omitempty,oneof=scheduled cancelled completed"`
}

type AttendeeRequest struct {
	Name        string `json:"name" binding:"required,max=100"`
	Email       string `json:"email" binding:"required,email,max=255"`
	PhoneNumber string `json:"phone_number" binding:"required,e164orlocal"`
}

// UpdateBookingRequest changes a booking's status. Only "cancelled" is
// accepted: confirmed bookings are created with POST /bookings.
type UpdateBookingRequest struct {
	Status string `json:"status" binding:"required,oneof=cancelled"`
}

type BookingRequest struct {
	AttendeeID      int `json:"attendee_id" binding:"required,gt=0"`
	EventID         int `json:"event_id" binding:"required,gt=0"`
	NumberOfTickets int `json:"number_of_tickets" binding:"required,gt=0"`
}
