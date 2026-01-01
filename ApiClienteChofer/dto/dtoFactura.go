package dto

type FacturaResponse struct{
	Id 					int		`json:"id"`
	ChoferId 			int		`json:"chofer_id"`
	Cantidad 			int16 	`json:"cantidad"`
	Selector 			string 	`json:"selector"`
	Monto 				float32 `json:"Monto"`
	ApuntadorInicial 	string 	`json:"apuntador_inicial"`
}
type FacturaCreate struct{
	ChoferId 			int		`json:"chofer_id" validate:"required"`
	Cantidad 			int16 	`json:"cantidad" validate:"required"`
	Selector 			string 	`json:"selector" validate:"required,gte=0,lte=10"`
	Monto 				float32 `json:"Monto" validate:"required,gt=0"` 
	ApuntadorInicial 	string 	`json:"apuntador_inicial" validate:"required"`
}
