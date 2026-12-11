// Package memory is an in-memory implementation of the repository
// interfaces. It is used by the service and HTTP tests so they run without
// a database, and it shows that the service layer depends only on the
// repository interfaces, never on Ent.
package memory

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"event-booking/internal/apperr"
	"event-booking/internal/model"
	"event-booking/internal/repository"
)

// Store is an in-memory repository.Store. WithTx takes a global lock (like
// SELECT ... FOR UPDATE serialising writers) and restores a snapshot when
// the function fails (like ROLLBACK). Reads outside WithTx take the same
// lock, so the store is safe for parallel use.
type Store struct {
	mu       *sync.Mutex
	data     *data
	failNext string // name of an operation that should fail once
	inTx     bool
}

type data struct {
	nextID    int
	venues    map[int]model.Venue
	events    map[int]model.Event
	attendees map[int]model.Attendee
	bookings  map[int]model.Booking
}

func NewStore() *Store {
	return &Store{mu: &sync.Mutex{}, data: &data{
		venues: map[int]model.Venue{}, events: map[int]model.Event{},
		attendees: map[int]model.Attendee{}, bookings: map[int]model.Booking{},
	}}
}

func (d *data) clone() *data {
	c := &data{nextID: d.nextID, venues: map[int]model.Venue{}, events: map[int]model.Event{},
		attendees: map[int]model.Attendee{}, bookings: map[int]model.Booking{}}
	for k, v := range d.venues {
		c.venues[k] = v
	}
	for k, v := range d.events {
		c.events[k] = v
	}
	for k, v := range d.attendees {
		c.attendees[k] = v
	}
	for k, v := range d.bookings {
		c.bookings[k] = v
	}
	return c
}

func (d *data) id() int { d.nextID++; return d.nextID }

func (s *Store) Venues() repository.VenueRepository       { return venues{s} }
func (s *Store) Events() repository.EventRepository       { return events{s} }
func (s *Store) Attendees() repository.AttendeeRepository { return attendees{s} }
func (s *Store) Bookings() repository.BookingRepository   { return bookings{s} }
func (s *Store) Reports() repository.ReportRepository     { return reports{s} }

func (s *Store) WithTx(ctx context.Context, fn func(repository.Store) error) error {
	if s.inTx {
		return fn(s)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot := s.data.clone()
	tx := &Store{mu: s.mu, data: s.data, failNext: s.failNext, inTx: true}
	err := fn(tx)
	s.failNext = tx.failNext
	if err != nil {
		*s.data = *snapshot // rollback
	}
	return err
}

// FailNext makes the next call of op ("adjust" or "create_booking") fail
// with an internal error. Tests use it to prove rollbacks.
func (s *Store) FailNext(op string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failNext = op
}

// lock serialises calls made outside a transaction. Inside WithTx the
// global lock is already held.
func (s *Store) lock() func() {
	if s.inTx {
		return func() {}
	}
	s.mu.Lock()
	return s.mu.Unlock
}

func (s *Store) shouldFail(op string) error {
	if s.failNext == op {
		s.failNext = ""
		return apperr.Internal(context.DeadlineExceeded)
	}
	return nil
}

// ---- venues ----
type venues struct{ s *Store }

func (r venues) Create(_ context.Context, in model.VenueInput) (*model.Venue, error) {
	defer r.s.lock()()
	v := model.Venue{ID: r.s.data.id(), Name: in.Name, Address: in.Address, MaxCapacity: in.MaxCapacity}
	r.s.data.venues[v.ID] = v
	return &v, nil
}
func (r venues) GetByID(_ context.Context, id int) (*model.Venue, error) {
	defer r.s.lock()()
	v, ok := r.s.data.venues[id]
	if !ok {
		return nil, apperr.NotFound("venue", id)
	}
	return &v, nil
}
func (r venues) List(_ context.Context, f model.VenueFilter) ([]model.Venue, int, error) {
	defer r.s.lock()()
	var out []model.Venue
	for _, v := range r.s.data.venues {
		if f.Search == "" || strings.Contains(strings.ToLower(v.Name), strings.ToLower(f.Search)) {
			out = append(out, v)
		}
	}
	return out, len(out), nil
}
func (r venues) Update(_ context.Context, id int, in model.VenueInput) (*model.Venue, error) {
	defer r.s.lock()()
	v := r.s.data.venues[id]
	v.Name, v.Address, v.MaxCapacity = in.Name, in.Address, in.MaxCapacity
	r.s.data.venues[id] = v
	return &v, nil
}
func (r venues) Delete(_ context.Context, id int) error { delete(r.s.data.venues, id); return nil }
func (r venues) NameExists(_ context.Context, name string, ex int) (bool, error) {
	defer r.s.lock()()
	for _, v := range r.s.data.venues {
		if strings.EqualFold(v.Name, name) && v.ID != ex {
			return true, nil
		}
	}
	return false, nil
}
func (r venues) CountEvents(_ context.Context, id int) (int, error) {
	defer r.s.lock()()
	n := 0
	for _, e := range r.s.data.events {
		if e.VenueID == id {
			n++
		}
	}
	return n, nil
}
func (r venues) MaxEventTickets(_ context.Context, id int) (int, error) {
	defer r.s.lock()()
	m := 0
	for _, e := range r.s.data.events {
		if e.VenueID == id && e.Status != model.EventStatusCancelled && e.TotalTickets > m {
			m = e.TotalTickets
		}
	}
	return m, nil
}

// ---- events ----
type events struct{ s *Store }

func recToEvent(id int, rec model.EventRecord) model.Event {
	return model.Event{ID: id, Name: rec.Name, Description: rec.Description,
		EventDate: model.Date{Time: rec.EventDate}, StartsAt: rec.StartTime, EndsAt: rec.EndTime,
		VenueID: rec.VenueID, TotalTickets: rec.TotalTickets, AvailableTickets: rec.AvailableTickets,
		BookedTickets: rec.TotalTickets - rec.AvailableTickets, Status: rec.Status}
}
func (r events) Create(_ context.Context, rec model.EventRecord) (*model.Event, error) {
	defer r.s.lock()()
	e := recToEvent(r.s.data.id(), rec)
	r.s.data.events[e.ID] = e
	return &e, nil
}
func (r events) GetByID(_ context.Context, id int, _ bool) (*model.Event, error) {
	defer r.s.lock()()
	e, ok := r.s.data.events[id]
	if !ok {
		return nil, apperr.NotFound("event", id)
	}
	return &e, nil
}
func (r events) GetForUpdate(ctx context.Context, id int) (*model.Event, error) {
	return r.GetByID(ctx, id, false)
}
func (r events) List(_ context.Context, f model.EventFilter) ([]model.Event, int, error) {
	defer r.s.lock()()
	var out []model.Event
	for _, e := range r.s.data.events {
		if f.Search != "" && !strings.Contains(strings.ToLower(e.Name), strings.ToLower(f.Search)) {
			continue
		}
		if f.Status != "" && e.Status != f.Status {
			continue
		}
		if f.Date != nil && !e.EventDate.Equal(*f.Date) {
			continue
		}
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, len(out), nil
}
func (r events) Update(_ context.Context, id int, rec model.EventRecord) (*model.Event, error) {
	defer r.s.lock()()
	e := recToEvent(id, rec)
	r.s.data.events[id] = e
	return &e, nil
}
func (r events) Delete(_ context.Context, id int) error { delete(r.s.data.events, id); return nil }
func (r events) AdjustAvailableTickets(_ context.Context, id, delta int) error {
	defer r.s.lock()()
	if err := r.s.shouldFail("adjust"); err != nil {
		return err
	}
	e := r.s.data.events[id]
	if e.AvailableTickets+delta < 0 {
		return apperr.Conflict("INSUFFICIENT_TICKETS", "not enough tickets")
	}
	if e.AvailableTickets+delta > e.TotalTickets {
		return apperr.Conflict("CHECK_VIOLATION", "available > total")
	}
	e.AvailableTickets += delta
	e.BookedTickets = e.TotalTickets - e.AvailableTickets
	r.s.data.events[id] = e
	return nil
}
func (r events) CountConfirmedBookings(_ context.Context, id int) (int, error) {
	defer r.s.lock()()
	n := 0
	for _, b := range r.s.data.bookings {
		if b.EventID == id && b.Status == model.BookingStatusConfirmed {
			n++
		}
	}
	return n, nil
}
func (r events) filter(keep func(model.Event) bool) ([]model.Event, int, error) {
	var out []model.Event
	for _, e := range r.s.data.events {
		if keep(e) {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, len(out), nil
}
func (r events) ListUpcoming(_ context.Context, today time.Time, _ model.Pagination) ([]model.Event, int, error) {
	defer r.s.lock()()
	return r.filter(func(e model.Event) bool {
		return !e.EventDate.Before(today) && e.Status == model.EventStatusScheduled
	})
}
func (r events) ListWithAvailableTickets(_ context.Context, today time.Time, _ model.Pagination) ([]model.Event, int, error) {
	defer r.s.lock()()
	return r.filter(func(e model.Event) bool {
		return !e.EventDate.Before(today) && e.Status == model.EventStatusScheduled && e.AvailableTickets > 0
	})
}
func (r events) ListFull(_ context.Context, _ model.Pagination) ([]model.Event, int, error) {
	defer r.s.lock()()
	return r.filter(func(e model.Event) bool {
		return e.AvailableTickets == 0 && e.Status != model.EventStatusCancelled
	})
}

// ---- attendees ----
type attendees struct{ s *Store }

func (r attendees) Create(_ context.Context, in model.AttendeeInput) (*model.Attendee, error) {
	defer r.s.lock()()
	a := model.Attendee{ID: r.s.data.id(), Name: in.Name, Email: in.Email, PhoneNumber: in.PhoneNumber}
	r.s.data.attendees[a.ID] = a
	return &a, nil
}
func (r attendees) GetByID(_ context.Context, id int) (*model.Attendee, error) {
	defer r.s.lock()()
	a, ok := r.s.data.attendees[id]
	if !ok {
		return nil, apperr.NotFound("attendee", id)
	}
	return &a, nil
}
func (r attendees) List(_ context.Context, _ model.AttendeeFilter) ([]model.Attendee, int, error) {
	defer r.s.lock()()
	var out []model.Attendee
	for _, a := range r.s.data.attendees {
		out = append(out, a)
	}
	return out, len(out), nil
}
func (r attendees) Update(_ context.Context, id int, in model.AttendeeInput) (*model.Attendee, error) {
	defer r.s.lock()()
	a := r.s.data.attendees[id]
	a.Name, a.Email, a.PhoneNumber = in.Name, in.Email, in.PhoneNumber
	r.s.data.attendees[id] = a
	return &a, nil
}
func (r attendees) EmailExists(_ context.Context, email string, ex int) (bool, error) {
	defer r.s.lock()()
	for _, a := range r.s.data.attendees {
		if a.Email == email && a.ID != ex {
			return true, nil
		}
	}
	return false, nil
}

// ---- bookings ----
type bookings struct{ s *Store }

func (r bookings) Create(_ context.Context, in model.BookingInput) (*model.Booking, error) {
	defer r.s.lock()()
	if err := r.s.shouldFail("create_booking"); err != nil {
		return nil, err
	}
	b := model.Booking{ID: r.s.data.id(), AttendeeID: in.AttendeeID, EventID: in.EventID,
		NumberOfTickets: in.NumberOfTickets, Status: model.BookingStatusConfirmed}
	r.s.data.bookings[b.ID] = b
	return &b, nil
}
func (r bookings) GetByID(_ context.Context, id int) (*model.Booking, error) {
	defer r.s.lock()()
	b, ok := r.s.data.bookings[id]
	if !ok {
		return nil, apperr.NotFound("booking", id)
	}
	if e, ok := r.s.data.events[b.EventID]; ok { // mimic eager loading
		b.Event = &e
	}
	return &b, nil
}
func (r bookings) GetForUpdate(ctx context.Context, id int) (*model.Booking, error) {
	return r.GetByID(ctx, id)
}
func (r bookings) MarkCancelled(_ context.Context, id int, at time.Time) error {
	defer r.s.lock()()
	b := r.s.data.bookings[id]
	b.Status, b.CancelledAt = model.BookingStatusCancelled, &at
	r.s.data.bookings[id] = b
	return nil
}
func (r bookings) CancelAllForEvent(_ context.Context, eventID int, at time.Time) (int, error) {
	defer r.s.lock()()
	n := 0
	for id, b := range r.s.data.bookings {
		if b.EventID == eventID && b.Status == model.BookingStatusConfirmed {
			b.Status, b.CancelledAt = model.BookingStatusCancelled, &at
			r.s.data.bookings[id] = b
			n++
		}
	}
	return n, nil
}
func (r bookings) List(_ context.Context, f model.BookingFilter) ([]model.Booking, int, error) {
	defer r.s.lock()()
	var out []model.Booking
	for _, b := range r.s.data.bookings {
		if (f.EventID == 0 || b.EventID == f.EventID) && (f.AttendeeID == 0 || b.AttendeeID == f.AttendeeID) &&
			(f.Status == "" || b.Status == f.Status) {
			out = append(out, b)
		}
	}
	return out, len(out), nil
}

// ---- reports ----
type reports struct{ s *Store }

func (r reports) TicketsPerEvent(_ context.Context) ([]model.EventTicketSummary, error) {
	defer r.s.lock()()
	return nil, nil
}
func (r reports) AttendeeTicketTotals(_ context.Context) ([]model.AttendeeTicketTotal, error) {
	defer r.s.lock()()
	sum := map[int]int{}
	for _, b := range r.s.data.bookings {
		if b.Status == model.BookingStatusConfirmed {
			sum[b.AttendeeID] += b.NumberOfTickets
		}
	}
	var out []model.AttendeeTicketTotal
	for id, t := range sum {
		out = append(out, model.AttendeeTicketTotal{Attendee: r.s.data.attendees[id], TotalTickets: t})
	}
	return out, nil
}
