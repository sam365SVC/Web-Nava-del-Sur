package dto
type ChoferResponse struct{
	Id 				int 	`json:"Id"`
	Api_chofer_id 	int 	`json:"api_chofer_id"`
}
type ChoferCreate struct{
	CI 				int 	`json:"api_chofer_id" valite:"required"`
	Permiso 		int8 	`json:"permiso" validate:"required,gte=0,lte=5"`
}
type ChoferUpdate struct{
	Permiso 		*int8 	`json:"permiso" validate:"omitempty,gte=0,lte=5"`
}
