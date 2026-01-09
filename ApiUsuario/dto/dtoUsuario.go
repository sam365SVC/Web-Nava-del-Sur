package dto

type UsuarioResponse struct {
	Id              int    `json:"Id"`
	Nombre          string `json:"Nombre"`
	Apellido        string `json:"Apellido"`
	FechaNacimiento string `json:"FechaNacimiento"`
	CI              int32  `json:"CI"`
	CI_expedido     string `json:"CI_expedido"`
	NumeroCel       int32  `json:"NumeroCel"`
	Gmail           string `json:"Gmail"`
}
type UsuarioCreate struct {
	Nombre      	string `json:"Nombre" validate:"required,max=25,is_name"`
	Apellido    	string `json:"Apellido" validate:"required,max=30,is_name"`
	FechaNacimiento string `json:"FechaNacimiento" validate:"required,datetime=02/01/2006,have_gte_14_years"`
	CI          	int32  `json:"CI" validate:"required,gt=10000,lt=100000000"`
	CI_expedido 	string `json:"CI_expedido" validate:"required,oneof=LP CB SC OR PT TJ CH BE PA"`
	NumeroCel   	int32  `json:"NumeroCel" validate:"required,gt=100000,lt=100000000"`
	Gmail       	string `json:"Gmail" validate:"omitempty,email"`
}
type UsuarioUpdateContacto struct{
	NumeroCel   	int32  `json:"NumeroCel" validate:"omitempty,gt=100000,lt=100000000"`
	Gmail       	string `json:"Gmail" validate:"omitempty,email"`
}
type UsuarioInputGetFindGmail struct {
	Gmail string `json:"Gmail" validate:"required,email"`
}
type UsuarioResponseGetFindGmail struct {
	Id	int	`json:"id"`
}

