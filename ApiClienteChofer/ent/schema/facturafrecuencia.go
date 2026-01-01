package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type FacturaFrecuencia struct {
	ent.Schema
}

func (FacturaFrecuencia) Fields() []ent.Field {
	return []ent.Field{
		field.Int16("cantidad").Positive(),
		field.String("selector").MaxLen(2).NotEmpty(),
		field.Float("monto").Positive().
			SchemaType(map[string]string{
				dialect.Postgres: "NUMERIC(5,2)",
			}),
		field.Time("apuntador_inicial").
			SchemaType(map[string]string{
				dialect.Postgres: "DATE",
			}),
		field.Time("create_at").Default(time.Now).Immutable(),
		field.Time("update_at").Default(time.Now).UpdateDefault(time.Now),
	}
}
func (FacturaFrecuencia) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("chofer", Chofer.Type).
			Ref("facturas_frecuencia").
			Required().
			Unique(),
		edge.From("admin", Admin.Type).
			Ref("facturas_frecuencia_creadas").
			Unique(),
	}
}
