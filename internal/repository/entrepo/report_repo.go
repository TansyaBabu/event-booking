package entrepo

import (
	"context"

	"event-booking/ent"
	"event-booking/ent/attendee"
	"event-booking/ent/booking"
	"event-booking/ent/event"
	"event-booking/internal/model"
)

type reportRepo struct {
	c *ent.Client
}

// groupRow receives one row of a GROUP BY query. The json tags match the
// column names Ent gives to the aggregates (sum, count).
type groupRow struct {
	ID    int `json:"id"`
	Sum   int `json:"sum"`
	Count int `json:"count"`
}

// TicketsPerEvent:
//
//	SELECT event_id, SUM(number_of_tickets), COUNT(*) FROM bookings
//	WHERE status = 'confirmed' GROUP BY event_id
//
// merged with every event, so events without bookings show 0.
func (r *reportRepo) TicketsPerEvent(ctx context.Context) ([]model.EventTicketSummary, error) {
	var rows []struct {
		EventID int `json:"event_id"`
		Sum     int `json:"sum"`
		Count   int `json:"count"`
	}
	err := r.c.Booking.Query().
		Where(booking.StatusEQ(booking.StatusConfirmed)).
		GroupBy(booking.FieldEventID).
		Aggregate(ent.Sum(booking.FieldNumberOfTickets), ent.Count()).
		Scan(ctx, &rows)
	if err != nil {
		return nil, mapErr(err, "booking", 0)
	}
	booked := make(map[int]groupRow, len(rows))
	for _, row := range rows {
		booked[row.EventID] = groupRow{ID: row.EventID, Sum: row.Sum, Count: row.Count}
	}

	events, err := r.c.Event.Query().
		Order(ent.Asc(event.FieldEventDate), ent.Asc(event.FieldID)).
		All(ctx)
	if err != nil {
		return nil, mapErr(err, "event", 0)
	}
	out := make([]model.EventTicketSummary, 0, len(events))
	for _, e := range events {
		g := booked[e.ID]
		out = append(out, model.EventTicketSummary{
			EventID:           e.ID,
			EventName:         e.Name,
			EventDate:         model.Date{Time: e.EventDate.UTC()},
			Status:            string(e.Status),
			TotalTickets:      e.TotalTickets,
			AvailableTickets:  e.AvailableTickets,
			BookedTickets:     g.Sum,
			ConfirmedBookings: g.Count,
		})
	}
	return out, nil
}

// AttendeeTicketTotals:
//
//	SELECT attendee_id, SUM(number_of_tickets), COUNT(*) FROM bookings
//	WHERE status = 'confirmed' GROUP BY attendee_id
func (r *reportRepo) AttendeeTicketTotals(ctx context.Context) ([]model.AttendeeTicketTotal, error) {
	var rows []struct {
		AttendeeID int `json:"attendee_id"`
		Sum        int `json:"sum"`
		Count      int `json:"count"`
	}
	err := r.c.Booking.Query().
		Where(booking.StatusEQ(booking.StatusConfirmed)).
		GroupBy(booking.FieldAttendeeID).
		Aggregate(ent.Sum(booking.FieldNumberOfTickets), ent.Count()).
		Scan(ctx, &rows)
	if err != nil {
		return nil, mapErr(err, "booking", 0)
	}
	if len(rows) == 0 {
		return []model.AttendeeTicketTotal{}, nil
	}
	ids := make([]int, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.AttendeeID)
	}
	attendees, err := r.c.Attendee.Query().Where(attendee.IDIn(ids...)).All(ctx)
	if err != nil {
		return nil, mapErr(err, "attendee", 0)
	}
	byID := make(map[int]*ent.Attendee, len(attendees))
	for _, a := range attendees {
		byID[a.ID] = a
	}
	out := make([]model.AttendeeTicketTotal, 0, len(rows))
	for _, row := range rows {
		a, ok := byID[row.AttendeeID]
		if !ok {
			continue
		}
		out = append(out, model.AttendeeTicketTotal{
			Attendee:     *toAttendee(a),
			TotalTickets: row.Sum,
			BookingCount: row.Count,
		})
	}
	return out, nil
}
