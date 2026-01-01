package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type FacturaDeuda struct {
	ent.Schema
}
func (FacturaDeuda) Fields()[]ent.Field{
	return []ent.Field{
		field.String("motivo").MaxLen(35).NotEmpty(),
		field.Float("monto").Positive().SchemaType(map[string]string{
			dialect.Postgres:"NUMERIC(6,2)",
		}),
		field.Time("create_at").Default(time.Now).Immutable(),
		field.Time("update_at").Default(time.Now).UpdateDefault(time.Now),
	}
}
func (FacturaDeuda) Edges()[]ent.Edge{
	return []ent.Edge{
		edge.From("chofer", Chofer.Type).
			Ref("facturas_deuda").
			Required().
			Unique(),
		edge.From("admin", Admin.Type).
			Ref("facturas_deuda_creadas").
			Unique(),
	}
}