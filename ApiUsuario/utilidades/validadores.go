package utilidades

import (
	"regexp"
	"time"

	"github.com/go-playground/validator/v10"
)

var placaRegex=regexp.MustCompile(`^\d{3,4}[A-Z]{3}$`)
var nameRegex = regexp.MustCompile(`^[a-zA-ZáéíóúÁÉÍÓÚñÑ\s]+$`)
func ValidarPlaca(fl validator.FieldLevel)bool {
	return placaRegex.MatchString(fl.Field().String())
}
func ValidarNombre(fl validator.FieldLevel)bool  {
	return nameRegex.MatchString(fl.Field().String())
}
func ValidarEdad14(fl validator.FieldLevel)bool  {
	fecha:=fl.Field().String()
	fechaNacimiento,err:=time.Parse("02/01/2006",fecha)
	if err!=nil {
		return false
	}
	hoy:=time.Now()
	edad:=hoy.Year()-fechaNacimiento.Year()
	if hoy.YearDay()<fechaNacimiento.YearDay() {
		edad--
	}
	return edad>=14
}

func ValidarAnioNoFuturo(fl validator.FieldLevel)bool {
	anioInput:=fl.Field().Int()
	anioActual:=time.Now().Year()

	return anioInput<=int64(anioActual)
}