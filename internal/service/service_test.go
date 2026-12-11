package service

import (
	"context"
	"testing"
	"time"

	"event-booking/internal/apperr"
	"event-booking/internal/model"
	"event-booking/internal/repository/memory"
)

var (
	ctx   = context.Background()
	ist   = time.FixedZone("IST", 5*3600+1800)
	fixed = time.Date(2026, 12, 11, 10, 0, 0, 0, ist)
)

type fixture struct {
	store    *memory.Store
	svc      *Services
	venue    *model.Venue
	event    *model.Event
	attendee *model.Attendee
}

func setup(t *testing.T, capacity, tickets int) *fixture {
	t.Helper()
	st := memory.NewStore()
	svc := New(st, ist, func() time.Time { return fixed })
	v, err := svc.Venues.Create(ctx, model.VenueInput{Name: "Grand Hall", Address: "MG Road, Kochi", MaxCapacity: capacity})
	must(t, err)
	e, err := svc.Events.Create(ctx, model.EventInput{Name: "Go Meetup", EventDate: "2026-12-20",
		StartTime: "18:00", EndTime: "21:00", VenueID: v.ID, TotalTickets: tickets})
	must(t, err)
	a, err := svc.Attendees.Register(ctx, model.AttendeeInput{Name: "Asha", Email: "Asha@Mail.com", PhoneNumber: "+919876543210"})
	must(t, err)
	return &fixture{store: st, svc: svc, venue: v, event: e, attendee: a}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error %s, got nil", code)
	}
	if got := apperr.Code(err); got != code {
		t.Fatalf("expected code %s, got %s (%v)", code, got, err)
	}
}

func (f *fixture) available(t *testing.T) int {
	e, err := f.svc.Events.Get(ctx, f.event.ID)
	must(t, err)
	return e.AvailableTickets
}

func TestEventCreateSetsAvailableAndTimes(t *testing.T) {
	f := setup(t, 100, 50)
	if f.event.AvailableTickets != 50 {
		t.Fatalf("available = %d, want 50", f.event.AvailableTickets)
	}
	wantStart := time.Date(2026, 12, 20, 12, 30, 0, 0, time.UTC) // 18:00 IST
	if !f.event.StartsAt.Equal(wantStart) {
		t.Fatalf("stored start = %v, want %v", f.event.StartsAt, wantStart)
	}
	// The response uses the same HH:MM format as the request.
	if f.event.StartTime != "18:00" || f.event.EndTime != "21:00" || f.event.Timezone != "IST" {
		t.Fatalf("response times = %s-%s %s, want 18:00-21:00 IST", f.event.StartTime, f.event.EndTime, f.event.Timezone)
	}
}

func TestEventValidation(t *testing.T) {
	f := setup(t, 100, 50)
	base := model.EventInput{Name: "X", EventDate: "2026-12-20", StartTime: "10:00", EndTime: "11:00",
		VenueID: f.venue.ID, TotalTickets: 10}

	cases := map[string]struct {
		mutate func(*model.EventInput)
		code   string
	}{
		"missing name":     {func(in *model.EventInput) { in.Name = " " }, "VALIDATION_FAILED"},
		"bad date":         {func(in *model.EventInput) { in.EventDate = "2026-02-30" }, "VALIDATION_FAILED"},
		"bad time":         {func(in *model.EventInput) { in.StartTime = "25:00" }, "VALIDATION_FAILED"},
		"end before start": {func(in *model.EventInput) { in.EndTime = "09:00" }, "VALIDATION_FAILED"},
		"negative tickets": {func(in *model.EventInput) { in.TotalTickets = -5 }, "VALIDATION_FAILED"},
		"bad status":       {func(in *model.EventInput) { in.Status = "open" }, "VALIDATION_FAILED"},
		"past date":        {func(in *model.EventInput) { in.EventDate = "2026-12-01" }, "EVENT_IN_PAST"},
		"unknown venue":    {func(in *model.EventInput) { in.VenueID = 999 }, "INVALID_REFERENCE"},
		"exceeds venue":    {func(in *model.EventInput) { in.TotalTickets = 101 }, "CAPACITY_EXCEEDS_VENUE"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			in := base
			tc.mutate(&in)
			_, err := f.svc.Events.Create(ctx, in)
			wantCode(t, err, tc.code)
		})
	}
}

func TestAttendeeValidationAndDuplicateEmail(t *testing.T) {
	f := setup(t, 100, 50)
	if f.attendee.Email != "asha@mail.com" {
		t.Fatalf("email not normalised: %s", f.attendee.Email)
	}
	_, err := f.svc.Attendees.Register(ctx, model.AttendeeInput{Name: "Asha 2", Email: "ASHA@mail.com ", PhoneNumber: "9876543210"})
	wantCode(t, err, "DUPLICATE_EMAIL")

	_, err = f.svc.Attendees.Register(ctx, model.AttendeeInput{Name: "Ravi", Email: "not-an-email", PhoneNumber: "9876543210"})
	wantCode(t, err, "VALIDATION_FAILED")

	_, err = f.svc.Attendees.Register(ctx, model.AttendeeInput{Name: "", Email: "", PhoneNumber: ""})
	e, _ := apperr.As(err)
	if e == nil || len(e.Fields) != 3 {
		t.Fatalf("expected 3 field errors, got %v", err)
	}
}

func TestBookingDecrementsAndCancelRestores(t *testing.T) {
	f := setup(t, 100, 10)
	b, err := f.svc.Bookings.Book(ctx, model.BookingInput{AttendeeID: f.attendee.ID, EventID: f.event.ID, NumberOfTickets: 4})
	must(t, err)
	if got := f.available(t); got != 6 {
		t.Fatalf("available after booking = %d, want 6", got)
	}
	cb, err := f.svc.Bookings.Cancel(ctx, b.ID)
	must(t, err)
	if cb.Status != model.BookingStatusCancelled || cb.CancelledAt == nil {
		t.Fatalf("booking not cancelled: %+v", cb)
	}
	if got := f.available(t); got != 10 {
		t.Fatalf("available after cancel = %d, want 10", got)
	}
	_, err = f.svc.Bookings.Cancel(ctx, b.ID)
	wantCode(t, err, "BOOKING_ALREADY_CANCELLED")
	if got := f.available(t); got != 10 {
		t.Fatalf("double cancel changed availability: %d", got)
	}
}

func TestBookingRules(t *testing.T) {
	f := setup(t, 100, 5)
	in := model.BookingInput{AttendeeID: f.attendee.ID, EventID: f.event.ID, NumberOfTickets: 6}
	_, err := f.svc.Bookings.Book(ctx, in)
	wantCode(t, err, "INSUFFICIENT_TICKETS")

	in.NumberOfTickets = -1
	_, err = f.svc.Bookings.Book(ctx, in)
	wantCode(t, err, "VALIDATION_FAILED")

	_, err = f.svc.Bookings.Book(ctx, model.BookingInput{AttendeeID: 999, EventID: f.event.ID, NumberOfTickets: 1})
	wantCode(t, err, "INVALID_REFERENCE")
	_, err = f.svc.Bookings.Book(ctx, model.BookingInput{AttendeeID: f.attendee.ID, EventID: 999, NumberOfTickets: 1})
	wantCode(t, err, "INVALID_REFERENCE")

	in.NumberOfTickets = 5
	_, err = f.svc.Bookings.Book(ctx, in)
	must(t, err)
	in.NumberOfTickets = 1
	_, err = f.svc.Bookings.Book(ctx, in)
	wantCode(t, err, "SOLD_OUT")

	full, err := f.svc.Reports.FullEvents(ctx, model.Pagination{})
	must(t, err)
	if full.Pagination.Total != 1 {
		t.Fatalf("full events = %d, want 1", full.Pagination.Total)
	}
}

func TestBookingRollsBackOnFailure(t *testing.T) {
	f := setup(t, 100, 10)
	f.store.FailNext("create_booking") // fail after tickets were decremented
	_, err := f.svc.Bookings.Book(ctx, model.BookingInput{AttendeeID: f.attendee.ID, EventID: f.event.ID, NumberOfTickets: 3})
	wantCode(t, err, "INTERNAL_ERROR")
	if got := f.available(t); got != 10 {
		t.Fatalf("transaction not rolled back: available = %d, want 10", got)
	}
}

func TestEventUpdateKeepsBookedTickets(t *testing.T) {
	f := setup(t, 100, 10)
	_, err := f.svc.Bookings.Book(ctx, model.BookingInput{AttendeeID: f.attendee.ID, EventID: f.event.ID, NumberOfTickets: 4})
	must(t, err)
	in := model.EventInput{Name: "Go Meetup", EventDate: "2026-12-20", StartTime: "18:00", EndTime: "21:00",
		VenueID: f.venue.ID, TotalTickets: 3}
	_, err = f.svc.Events.Update(ctx, f.event.ID, in)
	wantCode(t, err, "CAPACITY_BELOW_BOOKED")

	in.TotalTickets = 20
	e, err := f.svc.Events.Update(ctx, f.event.ID, in)
	must(t, err)
	if e.AvailableTickets != 16 {
		t.Fatalf("available = %d, want 16", e.AvailableTickets)
	}
	err = f.svc.Events.Delete(ctx, f.event.ID)
	wantCode(t, err, "EVENT_HAS_BOOKINGS")
}

func TestVenueRules(t *testing.T) {
	f := setup(t, 100, 50)
	_, err := f.svc.Venues.Create(ctx, model.VenueInput{Name: "grand hall", Address: "x", MaxCapacity: 10})
	wantCode(t, err, "DUPLICATE_VENUE")
	_, err = f.svc.Venues.Update(ctx, f.venue.ID, model.VenueInput{Name: "Grand Hall", Address: "x", MaxCapacity: 40})
	wantCode(t, err, "CAPACITY_BELOW_EVENT_TICKETS")
	err = f.svc.Venues.Delete(ctx, f.venue.ID)
	wantCode(t, err, "VENUE_HAS_EVENTS")
	_, err = f.svc.Venues.Get(ctx, 12345)
	wantCode(t, err, "NOT_FOUND")
}

func TestTopAttendeesReturnsTies(t *testing.T) {
	f := setup(t, 100, 50)
	b, err := f.svc.Attendees.Register(ctx, model.AttendeeInput{Name: "Ravi", Email: "ravi@mail.com", PhoneNumber: "9876543211"})
	must(t, err)
	c, err := f.svc.Attendees.Register(ctx, model.AttendeeInput{Name: "Meera", Email: "meera@mail.com", PhoneNumber: "9876543212"})
	must(t, err)
	for _, x := range []struct{ id, n int }{{f.attendee.ID, 5}, {b.ID, 5}, {c.ID, 2}} {
		_, err := f.svc.Bookings.Book(ctx, model.BookingInput{AttendeeID: x.id, EventID: f.event.ID, NumberOfTickets: x.n})
		must(t, err)
	}
	top, err := f.svc.Reports.TopAttendees(ctx)
	must(t, err)
	if top.MaxTickets != 5 || len(top.Attendees) != 2 {
		t.Fatalf("top = %+v", top)
	}
}

func TestBusinessRuleErrorsAre400(t *testing.T) {
	f := setup(t, 100, 50)
	_, err := f.svc.Events.Create(ctx, model.EventInput{Name: "Big", EventDate: "2026-12-20", StartTime: "10:00",
		EndTime: "11:00", VenueID: f.venue.ID, TotalTickets: 500})
	if !apperr.IsKind(err, apperr.KindValidation) {
		t.Fatalf("capacity rule should be a 400 validation error, got %v", err)
	}
}

func TestBookingResponseHasLocalTimes(t *testing.T) {
	f := setup(t, 100, 10)
	b, err := f.svc.Bookings.Book(ctx, model.BookingInput{AttendeeID: f.attendee.ID, EventID: f.event.ID, NumberOfTickets: 1})
	must(t, err)
	got, err := f.svc.Bookings.Get(ctx, b.ID)
	must(t, err)
	if got.Event == nil || got.Event.StartTime != "18:00" {
		t.Fatalf("booking.event.start_time = %q, want 18:00", got.Event.StartTime)
	}
}

func TestCancellingEventCancelsBookings(t *testing.T) {
	f := setup(t, 100, 10)
	b, err := f.svc.Bookings.Book(ctx, model.BookingInput{AttendeeID: f.attendee.ID, EventID: f.event.ID, NumberOfTickets: 4})
	must(t, err)
	e, err := f.svc.Events.Update(ctx, f.event.ID, model.EventInput{Name: "Go Meetup", EventDate: "2026-12-20",
		StartTime: "18:00", EndTime: "21:00", VenueID: f.venue.ID, TotalTickets: 10, Status: "cancelled"})
	must(t, err)
	if e.AvailableTickets != 10 || e.Status != model.EventStatusCancelled {
		t.Fatalf("event after cancel: available=%d status=%s", e.AvailableTickets, e.Status)
	}
	got, err := f.svc.Bookings.Get(ctx, b.ID)
	must(t, err)
	if got.Status != model.BookingStatusCancelled {
		t.Fatalf("booking status = %s, want cancelled", got.Status)
	}
	_, err = f.svc.Bookings.Book(ctx, model.BookingInput{AttendeeID: f.attendee.ID, EventID: f.event.ID, NumberOfTickets: 1})
	wantCode(t, err, "EVENT_NOT_OPEN")
}

func TestEventSortValidation(t *testing.T) {
	f := setup(t, 100, 10)
	_, err := f.svc.Events.List(ctx, model.EventFilter{Sort: "-event_date,name"})
	must(t, err)
	_, err = f.svc.Events.List(ctx, model.EventFilter{Sort: "password"})
	wantCode(t, err, "VALIDATION_FAILED")
}
