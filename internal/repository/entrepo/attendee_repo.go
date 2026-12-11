package entrepo

import (
	"context"

	"event-booking/ent"
	"event-booking/ent/attendee"
	"event-booking/internal/model"
)

type attendeeRepo struct {
	c *ent.Client
}

func (r *attendeeRepo) Create(ctx context.Context, in model.AttendeeInput) (*model.Attendee, error) {
	a, err := r.c.Attendee.Create().
		SetName(in.Name).
		SetEmail(in.Email).
		SetPhoneNumber(in.PhoneNumber).
		Save(ctx)
	if err != nil {
		return nil, mapErr(err, "attendee", 0)
	}
	return toAttendee(a), nil
}

func (r *attendeeRepo) GetByID(ctx context.Context, id int) (*model.Attendee, error) {
	a, err := r.c.Attendee.Get(ctx, id)
	if err != nil {
		return nil, mapErr(err, "attendee", id)
	}
	return toAttendee(a), nil
}

func (r *attendeeRepo) List(ctx context.Context, f model.AttendeeFilter) ([]model.Attendee, int, error) {
	q := r.c.Attendee.Query()
	if f.Search != "" {
		q = q.Where(attendee.Or(
			attendee.NameContainsFold(f.Search),
			attendee.EmailContainsFold(f.Search),
		))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, mapErr(err, "attendee", 0)
	}
	rows, err := q.Order(ent.Asc(attendee.FieldID)).
		Limit(f.Limit).
		Offset(f.Offset()).
		All(ctx)
	if err != nil {
		return nil, 0, mapErr(err, "attendee", 0)
	}
	out := make([]model.Attendee, 0, len(rows))
	for _, a := range rows {
		out = append(out, *toAttendee(a))
	}
	return out, total, nil
}

func (r *attendeeRepo) Update(ctx context.Context, id int, in model.AttendeeInput) (*model.Attendee, error) {
	a, err := r.c.Attendee.UpdateOneID(id).
		SetName(in.Name).
		SetEmail(in.Email).
		SetPhoneNumber(in.PhoneNumber).
		Save(ctx)
	if err != nil {
		return nil, mapErr(err, "attendee", id)
	}
	return toAttendee(a), nil
}

func (r *attendeeRepo) EmailExists(ctx context.Context, email string, excludeID int) (bool, error) {
	q := r.c.Attendee.Query().Where(attendee.EmailEQ(email))
	if excludeID > 0 {
		q = q.Where(attendee.IDNEQ(excludeID))
	}
	ok, err := q.Exist(ctx)
	return ok, mapErr(err, "attendee", 0)
}
