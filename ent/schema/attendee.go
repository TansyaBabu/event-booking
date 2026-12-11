package schema

import (
	"regexp"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

var (
	emailRegexp = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	phoneRegexp = regexp.MustCompile(`^\+?[0-9]{10,15}$`)
)

// Attendee holds the schema definition for the Attendee entity (table: attendees).
type Attendee struct {
	ent.Schema
}

func (Attendee) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (Attendee) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			NotEmpty().
			MaxLen(100).
			SchemaType(map[string]string{dialect.Postgres: "varchar(100)"}),
		// UNIQUE prevents duplicate registrations at the database level.
		field.String("email").
			Unique().
			MaxLen(255).
			Match(emailRegexp).
			SchemaType(map[string]string{dialect.Postgres: "varchar(255)"}),
		field.String("phone_number").
			Match(phoneRegexp).
			SchemaType(map[string]string{dialect.Postgres: "varchar(16)"}),
		field.Time("registered_at").
			Default(time.Now).
			Immutable().
			Annotations(entsql.DefaultExpr("CURRENT_TIMESTAMP")),
	}
}

func (Attendee) Edges() []ent.Edge {
	return []ent.Edge{
		// One attendee makes many bookings. Attendees with bookings cannot be
		// deleted: ON DELETE RESTRICT keeps the booking history intact.
		edge.To("bookings", Booking.Type).
			Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}
