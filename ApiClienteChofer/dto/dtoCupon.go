package dto

type CuponResponse struct{
	Id 					int 	`json:"id"`
	ChoferId 			int 	`json:"chofer_id"`
	CodigoCupon 		string	`json:"cod_cupon"`
	Motivo 				string	`json:"motivo"`
	Monto 				float32	`json:"monto"`
	FechaVencimiento 	string	`json:"fecha_vencimiento"`
}
type CuponCreate struct{
	Motivo 				string	`json:"motivo" validate:"required"`
	Monto 				float32	`json:"monto" validate:"required"`
	FechaVencimiento 	string	`json:"fecha_vencimiento" validate:"omitempty"` 
}
type CuponUpdate struct{
	Motivo				*string 	`json:"motivo" validate:"omitempty"`
	Monto 				*float32	`json:"monto" validate:"omitempty,gte=0,lt=150"`
	FechaVencimiento 	*string		`json:"fecha_vencimiento" validate:"omitempty"`
}