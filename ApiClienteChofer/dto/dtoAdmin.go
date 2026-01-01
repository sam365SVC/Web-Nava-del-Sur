package dto

type AdminCreate struct{
	Email	string	`json:"email" validate:"required,email"`
}
type AdminResponse struct{
	Id 			int	`json:"id"`
	ApiChoferId int	`json:"api_chofer_id"`	
}