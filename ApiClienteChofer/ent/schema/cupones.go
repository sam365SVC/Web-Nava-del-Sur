package schema

import (
	"errors"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Cupones struct {
	ent.Schema
}

func (Cupones) Fields() []ent.Field {
	return []ent.Field{
		field.String("cod_cupon").MaxLen(9).NotEmpty().Unique(),
		field.String("motivo").MaxLen(40).NotEmpty(),
		field.Float("monto").Positive().
			Validate(func(f float64) error {
				if f > 150 {
					return errors.New("el cupon no puede tener un valor mayor a 150")
				}
				return nil
			}).
			SchemaType(map[string]string{
				dialect.Postgres:"NUMERIC(5,2)",	
			}),
		field.Time("fecha_vencimiento").
			Default(func() time.Time {
				return time.Now().AddDate(0, 0, 14)
			}).
			SchemaType(map[string]string{
				dialect.Postgres: "DATE",
			}),
		field.Time("create_at").Default(time.Now).Immutable(),
		field.Time("update_at").Default(time.Now).UpdateDefault(time.Now),
	}
}
func (Cupones) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("chofer", Chofer.Type).
			Ref("cupones").
			Unique(),
		edge.From("admin",Admin.Type).
			Required().
			Ref("cupones_creados").
			Unique(),
	}
}