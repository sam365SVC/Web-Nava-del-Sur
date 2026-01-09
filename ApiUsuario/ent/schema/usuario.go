package schema

import (
	"errors"
	"regexp"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Usuario struct {
	ent.Schema
}

var nameRegex = regexp.MustCompile(`^[a-zA-ZáéíóúÁÉÍÓÚñÑ\s]+$`)
var emailRegex = regexp.MustCompile(`^[\w-\.]+@([\w-]+\.)+[\w-]{2,4}$`)
var CIExpedidoRegex = regexp.MustCompile(`^[A-Z]{2}$`)

func (Usuario) Fields() []ent.Field {
	return []ent.Field{
		field.String("Nombre").
			MaxLen(25).
			NotEmpty().
			Validate(func(s string) error {
				if !nameRegex.MatchString(s) {
					return errors.New("error al ingresar numeros al nombre")
				}
				return nil
			}),
		field.String("Apellido").
			MaxLen(30).
			Validate(func(s string) error {
				if !nameRegex.MatchString(s) {
					return errors.New("error ingreso numeros al apellido")
				}
				return nil
			}),
		field.Time("fecha_nacimiento").SchemaType(map[string]string{
			dialect.Postgres:"DATE",
		}),
		field.Int32("CI").
			Validate(func(i int32) error {
				if i < 10000 || i > 100000000 {
					return errors.New("el numero no tiene de 5 a 9 digitos")
				}
				return nil
			}),
		field.String("CI_expedido").
			MaxLen(2).
			NotEmpty().
			Validate(func(s string) error {
				if !CIExpedidoRegex.MatchString(s) {
					return errors.New("error no se puede tener mas de 2 caracteres")
				}
				return nil
			}),
		field.Int32("NumeroCel").
			Positive().
			Validate(func(i int32) error {
				if i < 100000 || i > 100000000 {
					return errors.New("el numero no tiene de 6 a 9 digitos")
				}
				return nil
			}),
		field.String("Gmail").
			MaxLen(70).
			Optional().
			Validate(func(s string) error {
				if !emailRegex.MatchString(s) {
					return errors.New("error no cumple el formato de un correo electrico")
				}
				return nil
			}),
		field.Bytes("FotoChofer").
			Optional(),
	}
}

func (Usuario) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("vehiculo", Vehiculo.Type).
			Ref("chofer").
			Unique(),
	}
}
