package entrepo

import (
	"event-booking/ent"
	"event-booking/internal/model"
)

// Mappers convert generated Ent entities into the shared model structs.

func toVenue(v *ent.Venue) *model.Venue {
	if v == nil {
		return nil
	}
	return &model.Venue{
		ID: v.ID, Name: v.Name, Address: v.Address, MaxCapacity: v.MaxCapacity,
		CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt,
	}
}

func toEvent(e *ent.Event) *model.Event {
	if e == nil {
		return nil
	}
	return &model.Event{
		ID:               e.ID,
		Name:             e.Name,
		Description:      e.Description,
		EventDate:        model.Date{Time: e.EventDate.UTC()},
		StartsAt:         e.StartTime.UTC(),
		EndsAt:           e.EndTime.UTC(),
		VenueID:          e.VenueID,
		Venue:            toVenue(e.Edges.Venue), // set only when eager loaded
		TotalTickets:     e.TotalTickets,
		AvailableTickets: e.AvailableTickets,
		BookedTickets:    e.TotalTickets - e.AvailableTickets,
		Status:           string(e.Status),
		CreatedAt:        e.CreatedAt,
		UpdatedAt:        e.UpdatedAt,
	}
}

func toEvents(list []*ent.Event) []model.Event {
	out := make([]model.Event, 0, len(list))
	for _, e := range list {
		out = append(out, *toEvent(e))
	}
	return out
}

func toAttendee(a *ent.Attendee) *model.Attendee {
	if a == nil {
		return nil
	}
	return &model.Attendee{
		ID: a.ID, Name: a.Name, Email: a.Email, PhoneNumber: a.PhoneNumber,
		RegisteredAt: a.RegisteredAt, UpdatedAt: a.UpdatedAt,
	}
}

func toBooking(b *ent.Booking) *model.Booking {
	if b == nil {
		return nil
	}
	return &model.Booking{
		ID:              b.ID,
		AttendeeID:      b.AttendeeID,
		EventID:         b.EventID,
		NumberOfTickets: b.NumberOfTickets,
		BookingDate:     b.BookingDate,
		Status:          string(b.Status),
		CancelledAt:     b.CancelledAt,
		Attendee:        toAttendee(b.Edges.Attendee),
		Event:           toEvent(b.Edges.Event),
		UpdatedAt:       b.UpdatedAt,
	}
}
