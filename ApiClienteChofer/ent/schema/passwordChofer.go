package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type PasswordChofer struct {
	ent.Schema
}
func (PasswordChofer)Fields()[]ent.Field  {
	return []ent.Field{
		field.Bytes("password_hash").NotEmpty().Sensitive(),
		field.Bytes("password_salt").NotEmpty().Sensitive(),
		field.String("algoritmo").NotEmpty(),
		field.Time("create_at").Default(time.Now).Immutable(),
		field.Time("update_at").Default(time.Now).UpdateDefault(time.Now),
	}
}
func (PasswordChofer)Edges()[]ent.Edge{
	return []ent.Edge{
		edge.To("cliente_chofer",ClienteChofer.Type).
			Unique().
			Required().
			StorageKey(edge.Column("cliente_chofer_id")),
	}
}