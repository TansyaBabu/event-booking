// Package repository declares the data-access interfaces used by the
// service layer. The Ent/PostgreSQL implementation lives in
// repository/entrepo; services depend only on these interfaces, so they
// never import Ent, SQL or Gin and can be unit-tested with fakes.
package repository

import (
	"context"
	"time"

	"event-booking/internal/model"
)

// Store groups every repository and lets the service run several of them
// inside one database transaction.
type Store interface {
	Venues() VenueRepository
	Events() EventRepository
	Attendees() AttendeeRepository
	Bookings() BookingRepository
	Reports() ReportRepository

	// WithTx runs fn inside a transaction. The Store passed to fn is bound
	// to that transaction. If fn returns an error (or panics) everything is
	// rolled back; otherwise the transaction is committed.
	WithTx(ctx context.Context, fn func(tx Store) error) error
}

type VenueRepository interface {
	Create(ctx context.Context, in model.VenueInput) (*model.Venue, error)
	GetByID(ctx context.Context, id int) (*model.Venue, error)
	List(ctx context.Context, f model.VenueFilter) ([]model.Venue, int, error)
	Update(ctx context.Context, id int, in model.VenueInput) (*model.Venue, error)
	Delete(ctx context.Context, id int) error
	// NameExists reports whether another venue (id != excludeID) uses name.
	NameExists(ctx context.Context, name string, excludeID int) (bool, error)
	CountEvents(ctx context.Context, venueID int) (int, error)
	// MaxEventTickets is the largest total_tickets of any active event at the venue.
	MaxEventTickets(ctx context.Context, venueID int) (int, error)
}

type EventRepository interface {
	Create(ctx context.Context, rec model.EventRecord) (*model.Event, error)
	// GetByID loads one event; withVenue eager-loads the venue edge.
	GetByID(ctx context.Context, id int, withVenue bool) (*model.Event, error)
	// GetForUpdate loads one event and locks its row (SELECT ... FOR UPDATE).
	// Must be called inside WithTx.
	GetForUpdate(ctx context.Context, id int) (*model.Event, error)
	List(ctx context.Context, f model.EventFilter) ([]model.Event, int, error)
	Update(ctx context.Context, id int, rec model.EventRecord) (*model.Event, error)
	Delete(ctx context.Context, id int) error
	// AdjustAvailableTickets adds delta (negative to book, positive to
	// restore). It fails with a conflict if the result would leave the
	// range 0..total_tickets, so overbooking is impossible even without
	// the row lock.
	AdjustAvailableTickets(ctx context.Context, eventID, delta int) error
	CountConfirmedBookings(ctx context.Context, eventID int) (int, error)

	ListUpcoming(ctx context.Context, today time.Time, p model.Pagination) ([]model.Event, int, error)
	ListWithAvailableTickets(ctx context.Context, today time.Time, p model.Pagination) ([]model.Event, int, error)
	ListFull(ctx context.Context, p model.Pagination) ([]model.Event, int, error)
}

type AttendeeRepository interface {
	Create(ctx context.Context, in model.AttendeeInput) (*model.Attendee, error)
	GetByID(ctx context.Context, id int) (*model.Attendee, error)
	List(ctx context.Context, f model.AttendeeFilter) ([]model.Attendee, int, error)
	Update(ctx context.Context, id int, in model.AttendeeInput) (*model.Attendee, error)
	// EmailExists reports whether another attendee (id != excludeID) uses email.
	EmailExists(ctx context.Context, email string, excludeID int) (bool, error)
}

type BookingRepository interface {
	Create(ctx context.Context, in model.BookingInput) (*model.Booking, error)
	// GetByID loads one booking with its attendee and event (eager loading).
	GetByID(ctx context.Context, id int) (*model.Booking, error)
	// GetForUpdate loads and locks one booking row. Must be called inside WithTx.
	GetForUpdate(ctx context.Context, id int) (*model.Booking, error)
	MarkCancelled(ctx context.Context, id int, at time.Time) error
	// CancelAllForEvent cancels every confirmed booking of an event and
	// returns how many were cancelled.
	CancelAllForEvent(ctx context.Context, eventID int, at time.Time) (int, error)
	List(ctx context.Context, f model.BookingFilter) ([]model.Booking, int, error)
}

type ReportRepository interface {
	// TicketsPerEvent returns booked tickets for every event (0 if none).
	TicketsPerEvent(ctx context.Context) ([]model.EventTicketSummary, error)
	// AttendeeTicketTotals returns confirmed ticket totals per attendee who
	// has at least one confirmed booking.
	AttendeeTicketTotals(ctx context.Context) ([]model.AttendeeTicketTotal, error)
}
