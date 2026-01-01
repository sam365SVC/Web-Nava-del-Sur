package responseapi

type GetFindCI struct{
	Id 		int 	`json:"id"`
	Placa 	string 	`json:"placa"`
}
type GetFindEmail struct{
	Id	int	`json:"id"`
	CI	int	`json:"CI"`	
}