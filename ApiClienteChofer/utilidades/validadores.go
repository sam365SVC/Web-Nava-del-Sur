package utilidades

import (
	"regexp"

	"github.com/go-playground/validator/v10"
)

var nameRegex = regexp.MustCompile(`^[a-zA-ZáéíóúÁÉÍÓÚñÑ\s]+$`)
var geaRegex=regexp.MustCompile(`^[A-Z]-\d{1,3}$`)
func ValidarNombre(fl validator.FieldLevel) bool {
	return nameRegex.MatchString(fl.Field().String())
}
func ValidarGEA(fl validator.FieldLevel) bool {
	return geaRegex.MatchString(fl.Field().String())
}