package model

import "time"

const (
	EventStatusScheduled = "scheduled"
	EventStatusCancelled = "cancelled"
	EventStatusCompleted = "completed"
)

// ValidEventStatuses lists every accepted event status.
var ValidEventStatuses = []string{EventStatusScheduled, EventStatusCancelled, EventStatusCompleted}

type Event struct {
	ID               int       `json:"id"`
	Name             string    `json:"name"`
	Description      string    `json:"description"`
	EventDate        Date      `json:"event_date"`
	StartTime        string    `json:"start_time"` // HH:MM, same format as the request
	EndTime          string    `json:"end_time"`   // HH:MM
	Timezone         string    `json:"timezone"`   // time zone of start_time / end_time
	StartsAt         time.Time `json:"-"`          // full instant, used by business rules
	EndsAt           time.Time `json:"-"`
	VenueID          int       `json:"venue_id"`
	Venue            *Venue    `json:"venue,omitempty"` // filled by eager loading
	TotalTickets     int       `json:"total_tickets"`
	AvailableTickets int       `json:"available_tickets"`
	BookedTickets    int       `json:"booked_tickets"` // total - available
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// EventInput is the raw input from the API. Dates and times are strings
// here; the service parses and validates them (business rules).
type EventInput struct {
	Name         string
	Description  string
	EventDate    string // YYYY-MM-DD
	StartTime    string // HH:MM (24h)
	EndTime      string // HH:MM (24h)
	VenueID      int
	TotalTickets int
	Status       string // optional, defaults to "scheduled"
}

// EventRecord is the validated data the repository writes.
type EventRecord struct {
	Name             string
	Description      string
	EventDate        time.Time
	StartTime        time.Time
	EndTime          time.Time
	VenueID          int
	TotalTickets     int
	AvailableTickets int
	Status           string
}

type EventFilter struct {
	Search        string     // name contains (case-insensitive)
	Date          *time.Time // exact event date
	From          *time.Time // event_date >= From
	To            *time.Time // event_date <= To
	Status        string
	VenueID       int
	OnlyAvailable bool        // available_tickets > 0
	Sort          string      // raw ?sort=, e.g. "event_date,-name"
	Order         []SortField // parsed and validated by the service
	Pagination
}

// SortField is one column to order by; Desc for descending.
type SortField struct {
	Field string
	Desc  bool
}

// EventSortFields are the columns clients may sort events by.
var EventSortFields = []string{"event_date", "start_time", "name", "available_tickets", "total_tickets", "created_at"}

// Localize fills the HH:MM start/end strings and the time zone name from
// the stored instants, so responses use the same format as requests.
func (e *Event) Localize(loc *time.Location) {
	if e == nil || loc == nil {
		return
	}
	e.StartTime = e.StartsAt.In(loc).Format("15:04")
	e.EndTime = e.EndsAt.In(loc).Format("15:04")
	e.Timezone = loc.String()
}
