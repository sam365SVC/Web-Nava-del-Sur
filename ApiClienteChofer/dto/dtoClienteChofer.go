package dto


type ClienteChoferResponse struct {
	Id          int     `json:"id"`
	ChoferId    int     `json:"chofer_id"`
	Gea         string  `json:"GEA"`
	Placa       string  `json:"placa"`
	Saldo       float32 `json:"saldo"`
	PagadoHasta string  `json:"pagado_hasta"`
}
type ClienteChoferCreate struct {
	CIChofer int     `json:"CI" validate:"required,gt=10000,lte=100000000"`
	Gea      string  `json:"GEA" validate:"required,is_gea"`
	Saldo    float32 `json:"saldo" validate:"omitempty,gte=0"`
}
type ClienteChoferUpdate struct {
	Gea         *string  `json:"GEA" validate:"omitempty"`
	Placa       *string  `json:"placa" validate:"omitempty"`
	PagadoHasta *string  `json:"pagado_hasta" validate:"omitempty"`
	Saldo       *float32 `json:"saldo" validate:"omitempty,gte=0"`
}

type AllClienteChofer struct {
	Chofer 			ChoferResponse 			`json:"chofer"`
	ClienteChofer 	ClienteChoferResponse 	`json:"cliente_chofer"`
}