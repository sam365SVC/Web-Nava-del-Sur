package dto
type ApiUsuarioError struct{
	Error	string	`json:"error"`
}

type ApiUsuarioInputFindGmail struct{
	Gmail	string	`json:"Gmail" validate:"required,email"`
}
type ApiUsuarioResponseFindGmail struct{
	Id		int		`json:"id"`
}