package dto

type DeudaResponse struct{
	Id int `json:"id"`
	ChoferId int `json:"chofer_id"`
	Motivo string `json:"motivo"`
	Monto float32 `json:"monto"`
	CreateAt string `json:"create_at"`
	UpdateAt string `json:"update_at"`
}
type DeudaCreate struct{
	GEA string `json:"gea" validate:"required"`
	Motivo string `json:"motivo" validate:"required"`
	Monto float32 `json:"monto" validate:"required,gt=0,lte=2000"`
}
type DeudaUpdate struct{
	Id int `json:"id" validate:"required"`
	Motivo string `json:"motivo" validate:"omitempty"`
	Monto float32 `json:"monto" validate:"omitempty"` 
}
type DeudaDelete struct{
	Id int `json:"id"`
}