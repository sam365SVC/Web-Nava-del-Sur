package requestloggind

type RequestLoggind struct{
	UserName 	string	`json:"user_name" validate:"required"`
	Password	string	`json:"password" validate:"required"`
}