package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Venue holds the schema definition for the Venue entity (table: venues).
type Venue struct {
	ent.Schema
}

func (Venue) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (Venue) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			NotEmpty().
			MaxLen(150).
			Unique().
			SchemaType(map[string]string{dialect.Postgres: "varchar(150)"}),
		field.String("address").
			NotEmpty().
			MaxLen(500).
			SchemaType(map[string]string{dialect.Postgres: "varchar(500)"}),
		field.Int("max_capacity").
			Positive(),
	}
}

func (Venue) Edges() []ent.Edge {
	return []ent.Edge{
		// One venue hosts many events (1:N). A venue that still has events
		// cannot be deleted: ON DELETE RESTRICT.
		edge.To("events", Event.Type).
			Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}

func (Venue) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Checks(map[string]string{
			"venues_max_capacity_positive": "max_capacity > 0",
		}),
	}
}
