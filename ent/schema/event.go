package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Event holds the schema definition for the Event entity (table: events).
type Event struct {
	ent.Schema
}

func (Event) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (Event) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			NotEmpty().
			MaxLen(200).
			SchemaType(map[string]string{dialect.Postgres: "varchar(200)"}),
		field.Text("description").
			Default(""),
		// Stored as a PostgreSQL DATE (no time part).
		field.Time("event_date").
			SchemaType(map[string]string{dialect.Postgres: "date"}),
		// Full timestamps (TIMESTAMPTZ) so that end_time > start_time can be
		// checked by the database.
		field.Time("start_time"),
		field.Time("end_time"),
		field.Int("venue_id"),
		field.Int("total_tickets").
			Positive(),
		field.Int("available_tickets").
			NonNegative(),
		field.Enum("status").
			Values("scheduled", "cancelled", "completed").
			Default("scheduled"),
	}
}

func (Event) Edges() []ent.Edge {
	return []ent.Edge{
		// Many events belong to one venue. The edge is bound to venue_id,
		// which becomes the foreign key column.
		edge.From("venue", Venue.Type).
			Ref("events").
			Field("venue_id").
			Unique().
			Required(),
		// One event has many bookings. Deleting an event removes its
		// (cancelled) booking history; the service refuses to delete an
		// event that still has confirmed bookings.
		edge.To("bookings", Booking.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (Event) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("event_date", "status"), // filter by date and status
		index.Fields("name"),                 // search by name
		index.Fields("venue_id"),             // FK lookups
	}
}

func (Event) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Checks(map[string]string{
			"events_total_tickets_positive": "total_tickets > 0",
			"events_available_non_negative": "available_tickets >= 0",
			"events_available_lte_total":    "available_tickets <= total_tickets",
			"events_end_after_start":        "end_time > start_time",
			"events_status_valid":           "status IN ('scheduled', 'cancelled', 'completed')",
		}),
	}
}
