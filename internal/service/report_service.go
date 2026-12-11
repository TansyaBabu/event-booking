package service

import (
	"context"
	"time"

	"event-booking/internal/model"
	"event-booking/internal/repository"
)

// ReportService implements the "required queries" of the assessment.
type ReportService interface {
	UpcomingEvents(ctx context.Context, p model.Pagination) (model.Page[model.Event], error)
	EventsWithAvailableTickets(ctx context.Context, p model.Pagination) (model.Page[model.Event], error)
	FullEvents(ctx context.Context, p model.Pagination) (model.Page[model.Event], error)
	TicketsPerEvent(ctx context.Context) ([]model.EventTicketSummary, error)
	TopAttendees(ctx context.Context) (*model.TopAttendees, error)
}

type reportService struct {
	store repository.Store
	loc   *time.Location
	now   Clock
}

func NewReportService(store repository.Store, loc *time.Location, clock Clock) ReportService {
	return &reportService{store: store, loc: loc, now: clock}
}

func (s *reportService) UpcomingEvents(ctx context.Context, p model.Pagination) (model.Page[model.Event], error) {
	p = p.Normalize()
	items, total, err := s.store.Events().ListUpcoming(ctx, today(s.now, s.loc), p)
	if err != nil {
		return model.Page[model.Event]{}, err
	}
	return localizeEvents(model.NewPage(items, total, p), s.loc), nil
}

func (s *reportService) EventsWithAvailableTickets(ctx context.Context, p model.Pagination) (model.Page[model.Event], error) {
	p = p.Normalize()
	items, total, err := s.store.Events().ListWithAvailableTickets(ctx, today(s.now, s.loc), p)
	if err != nil {
		return model.Page[model.Event]{}, err
	}
	return localizeEvents(model.NewPage(items, total, p), s.loc), nil
}

func (s *reportService) FullEvents(ctx context.Context, p model.Pagination) (model.Page[model.Event], error) {
	p = p.Normalize()
	items, total, err := s.store.Events().ListFull(ctx, p)
	if err != nil {
		return model.Page[model.Event]{}, err
	}
	return localizeEvents(model.NewPage(items, total, p), s.loc), nil
}

func (s *reportService) TicketsPerEvent(ctx context.Context) ([]model.EventTicketSummary, error) {
	return s.store.Reports().TicketsPerEvent(ctx)
}

// TopAttendees returns every attendee whose confirmed ticket total equals
// the highest total (ties are all returned).
func (s *reportService) TopAttendees(ctx context.Context) (*model.TopAttendees, error) {
	totals, err := s.store.Reports().AttendeeTicketTotals(ctx)
	if err != nil {
		return nil, err
	}
	out := &model.TopAttendees{Attendees: []model.AttendeeTicketTotal{}}
	for _, t := range totals {
		switch {
		case t.TotalTickets > out.MaxTickets:
			out.MaxTickets = t.TotalTickets
			out.Attendees = []model.AttendeeTicketTotal{t}
		case t.TotalTickets == out.MaxTickets && t.TotalTickets > 0:
			out.Attendees = append(out.Attendees, t)
		}
	}
	return out, nil
}
