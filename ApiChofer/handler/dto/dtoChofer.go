package dto

type ChoferResponse struct {
	Id          int    `json:"Id"`
	Nombre      string `json:"Nombre"`
	Apellido    string `json:"Apellido"`
	CI          int32  `json:"CI"`
	CI_expedido string `json:"CI_expedido"`
	NumeroCel   int32  `json:"NumeroCel"`
	Gmail       string `json:"Gmail"`
}
type VehiculoResponse struct {
	Id        int    `json:"Id"`
	Chofer_id int    `json:"Chofer_id"`
	Marca     string `json:"Marca"`
	Modelo    string `json:"Modelo"`
	Año       int16  `json:"Anio"`
	Placa     string `json:"Placa"`
}

type ApiChoferResponse struct {
	Chofer   ChoferResponse   `json:"Chofer"`
	Vehiculo VehiculoResponse `json:"Vehiculo"`
}

// Create Chofer dto

type CreateChofer struct {
	Nombre      string `json:"Nombre" validate:"required,max=25"`
	Apellido    string `json:"Apellido" validate:"required,max=30"`
	CI          int32  `json:"CI" validate:"required,gt=10000,lt=100000000"`
	CI_expedido string `json:"CI_expedido" validate:"required,len=2,alpha,uppercase"`
	NumeroCel   int32  `json:"NumeroCel" validate:"required,gt=100000,lt=100000000"`
	Gmail       string `json:"Gmail" validate:"omitempty,email"`
}
type CreateVehiculo struct {
	Marca  string `json:"Marca" validate:"required,max=30"`
	Modelo string `json:"Modelo" validate:"required,max=35"`
	Año    int16  `json:"Año" validate:"required,gt=1900,lt=2200"`
	Placa  string `json:"Placa" validate:"required,max=7"`
}

type ApiChoferCreate struct {
	Chofer   CreateChofer   `json:"Chofer"`
	Vehiculo CreateVehiculo `json:"Vehiculo"`
}

// Update chofer dto

type UpdateChofer struct {
	Nombre      *string `json:"Nombre" validate:"omitempty,max=25"`
	Apellido    *string `json:"Apellido" validate:"omitempty,max=30"`
	CI          *int32  `json:"CI" validate:"omitempty,gt=10000,lt=100000000"`
	CI_expedido *string `json:"CI_expedido" validate:"omitempty,len=2,alpha,uppercase"`
	NumeroCel   *int32  `json:"NumeroCel" validate:"omitempty,gt=100000,lt=100000000"`
	Gmail       *string `json:"Gmail" validate:"omitempty,email"`
}
type UpdateVehiculo struct {
	Marca  *string `json:"Marca" validate:"omitempty,max=30"`
	Modelo *string `json:"Modelo" validate:"omitempty,max=35"`
	Año    *int16  `json:"Año" validate:"omitempty,gt=1900,lt=2200"`
	Placa  *string `json:"Placa" validate:"omitempty,max=7"`
}

type ApiChoferUpdate struct {
	Chofer   UpdateChofer   `json:"Chofer" validate:"omitempty"`
	Vehiculo UpdateVehiculo `json:"Vehiculo" validate:"omitempty"`
}
type ChoferGetCI struct{
	CI int `json:"CI" validate:"required"`
}