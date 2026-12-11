package entrepo

import (
	"context"

	"event-booking/ent"
	"event-booking/ent/event"
	"event-booking/ent/venue"
	"event-booking/internal/model"
)

type venueRepo struct {
	c *ent.Client
}

func (r *venueRepo) Create(ctx context.Context, in model.VenueInput) (*model.Venue, error) {
	v, err := r.c.Venue.Create().
		SetName(in.Name).
		SetAddress(in.Address).
		SetMaxCapacity(in.MaxCapacity).
		Save(ctx)
	if err != nil {
		return nil, mapErr(err, "venue", 0)
	}
	return toVenue(v), nil
}

func (r *venueRepo) GetByID(ctx context.Context, id int) (*model.Venue, error) {
	v, err := r.c.Venue.Get(ctx, id)
	if err != nil {
		return nil, mapErr(err, "venue", id)
	}
	return toVenue(v), nil
}

func (r *venueRepo) List(ctx context.Context, f model.VenueFilter) ([]model.Venue, int, error) {
	q := r.c.Venue.Query()
	if f.Search != "" {
		q = q.Where(venue.NameContainsFold(f.Search))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, mapErr(err, "venue", 0)
	}
	rows, err := q.Order(ent.Asc(venue.FieldID)).
		Limit(f.Limit).
		Offset(f.Offset()).
		All(ctx)
	if err != nil {
		return nil, 0, mapErr(err, "venue", 0)
	}
	out := make([]model.Venue, 0, len(rows))
	for _, v := range rows {
		out = append(out, *toVenue(v))
	}
	return out, total, nil
}

func (r *venueRepo) Update(ctx context.Context, id int, in model.VenueInput) (*model.Venue, error) {
	v, err := r.c.Venue.UpdateOneID(id).
		SetName(in.Name).
		SetAddress(in.Address).
		SetMaxCapacity(in.MaxCapacity).
		Save(ctx)
	if err != nil {
		return nil, mapErr(err, "venue", id)
	}
	return toVenue(v), nil
}

func (r *venueRepo) Delete(ctx context.Context, id int) error {
	return mapErr(r.c.Venue.DeleteOneID(id).Exec(ctx), "venue", id)
}

func (r *venueRepo) NameExists(ctx context.Context, name string, excludeID int) (bool, error) {
	q := r.c.Venue.Query().Where(venue.NameEqualFold(name))
	if excludeID > 0 {
		q = q.Where(venue.IDNEQ(excludeID))
	}
	ok, err := q.Exist(ctx)
	return ok, mapErr(err, "venue", 0)
}

func (r *venueRepo) CountEvents(ctx context.Context, venueID int) (int, error) {
	n, err := r.c.Event.Query().Where(event.VenueID(venueID)).Count(ctx)
	return n, mapErr(err, "event", 0)
}

func (r *venueRepo) MaxEventTickets(ctx context.Context, venueID int) (int, error) {
	e, err := r.c.Event.Query().
		Where(event.VenueID(venueID), event.StatusNEQ(event.StatusCancelled)).
		Order(ent.Desc(event.FieldTotalTickets)).
		First(ctx)
	if ent.IsNotFound(err) {
		return 0, nil
	}
	if err != nil {
		return 0, mapErr(err, "event", 0)
	}
	return e.TotalTickets, nil
}
