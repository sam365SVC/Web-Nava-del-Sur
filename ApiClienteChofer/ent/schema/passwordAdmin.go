package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type PasswordAdmin struct {
	ent.Schema
}
func (PasswordAdmin)Fields()[]ent.Field  {
	return []ent.Field{
		field.Bytes("password_hash").NotEmpty().Sensitive(),
		field.Bytes("password_salt").NotEmpty().Sensitive(),
		field.String("algoritmo").NotEmpty(),
		field.Time("create_at").Default(time.Now).Immutable(),
		field.Time("update_at").Default(time.Now).UpdateDefault(time.Now),
	}
}
func (PasswordAdmin)Edges()[]ent.Edge{
	return []ent.Edge{
		edge.To("admin",Admin.Type).
			Unique().
			Required().
			StorageKey(edge.Column("admin_id")),
	}
}