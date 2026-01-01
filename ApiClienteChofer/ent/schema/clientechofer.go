package schema

import (
	"errors"
	"regexp"
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type ClienteChofer struct {
	ent.Schema
}
var geaRegex=regexp.MustCompile(`^[A-Z]{1}-\d{1,3}$`)
var placaRegex=regexp.MustCompile(`^\d{3,4}[A-Z]{3}$`)
func (ClienteChofer)Fields()[]ent.Field {
	return []ent.Field{
		field.String("gea").NotEmpty().
			Validate(func(s string) error {
				if!geaRegex.MatchString(s){
					return errors.New("gea no valido debe tener una letra y despues 1 a 3 digitos (ej)A-1 A-11 A-111")
				}
				return nil
			}),
		field.String("placa").NotEmpty().MaxLen(8).
			Validate(func(s string) error {
				if !placaRegex.MatchString(s) {
					return errors.New("placa debe tener de 3 a 4 digitos y 3 letras (ej)111AAA 1111AAA")
				}
				return nil
			}),
		field.Time("pagado_hasta").Default(time.Now).
			SchemaType(map[string]string{
				dialect.Postgres:"DATE",
			}),
		field.Float("saldo").Default(0.00).
			SchemaType(map[string]string{
				dialect.Postgres:"NUMERIC(5,2)",
			}),
		field.Time("create_at").Default(time.Now).Immutable(),
		field.Time("update_at").Default(time.Now).UpdateDefault(time.Now),
	}
}
func (ClienteChofer)Edges()[]ent.Edge{
	return []ent.Edge{
		edge.To("chofer",Chofer.Type).
			Unique().
			StorageKey(edge.Column("chofer_id")),
		edge.From("password_chofer",PasswordChofer.Type).
			Ref("cliente_chofer").
			Unique(),
	}
}