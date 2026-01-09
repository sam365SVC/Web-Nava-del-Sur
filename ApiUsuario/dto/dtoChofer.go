package dto

type ChoferResponse struct {
	Chofer   UsuarioResponse  `json:"chofer"`
	Vehiculo VehiculoResponse `json:"vehiculo"`
}
type ChoferCreate struct{
	Chofer 		UsuarioCreate	`json:"chofer" validate:"required"`
	Vehiculo	VehiculoCreate	`json:"vehiculo" validate:"required"`
}

type ChoferInputGetFindCI struct {
	CI int `json:"CI" validate:"required,gt=10000,lt=100000000"`
}
type ChoferResponseGetFindCI struct {
	Id		int		`json:"id"`
	Placa	string	`json:"placa"`
}