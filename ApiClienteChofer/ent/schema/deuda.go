package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Deuda struct {
	ent.Schema
}

func(Deuda)Fields()[]ent.Field  {
	return []ent.Field{
		field.String("motivo").MaxLen(50).NotEmpty(),
		field.Float("monto").Positive(),
		field.Time("create_at").Default(time.Now).Immutable(),
		field.Time("update_at").Default(time.Now).UpdateDefault(time.Now),
		field.Int("mod_for").Default(0),
	}
}
func (Deuda)Edges()[]ent.Edge  {
	return []ent.Edge{
		edge.From("chofer",Chofer.Type).
			Required().
			Ref("deudas").
			Unique(),
		edge.From("admin",Admin.Type).
			Required().
			Ref("deudas_creadas").
			Unique(),
	}
}