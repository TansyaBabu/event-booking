package entrepo

import (
	"context"
	"time"

	"event-booking/ent"
	"event-booking/ent/booking"
	"event-booking/internal/model"
)

type bookingRepo struct {
	c *ent.Client
}

func (r *bookingRepo) Create(ctx context.Context, in model.BookingInput) (*model.Booking, error) {
	b, err := r.c.Booking.Create().
		SetAttendeeID(in.AttendeeID).
		SetEventID(in.EventID).
		SetNumberOfTickets(in.NumberOfTickets).
		SetStatus(booking.StatusConfirmed).
		Save(ctx)
	if err != nil {
		return nil, mapErr(err, "booking", 0)
	}
	return r.GetByID(ctx, b.ID)
}

// withEdges eager-loads the attendee and the event (with its venue), so a
// list of N bookings costs 3 queries instead of 1 + 2N.
func withEdges(q *ent.BookingQuery) *ent.BookingQuery {
	return q.
		WithAttendee().
		WithEvent(func(eq *ent.EventQuery) { eq.WithVenue() })
}

func (r *bookingRepo) GetByID(ctx context.Context, id int) (*model.Booking, error) {
	b, err := withEdges(r.c.Booking.Query().Where(booking.ID(id))).Only(ctx)
	if err != nil {
		return nil, mapErr(err, "booking", id)
	}
	return toBooking(b), nil
}

func (r *bookingRepo) GetForUpdate(ctx context.Context, id int) (*model.Booking, error) {
	b, err := r.c.Booking.Query().
		Where(booking.ID(id)).
		ForUpdate().
		Only(ctx)
	if err != nil {
		return nil, mapErr(err, "booking", id)
	}
	return toBooking(b), nil
}

func (r *bookingRepo) MarkCancelled(ctx context.Context, id int, at time.Time) error {
	err := r.c.Booking.UpdateOneID(id).
		SetStatus(booking.StatusCancelled).
		SetCancelledAt(at).
		Exec(ctx)
	return mapErr(err, "booking", id)
}

func (r *bookingRepo) CancelAllForEvent(ctx context.Context, eventID int, at time.Time) (int, error) {
	// UPDATE bookings SET status='cancelled', cancelled_at=$1
	// WHERE event_id=$2 AND status='confirmed'
	n, err := r.c.Booking.Update().
		Where(booking.EventID(eventID), booking.StatusEQ(booking.StatusConfirmed)).
		SetStatus(booking.StatusCancelled).
		SetCancelledAt(at).
		Save(ctx)
	return n, mapErr(err, "booking", 0)
}

func (r *bookingRepo) List(ctx context.Context, f model.BookingFilter) ([]model.Booking, int, error) {
	q := r.c.Booking.Query()
	if f.EventID > 0 {
		q = q.Where(booking.EventID(f.EventID))
	}
	if f.AttendeeID > 0 {
		q = q.Where(booking.AttendeeID(f.AttendeeID))
	}
	if f.Status != "" {
		q = q.Where(booking.StatusEQ(booking.Status(f.Status)))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, mapErr(err, "booking", 0)
	}
	rows, err := withEdges(q).
		Order(ent.Desc(booking.FieldBookingDate), ent.Desc(booking.FieldID)).
		Limit(f.Limit).
		Offset(f.Offset()).
		All(ctx)
	if err != nil {
		return nil, 0, mapErr(err, "booking", 0)
	}
	out := make([]model.Booking, 0, len(rows))
	for _, b := range rows {
		out = append(out, *toBooking(b))
	}
	return out, total, nil
}
