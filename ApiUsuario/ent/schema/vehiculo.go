package schema

import (
	"errors"
	"regexp"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Vehiculo struct {
	ent.Schema
}

var placaRegex = regexp.MustCompile(`^\d{3,4}[A-Z]{3}`)

func (Vehiculo) Fields() []ent.Field {
	return []ent.Field{
		field.String("Marca").
			MaxLen(15).
			NotEmpty(),
		field.String("Modelo").
			MaxLen(30).
			NotEmpty(),
		field.Int16("Anio").
			Positive().
			Validate(func(i int16) error {
				if i < 1900 || i > 2500 {
					return errors.New("el año debe ser valido(entre 1900 y 2100)")
				}
				return nil
			}),
		field.String("Placa").
			MaxLen(8).
			Validate(func(s string) error {
				if !placaRegex.MatchString(s) {
					return errors.New("formato de placa inválido (ej: 1234ABC o 123ABC)")
				}
				return nil
			}).
			Unique().
			NotEmpty(),
		field.Bytes("FotoVehiculo").Optional(),
	}
}
func (Vehiculo) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("chofer", Usuario.Type).
			Unique().
			StorageKey(edge.Column("Chofer_Id")),
	}
}
