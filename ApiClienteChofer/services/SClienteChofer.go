package services

import (
	requestloggind "ApiChofer/RequestLoggind"
	"ApiChofer/dto"
	"ApiChofer/ent"
	"ApiChofer/ent/chofer"
	"ApiChofer/ent/clientechofer"
	"ApiChofer/ent/passwordchofer"
	responseapi "ApiChofer/responseAPI"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type ClienteChoferServices struct {
	client *ent.Client
}

func NewClienteChoferService(client *ent.Client) *ClienteChoferServices{
	return &ClienteChoferServices{
		client: client,
	}
}

func (s *ClienteChoferServices)GetAllClienteChofer(ctx context.Context) ([]dto.AllClienteChofer,error){
	listaChoferes,err:=s.client.ClienteChofer.Query().WithChofer().All(ctx)

	if err!=nil {
		return nil,fmt.Errorf("error al obtener lista de cliente chofer: %w",err)
	}
	var resp []dto.AllClienteChofer

	for _, item := range listaChoferes {
		var datosChofer dto.ChoferResponse

		if item.Edges.Chofer!=nil {
			datosChofer=dto.ChoferResponse{
				Id: item.Edges.Chofer.ID,
				Api_chofer_id: item.Edges.Chofer.APIChoferID,
			}
		}
		datosClienteChofer:=dto.ClienteChoferResponse{
			Id: item.ID,
			ChoferId: datosChofer.Id,
			Gea: item.Gea,
			Placa: item.Placa,
			Saldo: float32(item.Saldo),
			PagadoHasta: item.PagadoHasta.Format("02/01/2006"),
		}
		elementosCombinados:=dto.AllClienteChofer{
			Chofer: datosChofer,
			ClienteChofer: datosClienteChofer,
		}

		resp=append(resp, elementosCombinados)
	}

	return resp,nil
}

func (s *ClienteChoferServices)CreateClienteChofer(ctx context.Context,input dto.ClienteChoferCreate) (dto.ClienteChoferResponse,error){
	
	requestBody,err:=json.Marshal(map[string]int{
		"CI":input.CIChofer,
	})
	if err!=nil {
		return dto.ClienteChoferResponse{},fmt.Errorf("error creando JSON: %w",err)
	}
	req,err:=http.NewRequestWithContext(ctx,"POST","http://api-chofer:8080/chofer/CI",bytes.NewBuffer(requestBody))
	if err!=nil {
		return dto.ClienteChoferResponse{},fmt.Errorf("error creando request: %w",err)
	}
	req.Header.Set("Content-Type","application/json")
	clienteHttp:=&http.Client{}
	resp,err:=clienteHttp.Do(req)
	if err!=nil {
		return dto.ClienteChoferResponse{},fmt.Errorf("error contactando API chofer: %w",err)
	}
	defer resp.Body.Close()

	if resp.StatusCode!=http.StatusOK {
		return dto.ClienteChoferResponse{},fmt.Errorf("la API chofer respondio con un error: %d",resp.StatusCode)
	}
	var datosChofer responseapi.GetFindCI
	if err:=json.NewDecoder(resp.Body).Decode(&datosChofer);err!=nil{
		return dto.ClienteChoferResponse{},fmt.Errorf("error al decodificar respuesta de chofer: %w",err)
	}

	tx,err:=s.client.Tx(ctx)
	if err!=nil {
		return dto.ClienteChoferResponse{},fmt.Errorf("error en transacion: %w",err)
	}
	var choferId int

	choferId,err=tx.Chofer.
		Query().
		Where(chofer.APIChoferID(datosChofer.Id)).
		OnlyID(ctx)
	if err!=nil {
		if !ent.IsNotFound(err) {
			tx.Rollback()
			return dto.ClienteChoferResponse{},fmt.Errorf("error al buscar chofer: %w",err)
		}
		createChofer,err:=tx.Chofer.
			Create().
			SetAPIChoferID(datosChofer.Id).
			Save(ctx)
		if err!=nil {
			tx.Rollback()
			return dto.ClienteChoferResponse{},fmt.Errorf("error al crear chofer: %w",err)
		}
		choferId=createChofer.ID
	}
	createClienteChofer,err:=tx.ClienteChofer.
		Create().
		SetGea(input.Gea).
		SetPlaca(datosChofer.Placa).
		SetChoferID(choferId).
		SetSaldo(float64(input.Saldo)).
		Save(ctx)
	if err!=nil {
		tx.Rollback()
		return dto.ClienteChoferResponse{},fmt.Errorf("error al crear Cliente Chofer: %w",err)
	}
	passwordStr:=fmt.Sprintf("NDS.%d",input.CIChofer)
	passwordService:=NewPasswordService()
	Hash,Salt,Algoritmo,err:=passwordService.HashPassword(passwordStr)
	if err!=nil {
		tx.Rollback()
		return dto.ClienteChoferResponse{},err
	}
	_, err=tx.PasswordChofer.Create().
		SetPasswordHash(Hash).
		SetPasswordSalt(Salt).
		SetAlgoritmo(Algoritmo).
		SetClienteChoferID(createClienteChofer.ID).
		Save(ctx)
	if err!=nil {
		tx.Rollback()
		return dto.ClienteChoferResponse{},fmt.Errorf("error creando contraseña")
	}
	if err:=tx.Commit();err!=nil {
		return dto.ClienteChoferResponse{},fmt.Errorf("error haciendo commit de la transaccion: %w",err)
	}
	return dto.ClienteChoferResponse{
		Id: createClienteChofer.ID,
		ChoferId: choferId,
		Gea: createClienteChofer.Gea,
		Placa: createClienteChofer.Placa,
		Saldo: float32(createClienteChofer.Saldo),
		PagadoHasta: createClienteChofer.PagadoHasta.String(),
	},nil
}
func (s *ClienteChoferServices)DeleteClienteChofer(ctx context.Context,inputId int) (int,error){
	tx,err:=s.client.Tx(ctx)
	if err!=nil {
		return 500,fmt.Errorf("error en transaccion: %w",err)
	}
	defer tx.Rollback()
	idToDelete,err:=tx.ClienteChofer.
		Query().
		Where(clientechofer.HasChoferWith(chofer.ID(inputId))).
		OnlyID(ctx)
	if err!=nil {
		tx.Rollback()
		if ent.IsNotFound(err) {
			return 404,fmt.Errorf("erro no existe cliente con el id: %d",inputId)
		}
		return 500,err
	}
	_,err=tx.PasswordChofer.
		Delete().
		Where(passwordchofer.HasClienteChoferWith(clientechofer.ID(idToDelete))).
		Exec(ctx)
	if err!=nil {
		tx.Rollback()
		return 500,fmt.Errorf("error al borrar contraseña: %w",err)
	}
	err=tx.ClienteChofer.DeleteOneID(idToDelete).Exec(ctx)
	if err!=nil {
		tx.Rollback()
		return 500,fmt.Errorf("error al borrar cliente chofer: %w",err)
	}
	if err:=tx.Commit();err!=nil {
		return 500,fmt.Errorf("error al hacer commit: %w",err)
	}
	return http.StatusOK,nil
}

func(s *ClienteChoferServices)LoggindClienteCHoferEmail(ctx context.Context,inputLoggind requestloggind.RequestLoggind)(int,bool,int,error){
	baseURL:=os.Getenv("API_CHOFER_URL")
	loggindSevice:=NewLoggindServices(nil,baseURL)
	UsuarioId,status,err:=loggindSevice.GetFindEmail(ctx,inputLoggind.UserName)
	if err!=nil {
		return 0,false,status,err
	}
	tx,err:=s.client.Tx(ctx)
	if err!=nil {
		return 0,false,http.StatusInternalServerError,fmt.Errorf("error inciando tx: %w",err)
	}
	defer tx.Rollback()
	clienteChoferPassword,err:=tx.ClienteChofer.
		Query().
		Where(
			clientechofer.HasChoferWith(
				chofer.APIChoferIDEQ(UsuarioId),
			),
		).
		WithPasswordChofer().
		WithChofer().
		Only(ctx)
	if err!=nil {
		if ent.IsNotFound(err) {
			return 0,false,http.StatusNotFound,fmt.Errorf("error no se encontro al cliente")
		}
		return 0,false,http.StatusInternalServerError,fmt.Errorf("error DB: %w",err)
	}
	if clienteChoferPassword.Edges.PasswordChofer==nil{
		return 0,false,http.StatusInternalServerError,fmt.Errorf("inconsistente el cliente no tiene password")
	}
	datosPassword:=clienteChoferPassword.Edges.PasswordChofer
	
	passwordService:=NewPasswordService()
	verify:=passwordService.verifyPassword(datosPassword.Algoritmo,inputLoggind.Password,datosPassword.PasswordHash,datosPassword.PasswordSalt)

	if !verify {
		return 0,false,http.StatusUnauthorized,fmt.Errorf("contraseña incorrecta")
	}
	if err:=tx.Commit();err!=nil {
		return 0,false,http.StatusInternalServerError,err
	}
	return clienteChoferPassword.Edges.Chofer.ID,true,http.StatusOK,nil

}
func(s *ClienteChoferServices)LoggindClienteCHoferGea(ctx context.Context,inputLoggind requestloggind.RequestLoggind)(int,bool,int,error){
	tx,err:=s.client.Tx(ctx)
	if err!=nil {
		return 0,false,http.StatusInternalServerError,fmt.Errorf("error haciendo tx: %w",err)
	}
	defer tx.Rollback()
	geaCliente,err:=tx.ClienteChofer.
		Query().
		Where(clientechofer.GeaEQ(inputLoggind.UserName)).
		WithChofer().
		WithPasswordChofer().
		Only(ctx)
	if err!=nil{
		if ent.IsNotFound(err) {
			return 0,false,http.StatusNotFound,fmt.Errorf("gea %s no encontrado",inputLoggind.UserName)
		}
		return 0,false,http.StatusInternalServerError,fmt.Errorf("error DB: %w",err)	
	}
	if geaCliente.Edges.PasswordChofer==nil {
		return 0,false,http.StatusInternalServerError,fmt.Errorf("inconsistente el cliente no tiene un password")
	}
	datosPassword:=geaCliente.Edges.PasswordChofer
	passwordSevice:=NewPasswordService()
	verify:=passwordSevice.verifyPassword(datosPassword.Algoritmo,inputLoggind.Password,datosPassword.PasswordHash,datosPassword.PasswordSalt)
	if !verify {
		return 0,false,http.StatusUnauthorized,fmt.Errorf("contraseña incorrecta")
	}
	if err:=tx.Commit();err!=nil {
		return 0,false,http.StatusInternalServerError,err
	}
	return geaCliente.Edges.Chofer.ID,verify,http.StatusOK,nil
}