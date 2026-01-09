package dto
type AdminList struct{
	Id			int 	`json:"id"`
	ApiChoferId	int		`json:"api_chofer_id"`
	Nombre 		string	`json:"nombre"`
	Apellido	string	`json:"apellido"`
	CI			int		`json:"CI"`
}

type AdminCreate struct{
	Email	string	`json:"email" validate:"required,email"`
	Rol		string	`json:"rol" validate:"required,oneof=super_admin admin operador"`
}
type AdminUpdate struct{
	Nombre		string	`json:"nombre" validate:"omitempty"`
	Apellido	string	`json:"apellido" validate:"omitempty"`
	CI			int		`Json:"CI" validate:"CI"`	
	Email 		string	`json:"email" validate:"omitempty,email"`
	Password	string	`json:"password" validate:"omitempty"`
}
type AdminResponse struct{
	Id 			int		`json:"id"`
	ApiChoferId int		`json:"api_chofer_id"`
	Rol 		string	`json:"rol"`	
}