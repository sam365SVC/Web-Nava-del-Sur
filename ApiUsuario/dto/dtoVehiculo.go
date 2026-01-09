package dto

type VehiculoResponse struct {
	Id     int    `json:"Id"`
	Marca  string `json:"Marca"`
	Modelo string `json:"Modelo"`
	Año    int16  `json:"Anio"`
	Placa  string `json:"Placa"`
}
type VehiculoCreate struct {
	Marca  		string 	`json:"Marca" validate:"required,max=30"`
	Modelo 		string 	`json:"Modelo" validate:"required,max=35"`
	Año    		int16  	`json:"Año" validate:"required,gt=1900,is_pass"`
	Placa  		string 	`json:"Placa" validate:"required,is_placa"`
}
type VehiculoUpdate struct {
	Usuario_id	int		`json:"Usuario_id" validate:"omitempty"`
	Marca  		string 	`json:"Marca" validate:"omitempty,max=30"`
	Modelo 		string 	`json:"Modelo" validate:"omitempty,max=35"`
	Año    		int16  	`json:"Año" validate:"omitempty,gt=1900,lt=2200"`
	Placa  		string 	`json:"Placa" validate:"omitempty,is_placa"`
}