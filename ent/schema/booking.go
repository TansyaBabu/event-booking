package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Booking holds the schema definition for the Booking entity (table: bookings).
type Booking struct {
	ent.Schema
}

func (Booking) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (Booking) Fields() []ent.Field {
	return []ent.Field{
		field.Int("attendee_id"),
		field.Int("event_id"),
		field.Int("number_of_tickets").
			Positive(),
		field.Time("booking_date").
			Default(time.Now).
			Immutable().
			Annotations(entsql.DefaultExpr("CURRENT_TIMESTAMP")),
		field.Enum("status").
			Values("confirmed", "cancelled").
			Default("confirmed"),
		field.Time("cancelled_at").
			Optional().
			Nillable(),
	}
}

func (Booking) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("attendee", Attendee.Type).
			Ref("bookings").
			Field("attendee_id").
			Unique().
			Required(),
		edge.From("event", Event.Type).
			Ref("bookings").
			Field("event_id").
			Unique().
			Required(),
	}
}

func (Booking) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("attendee_id"),
		index.Fields("event_id", "status"),
	}
}

func (Booking) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Checks(map[string]string{
			"bookings_tickets_positive": "number_of_tickets > 0",
			"bookings_status_valid":     "status IN ('confirmed', 'cancelled')",
			"bookings_cancelled_at_set": "(status = 'cancelled') = (cancelled_at IS NOT NULL)",
		}),
	}
}
