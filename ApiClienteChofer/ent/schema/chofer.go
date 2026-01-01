package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Chofer struct {
	ent.Schema
}

func (Chofer) Fields() []ent.Field {
	return []ent.Field{
		field.Int("api_chofer_id").Unique(),
		field.Time("create_at").Default(time.Now).Immutable(),
		field.Time("update_at").Default(time.Now).UpdateDefault(time.Now),
	}
}
func (Chofer) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("clientechofer", ClienteChofer.Type).
			Ref("chofer").
			Unique(),
		edge.To("cupones", Cupones.Type),
		edge.To("deudas", Deuda.Type),
		edge.To("facturas_frecuencia", FacturaFrecuencia.Type),
		edge.To("facturas_deuda",FacturaDeuda.Type),
	}
}
