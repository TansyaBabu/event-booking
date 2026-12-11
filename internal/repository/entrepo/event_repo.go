package entrepo

import (
	"context"
	"time"

	"event-booking/ent"
	"event-booking/ent/booking"
	"event-booking/ent/event"
	"event-booking/internal/apperr"
	"event-booking/internal/model"
)

type eventRepo struct {
	c *ent.Client
}

func (r *eventRepo) Create(ctx context.Context, rec model.EventRecord) (*model.Event, error) {
	e, err := r.c.Event.Create().
		SetName(rec.Name).
		SetDescription(rec.Description).
		SetEventDate(rec.EventDate).
		SetStartTime(rec.StartTime).
		SetEndTime(rec.EndTime).
		SetVenueID(rec.VenueID).
		SetTotalTickets(rec.TotalTickets).
		SetAvailableTickets(rec.AvailableTickets).
		SetStatus(event.Status(rec.Status)).
		Save(ctx)
	if err != nil {
		return nil, mapErr(err, "event", 0)
	}
	return r.GetByID(ctx, e.ID, true)
}

func (r *eventRepo) GetByID(ctx context.Context, id int, withVenue bool) (*model.Event, error) {
	q := r.c.Event.Query().Where(event.ID(id))
	if withVenue {
		q = q.WithVenue() // eager loading: venue is fetched with the event
	}
	e, err := q.Only(ctx)
	if err != nil {
		return nil, mapErr(err, "event", id)
	}
	return toEvent(e), nil
}

func (r *eventRepo) GetForUpdate(ctx context.Context, id int) (*model.Event, error) {
	// SELECT ... FROM events WHERE id = $1 FOR UPDATE
	// Other transactions booking the same event wait here until we commit.
	e, err := r.c.Event.Query().
		Where(event.ID(id)).
		ForUpdate().
		Only(ctx)
	if err != nil {
		return nil, mapErr(err, "event", id)
	}
	return toEvent(e), nil
}

func (r *eventRepo) List(ctx context.Context, f model.EventFilter) ([]model.Event, int, error) {
	q := r.c.Event.Query()
	if f.Search != "" {
		q = q.Where(event.NameContainsFold(f.Search))
	}
	if f.Date != nil {
		q = q.Where(event.EventDateEQ(*f.Date))
	}
	if f.From != nil {
		q = q.Where(event.EventDateGTE(*f.From))
	}
	if f.To != nil {
		q = q.Where(event.EventDateLTE(*f.To))
	}
	if f.Status != "" {
		q = q.Where(event.StatusEQ(event.Status(f.Status)))
	}
	if f.VenueID > 0 {
		q = q.Where(event.VenueID(f.VenueID))
	}
	if f.OnlyAvailable {
		q = q.Where(event.AvailableTicketsGT(0))
	}
	return r.pageSorted(ctx, q, f.Pagination, f.Order)
}

// sortColumns maps API sort names to Ent field constants.
var sortColumns = map[string]string{
	"event_date":        event.FieldEventDate,
	"start_time":        event.FieldStartTime,
	"name":              event.FieldName,
	"available_tickets": event.FieldAvailableTickets,
	"total_tickets":     event.FieldTotalTickets,
	"created_at":        event.FieldCreatedAt,
}

func (r *eventRepo) pageSorted(ctx context.Context, q *ent.EventQuery, p model.Pagination, order []model.SortField) ([]model.Event, int, error) {
	if len(order) == 0 {
		return r.page(ctx, q, p)
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, mapErr(err, "event", 0)
	}
	for _, o := range order {
		col, ok := sortColumns[o.Field]
		if !ok {
			continue
		}
		if o.Desc {
			q = q.Order(ent.Desc(col))
		} else {
			q = q.Order(ent.Asc(col))
		}
	}
	rows, err := q.WithVenue().
		Order(ent.Asc(event.FieldID)). // stable tie-breaker for pagination
		Limit(p.Limit).
		Offset(p.Offset()).
		All(ctx)
	if err != nil {
		return nil, 0, mapErr(err, "event", 0)
	}
	return toEvents(rows), total, nil
}

// page counts the filtered rows, then fetches one ordered page with the
// venue eager loaded.
func (r *eventRepo) page(ctx context.Context, q *ent.EventQuery, p model.Pagination) ([]model.Event, int, error) {
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, mapErr(err, "event", 0)
	}
	rows, err := q.WithVenue().
		Order(ent.Asc(event.FieldEventDate), ent.Asc(event.FieldStartTime), ent.Asc(event.FieldID)).
		Limit(p.Limit).
		Offset(p.Offset()).
		All(ctx)
	if err != nil {
		return nil, 0, mapErr(err, "event", 0)
	}
	return toEvents(rows), total, nil
}

func (r *eventRepo) Update(ctx context.Context, id int, rec model.EventRecord) (*model.Event, error) {
	_, err := r.c.Event.UpdateOneID(id).
		SetName(rec.Name).
		SetDescription(rec.Description).
		SetEventDate(rec.EventDate).
		SetStartTime(rec.StartTime).
		SetEndTime(rec.EndTime).
		SetVenueID(rec.VenueID).
		SetTotalTickets(rec.TotalTickets).
		SetAvailableTickets(rec.AvailableTickets).
		SetStatus(event.Status(rec.Status)).
		Save(ctx)
	if err != nil {
		return nil, mapErr(err, "event", id)
	}
	return r.GetByID(ctx, id, true)
}

func (r *eventRepo) Delete(ctx context.Context, id int) error {
	return mapErr(r.c.Event.DeleteOneID(id).Exec(ctx), "event", id)
}

func (r *eventRepo) AdjustAvailableTickets(ctx context.Context, eventID, delta int) error {
	// UPDATE events SET available_tickets = available_tickets + $delta
	// WHERE id = $id [AND available_tickets >= -$delta]
	upd := r.c.Event.Update().Where(event.ID(eventID))
	if delta < 0 {
		upd = upd.Where(event.AvailableTicketsGTE(-delta))
	}
	n, err := upd.AddAvailableTickets(delta).Save(ctx)
	if err != nil {
		// e.g. CHECK (available_tickets <= total_tickets) on restore
		return mapErr(err, "event", eventID)
	}
	if n == 0 {
		return apperr.Conflict("INSUFFICIENT_TICKETS", "not enough tickets available for this event")
	}
	return nil
}

func (r *eventRepo) CountConfirmedBookings(ctx context.Context, eventID int) (int, error) {
	n, err := r.c.Booking.Query().
		Where(booking.EventID(eventID), booking.StatusEQ(booking.StatusConfirmed)).
		Count(ctx)
	return n, mapErr(err, "booking", 0)
}

func (r *eventRepo) ListUpcoming(ctx context.Context, today time.Time, p model.Pagination) ([]model.Event, int, error) {
	q := r.c.Event.Query().Where(
		event.EventDateGTE(today),
		event.StatusEQ(event.StatusScheduled),
	)
	return r.page(ctx, q, p)
}

func (r *eventRepo) ListWithAvailableTickets(ctx context.Context, today time.Time, p model.Pagination) ([]model.Event, int, error) {
	q := r.c.Event.Query().Where(
		event.EventDateGTE(today),
		event.StatusEQ(event.StatusScheduled),
		event.AvailableTicketsGT(0),
	)
	return r.page(ctx, q, p)
}

func (r *eventRepo) ListFull(ctx context.Context, p model.Pagination) ([]model.Event, int, error) {
	q := r.c.Event.Query().Where(
		event.AvailableTicketsEQ(0),
		event.StatusNEQ(event.StatusCancelled),
	)
	return r.page(ctx, q, p)
}
