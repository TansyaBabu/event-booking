package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"event-booking/internal/apperr"
	"event-booking/internal/model"
	"event-booking/internal/repository"
)

type BookingService interface {
	Book(ctx context.Context, in model.BookingInput) (*model.Booking, error)
	Cancel(ctx context.Context, id int) (*model.Booking, error)
	Get(ctx context.Context, id int) (*model.Booking, error)
	List(ctx context.Context, f model.BookingFilter) (model.Page[model.Booking], error)
	ListByAttendee(ctx context.Context, attendeeID int, f model.BookingFilter) (model.Page[model.Booking], error)
	ListByEvent(ctx context.Context, eventID int, f model.BookingFilter) (model.Page[model.Booking], error)
}

type bookingService struct {
	store repository.Store
	loc   *time.Location
	now   Clock
}

func NewBookingService(store repository.Store, loc *time.Location, clock Clock) BookingService {
	return &bookingService{store: store, loc: loc, now: clock}
}

// localize formats the eager-loaded event's times for the response.
func (s *bookingService) localize(b *model.Booking) *model.Booking {
	if b != nil {
		b.Event.Localize(s.loc)
	}
	return b
}

func (s *bookingService) localizePage(p model.Page[model.Booking]) model.Page[model.Booking] {
	for i := range p.Items {
		s.localize(&p.Items[i])
	}
	return p
}

// Book reserves tickets in a single transaction:
//
//  1. check the attendee exists
//  2. lock the event row (SELECT ... FOR UPDATE) so parallel bookings for
//     the same event queue up instead of reading the same stale count
//  3. check the event is open and has enough tickets
//  4. decrement available_tickets (guarded: WHERE available_tickets >= n)
//  5. insert the booking
//
// Any failure rolls back every step, so tickets are never lost or double-sold.
func (s *bookingService) Book(ctx context.Context, in model.BookingInput) (*model.Booking, error) {
	f := fieldErrors{}
	if in.AttendeeID <= 0 {
		f.add("attendee_id", "attendee_id is required and must be a positive integer")
	}
	if in.EventID <= 0 {
		f.add("event_id", "event_id is required and must be a positive integer")
	}
	if in.NumberOfTickets <= 0 {
		f.add("number_of_tickets", "number_of_tickets must be greater than 0")
	}
	if err := f.err(); err != nil {
		return nil, err
	}

	var created *model.Booking
	err := s.store.WithTx(ctx, func(tx repository.Store) error {
		if _, err := tx.Attendees().GetByID(ctx, in.AttendeeID); err != nil {
			return asReference(err, "attendee_id", fmt.Sprintf("attendee %d does not exist", in.AttendeeID))
		}
		ev, err := tx.Events().GetForUpdate(ctx, in.EventID)
		if err != nil {
			return asReference(err, "event_id", fmt.Sprintf("event %d does not exist", in.EventID))
		}
		if ev.Status != model.EventStatusScheduled {
			return apperr.Conflict("EVENT_NOT_OPEN", fmt.Sprintf("event %d is %s and cannot be booked", ev.ID, ev.Status))
		}
		if !ev.StartsAt.After(s.now()) {
			return apperr.Conflict("EVENT_ALREADY_STARTED", "bookings are closed: the event has already started")
		}
		if ev.AvailableTickets == 0 {
			return apperr.Conflict("SOLD_OUT", fmt.Sprintf("event %d is sold out", ev.ID))
		}
		if in.NumberOfTickets > ev.AvailableTickets {
			return apperr.Conflict("INSUFFICIENT_TICKETS", fmt.Sprintf(
				"requested %d ticket(s) but only %d available", in.NumberOfTickets, ev.AvailableTickets))
		}
		if err := tx.Events().AdjustAvailableTickets(ctx, ev.ID, -in.NumberOfTickets); err != nil {
			return err
		}
		created, err = tx.Bookings().Create(ctx, in)
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.localize(created), nil
}

// Cancel marks a booking cancelled and returns its tickets to the event, in
// one transaction.
func (s *bookingService) Cancel(ctx context.Context, id int) (*model.Booking, error) {
	err := s.store.WithTx(ctx, func(tx repository.Store) error {
		b, err := tx.Bookings().GetForUpdate(ctx, id)
		if err != nil {
			return err
		}
		if b.Status == model.BookingStatusCancelled {
			return apperr.Conflict("BOOKING_ALREADY_CANCELLED", fmt.Sprintf("booking %d is already cancelled", id))
		}
		ev, err := tx.Events().GetForUpdate(ctx, b.EventID)
		if err != nil {
			return err
		}
		if ev.Status == model.EventStatusCompleted || !ev.StartsAt.After(s.now()) {
			return apperr.Conflict("EVENT_ALREADY_STARTED", "bookings cannot be cancelled once the event has started")
		}
		if err := tx.Events().AdjustAvailableTickets(ctx, ev.ID, b.NumberOfTickets); err != nil {
			return err
		}
		return tx.Bookings().MarkCancelled(ctx, id, s.now())
	})
	if err != nil {
		return nil, err
	}
	b, err := s.store.Bookings().GetByID(ctx, id)
	return s.localize(b), err
}

func (s *bookingService) Get(ctx context.Context, id int) (*model.Booking, error) {
	b, err := s.store.Bookings().GetByID(ctx, id)
	return s.localize(b), err
}

func (s *bookingService) List(ctx context.Context, f model.BookingFilter) (model.Page[model.Booking], error) {
	f.Pagination = f.Pagination.Normalize()
	f.Status = strings.ToLower(strings.TrimSpace(f.Status))
	if f.Status != "" && !contains(model.ValidBookingStatuses, f.Status) {
		return model.Page[model.Booking]{}, apperr.FieldError("status",
			"status must be one of: "+strings.Join(model.ValidBookingStatuses, ", "))
	}
	items, total, err := s.store.Bookings().List(ctx, f)
	if err != nil {
		return model.Page[model.Booking]{}, err
	}
	return s.localizePage(model.NewPage(items, total, f.Pagination)), nil
}

func (s *bookingService) ListByAttendee(ctx context.Context, attendeeID int, f model.BookingFilter) (model.Page[model.Booking], error) {
	if _, err := s.store.Attendees().GetByID(ctx, attendeeID); err != nil {
		return model.Page[model.Booking]{}, err
	}
	f.AttendeeID = attendeeID
	return s.List(ctx, f)
}

func (s *bookingService) ListByEvent(ctx context.Context, eventID int, f model.BookingFilter) (model.Page[model.Booking], error) {
	if _, err := s.store.Events().GetByID(ctx, eventID, false); err != nil {
		return model.Page[model.Booking]{}, err
	}
	f.EventID = eventID
	return s.List(ctx, f)
}
