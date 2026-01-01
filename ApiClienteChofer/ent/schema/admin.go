package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Admin struct {
	ent.Schema
}


func (Admin) Fields() []ent.Field {
	return []ent.Field{
		field.Int("api_chofer_id").Positive(),
		field.Enum("rol").
			Values("super_admin","admin","operador").
			Default("operador"),
		field.Time("create_at").Default(time.Now).Immutable(),
		field.Time("update_at").Default(time.Now).UpdateDefault(time.Now),
	}
}
func (Admin) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("password_admin", PasswordAdmin.Type).
			Ref("admin").
			Unique(),
		edge.To("cupones_creados", Cupones.Type),
		edge.To("deudas_creadas", Deuda.Type),
		edge.To("facturas_frecuencia_creadas", FacturaFrecuencia.Type),
		edge.To("facturas_deuda_creadas",FacturaDeuda.Type),
	}
}
