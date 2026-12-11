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

const timeLayout = "15:04"

type EventService interface {
	Create(ctx context.Context, in model.EventInput) (*model.Event, error)
	Get(ctx context.Context, id int) (*model.Event, error)
	List(ctx context.Context, f model.EventFilter) (model.Page[model.Event], error)
	Update(ctx context.Context, id int, in model.EventInput) (*model.Event, error)
	Delete(ctx context.Context, id int) error
}

type eventService struct {
	store repository.Store
	loc   *time.Location
	now   Clock
}

func NewEventService(store repository.Store, loc *time.Location, clock Clock) EventService {
	return &eventService{store: store, loc: loc, now: clock}
}

// parse validates the raw input and converts dates and times. It does not
// touch the database.
func (s *eventService) parse(in model.EventInput) (model.EventRecord, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Description = strings.TrimSpace(in.Description)
	in.Status = strings.ToLower(strings.TrimSpace(in.Status))
	if in.Status == "" {
		in.Status = model.EventStatusScheduled
	}

	f := fieldErrors{}
	requireString(f, "name", in.Name, 200)
	if len([]rune(in.Description)) > 2000 {
		f.add("description", "description must be at most 2000 characters")
	}

	var date, start, end time.Time
	var err error
	if strings.TrimSpace(in.EventDate) == "" {
		f.add("event_date", "event_date is required")
	} else if date, err = time.Parse(model.DateLayout, in.EventDate); err != nil {
		f.add("event_date", "event_date must be a valid date in YYYY-MM-DD format")
	}
	if strings.TrimSpace(in.StartTime) == "" {
		f.add("start_time", "start_time is required")
	} else if start, err = time.Parse(timeLayout, in.StartTime); err != nil {
		f.add("start_time", "start_time must be a valid time in HH:MM (24-hour) format")
	}
	if strings.TrimSpace(in.EndTime) == "" {
		f.add("end_time", "end_time is required")
	} else if end, err = time.Parse(timeLayout, in.EndTime); err != nil {
		f.add("end_time", "end_time must be a valid time in HH:MM (24-hour) format")
	}
	if in.VenueID <= 0 {
		f.add("venue_id", "venue_id is required and must be a positive integer")
	}
	if in.TotalTickets <= 0 {
		f.add("total_tickets", "total_tickets must be greater than 0")
	}
	if !contains(model.ValidEventStatuses, in.Status) {
		f.add("status", "status must be one of: "+strings.Join(model.ValidEventStatuses, ", "))
	}
	if err := f.err(); err != nil {
		return model.EventRecord{}, err
	}

	startAt := time.Date(date.Year(), date.Month(), date.Day(), start.Hour(), start.Minute(), 0, 0, s.loc)
	endAt := time.Date(date.Year(), date.Month(), date.Day(), end.Hour(), end.Minute(), 0, 0, s.loc)
	if !endAt.After(startAt) {
		return model.EventRecord{}, apperr.FieldError("end_time", "end_time must be after start_time")
	}

	return model.EventRecord{
		Name:         in.Name,
		Description:  in.Description,
		EventDate:    time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC),
		StartTime:    startAt.UTC(),
		EndTime:      endAt.UTC(),
		VenueID:      in.VenueID,
		TotalTickets: in.TotalTickets,
		Status:       in.Status,
	}, nil
}

// checkVenue enforces "an event must be associated with a valid venue" and
// "ticket capacity must not exceed venue capacity".
func checkVenue(ctx context.Context, tx repository.Store, rec model.EventRecord) error {
	v, err := tx.Venues().GetByID(ctx, rec.VenueID)
	if err != nil {
		return asReference(err, "venue_id", fmt.Sprintf("venue %d does not exist", rec.VenueID))
	}
	if rec.TotalTickets > v.MaxCapacity {
		return apperr.BusinessRule("CAPACITY_EXCEEDS_VENUE", fmt.Sprintf(
			"total_tickets (%d) cannot exceed the venue's maximum capacity (%d)", rec.TotalTickets, v.MaxCapacity))
	}
	return nil
}

func (s *eventService) Create(ctx context.Context, in model.EventInput) (*model.Event, error) {
	rec, err := s.parse(in)
	if err != nil {
		return nil, err
	}
	if !rec.StartTime.After(s.now()) {
		return nil, apperr.BusinessRule("EVENT_IN_PAST", "the event must start in the future")
	}
	if rec.Status != model.EventStatusScheduled {
		return nil, apperr.FieldError("status", "a new event must have status 'scheduled'")
	}
	if err := checkVenue(ctx, s.store, rec); err != nil {
		return nil, err
	}
	rec.AvailableTickets = rec.TotalTickets
	e, err := s.store.Events().Create(ctx, rec)
	if err != nil {
		return nil, err
	}
	return localizeEvent(e, s.loc), nil
}

func (s *eventService) Get(ctx context.Context, id int) (*model.Event, error) {
	e, err := s.store.Events().GetByID(ctx, id, true)
	if err != nil {
		return nil, err
	}
	return localizeEvent(e, s.loc), nil
}

func (s *eventService) List(ctx context.Context, f model.EventFilter) (model.Page[model.Event], error) {
	f.Pagination = f.Pagination.Normalize()
	f.Search = strings.TrimSpace(f.Search)
	f.Status = strings.ToLower(strings.TrimSpace(f.Status))
	if f.Status != "" && !contains(model.ValidEventStatuses, f.Status) {
		return model.Page[model.Event]{}, apperr.FieldError("status",
			"status must be one of: "+strings.Join(model.ValidEventStatuses, ", "))
	}
	order, err := parseSort(f.Sort, model.EventSortFields)
	if err != nil {
		return model.Page[model.Event]{}, err
	}
	f.Order = order
	if f.From != nil && f.To != nil && f.From.After(*f.To) {
		return model.Page[model.Event]{}, apperr.FieldError("from", "from must not be after to")
	}
	items, total, err := s.store.Events().List(ctx, f)
	if err != nil {
		return model.Page[model.Event]{}, err
	}
	return localizeEvents(model.NewPage(items, total, f.Pagination), s.loc), nil
}

func (s *eventService) Update(ctx context.Context, id int, in model.EventInput) (*model.Event, error) {
	rec, err := s.parse(in)
	if err != nil {
		return nil, err
	}
	var out *model.Event
	err = s.store.WithTx(ctx, func(tx repository.Store) error {
		// Lock the event so no booking changes available_tickets meanwhile.
		cur, err := tx.Events().GetForUpdate(ctx, id)
		if err != nil {
			return err
		}
		timeChanged := !cur.StartsAt.Equal(rec.StartTime) || !cur.EventDate.Equal(rec.EventDate)
		if timeChanged && rec.Status == model.EventStatusScheduled && !rec.StartTime.After(s.now()) {
			return apperr.BusinessRule("EVENT_IN_PAST", "a scheduled event cannot be moved into the past")
		}
		if err := checkVenue(ctx, tx, rec); err != nil {
			return err
		}
		booked := cur.TotalTickets - cur.AvailableTickets

		// Cancelling an event cancels all of its confirmed bookings in the
		// same transaction, so booking status always matches the event.
		if rec.Status == model.EventStatusCancelled && cur.Status != model.EventStatusCancelled {
			if _, err := tx.Bookings().CancelAllForEvent(ctx, id, s.now()); err != nil {
				return err
			}
			booked = 0
		}
		if rec.TotalTickets < booked {
			return apperr.BusinessRule("CAPACITY_BELOW_BOOKED", fmt.Sprintf(
				"total_tickets (%d) cannot be lower than tickets already booked (%d)", rec.TotalTickets, booked))
		}
		rec.AvailableTickets = rec.TotalTickets - booked
		out, err = tx.Events().Update(ctx, id, rec)
		return err
	})
	if err != nil {
		return nil, err
	}
	return localizeEvent(out, s.loc), nil
}

// parseSort turns "event_date,-name" into sort fields, rejecting unknown
// columns so clients cannot sort by arbitrary SQL.
func parseSort(raw string, allowed []string) ([]model.SortField, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	var out []model.SortField
	seen := map[string]bool{}
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		desc := strings.HasPrefix(part, "-")
		name := strings.TrimPrefix(part, "-")
		if !contains(allowed, name) {
			return nil, apperr.FieldError("sort", fmt.Sprintf(
				"cannot sort by %q; allowed: %s (prefix with - for descending)", name, strings.Join(allowed, ", ")))
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, model.SortField{Field: name, Desc: desc})
	}
	return out, nil
}

func (s *eventService) Delete(ctx context.Context, id int) error {
	return s.store.WithTx(ctx, func(tx repository.Store) error {
		if _, err := tx.Events().GetForUpdate(ctx, id); err != nil {
			return err
		}
		n, err := tx.Events().CountConfirmedBookings(ctx, id)
		if err != nil {
			return err
		}
		if n > 0 {
			return apperr.Conflict("EVENT_HAS_BOOKINGS", fmt.Sprintf(
				"event %d has %d confirmed booking(s); cancel them first", id, n))
		}
		return tx.Events().Delete(ctx, id)
	})
}
