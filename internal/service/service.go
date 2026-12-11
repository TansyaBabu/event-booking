// Package service holds all business rules. It depends only on the model,
// apperr and repository interfaces: no Gin, no Ent, no SQL.
package service

import (
	"strconv"
	"strings"
	"time"

	"event-booking/internal/apperr"
	"event-booking/internal/model"
	"event-booking/internal/repository"
)

// Clock returns the current time; tests replace it with a fixed time.
type Clock func() time.Time

// Services bundles every service so the router can wire handlers.
type Services struct {
	Venues    VenueService
	Events    EventService
	Attendees AttendeeService
	Bookings  BookingService
	Reports   ReportService
}

// New builds all services on top of a repository.Store.
func New(store repository.Store, loc *time.Location, clock Clock) *Services {
	if clock == nil {
		clock = time.Now
	}
	if loc == nil {
		loc = time.UTC
	}
	return &Services{
		Venues:    NewVenueService(store),
		Events:    NewEventService(store, loc, clock),
		Attendees: NewAttendeeService(store),
		Bookings:  NewBookingService(store, loc, clock),
		Reports:   NewReportService(store, loc, clock),
	}
}

// fieldErrors collects validation messages per field.
type fieldErrors map[string]string

func (f fieldErrors) add(field, msg string) {
	if _, exists := f[field]; !exists {
		f[field] = msg
	}
}

func (f fieldErrors) err() error {
	if len(f) == 0 {
		return nil
	}
	return apperr.Validation("one or more fields are invalid", f)
}

func requireString(f fieldErrors, field, value string, max int) {
	switch {
	case strings.TrimSpace(value) == "":
		f.add(field, field+" is required")
	case len([]rune(value)) > max:
		f.add(field, field+" must be at most "+strconv.Itoa(max)+" characters")
	}
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

// asReference turns "X not found" into a 400 INVALID_REFERENCE on field.
func asReference(err error, field, message string) error {
	if apperr.IsKind(err, apperr.KindNotFound) {
		return apperr.InvalidReference(field, message)
	}
	return err
}

// today returns the current calendar date (midnight UTC) in loc.
func today(clock Clock, loc *time.Location) time.Time {
	n := clock().In(loc)
	return time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)
}

// localizeEvent / localizeEvents format event times for responses.
func localizeEvent(e *model.Event, loc *time.Location) *model.Event {
	e.Localize(loc)
	return e
}

func localizeEvents(p model.Page[model.Event], loc *time.Location) model.Page[model.Event] {
	for i := range p.Items {
		p.Items[i].Localize(loc)
	}
	return p
}
