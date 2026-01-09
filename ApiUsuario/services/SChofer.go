package services

import (
	"api/Chofer/dto"
	"api/Chofer/ent"
	"api/Chofer/ent/usuario"
	"context"
	"fmt"
	"net/http"
	"time"
)

type ChoferServices struct {
	client *ent.Client
}

func NewChoferServices(client *ent.Client) *ChoferServices{
	return &ChoferServices{
		client: client,
	}
}
func (s *ChoferServices)GetAllChofer(ctx context.Context)([]dto.ChoferResponse,error){
	allChoferes,err:=s.client.Usuario.Query().Where(usuario.HasVehiculo()).WithVehiculo().All(ctx)
	if err!=nil {
		return nil,fmt.Errorf("error al obtener choferes con vehiculo: %w",err)
	}
	var respose []dto.ChoferResponse

	for _, item := range allChoferes {
		usuario:=dto.UsuarioResponse{
			Id: item.ID,
			Nombre: item.Nombre,
			Apellido: item.Apellido,
			FechaNacimiento: item.FechaNacimiento.Format("02/01/2006"),
			CI: item.CI,
			CI_expedido: item.CIExpedido,
			NumeroCel: item.NumeroCel,
			Gmail: item.Gmail,
		}
		datosVehiculo:=item.Edges.Vehiculo
		vehiculo:=dto.VehiculoResponse{
			Id: datosVehiculo.ID,
			Marca: datosVehiculo.Marca,
			Modelo: datosVehiculo.Modelo,
			Año: datosVehiculo.Anio,
			Placa: datosVehiculo.Placa,
		}
		datosChofer:=dto.ChoferResponse{
			Chofer: usuario,
			Vehiculo: vehiculo,
		}
		respose = append(respose, datosChofer)
	}
	return respose,nil
}
func (s *ChoferServices)CreateChofer(ctx context.Context,input dto.ChoferCreate)(dto.ChoferResponse,int,error){
	tx,err:=s.client.Tx(ctx)
	if err!=nil {
		return dto.ChoferResponse{},http.StatusInternalServerError,fmt.Errorf("error creando tx: %w",err)
	}
	defer tx.Rollback()
	inputUsuario:=input.Chofer
	fechaNacimiento, err := time.Parse("02/01/2006", inputUsuario.FechaNacimiento)
    if err != nil {
        return dto.ChoferResponse{}, http.StatusBadRequest, fmt.Errorf("formato de fecha invalido (use DD/MM/AAAA): %w", err)
    }
	usuarioCreate,err:=tx.Usuario.
		Create().
		SetNombre(inputUsuario.Nombre).
		SetApellido(inputUsuario.Apellido).
		SetFechaNacimiento(fechaNacimiento).
		SetCI(inputUsuario.CI).
		SetCIExpedido(inputUsuario.CI_expedido).
		SetNumeroCel(input.Chofer.NumeroCel).
		SetGmail(inputUsuario.Gmail).
		Save(ctx)
	if err!=nil {
		if ent.IsConstraintError(err) {
			return dto.ChoferResponse{},http.StatusConflict,fmt.Errorf("el usuario ya esta reguistrado: %w",err)
		}
		return dto.ChoferResponse{},http.StatusInternalServerError,fmt.Errorf("error al crear usuario: %w",err)
	}
	inputVehiculo:=input.Vehiculo
	vehiculoCreate,err:=tx.Vehiculo.
		Create().
		SetChoferID(usuarioCreate.ID).
		SetMarca(inputVehiculo.Marca).
		SetModelo(inputVehiculo.Modelo).
		SetAnio(inputVehiculo.Año).
		SetPlaca(inputVehiculo.Placa).
		Save(ctx)
	if err!=nil {
		if ent.IsConstraintError(err) {
			return dto.ChoferResponse{},http.StatusConflict,fmt.Errorf("el vehiculo ya esta reguistrado: %w",err)
		}
		return dto.ChoferResponse{},http.StatusInternalServerError,fmt.Errorf("erro al crear vehiculo: %w",err)
	}
	if err:=tx.Commit();err!=nil {
		return dto.ChoferResponse{},http.StatusInternalServerError,fmt.Errorf("error al hacer commit: %w",err)
	}
	datosUsuario:=dto.UsuarioResponse{
		Id: usuarioCreate.ID,
		Nombre: usuarioCreate.Nombre,
		Apellido: usuarioCreate.Apellido,
		FechaNacimiento: usuarioCreate.FechaNacimiento.Format("02/01/2006"),
		CI: usuarioCreate.CI,
		CI_expedido: usuarioCreate.CIExpedido,
		NumeroCel: usuarioCreate.NumeroCel,
		Gmail: usuarioCreate.Gmail,
	}
	datosVehiculo:=dto.VehiculoResponse{
		Id: vehiculoCreate.ID,
		Marca: vehiculoCreate.Marca,
		Modelo: vehiculoCreate.Modelo,
		Año: vehiculoCreate.Anio,
		Placa: vehiculoCreate.Placa,
	}
	return dto.ChoferResponse{
		Chofer: datosUsuario,
		Vehiculo: datosVehiculo,
	},http.StatusCreated,nil
}
func (s *ChoferServices)GetFindCIChofer(ctx context.Context,input dto.ChoferInputGetFindCI)(dto.ChoferResponseGetFindCI,int,error){
	chofer,err:=s.client.Usuario.Query().Where(usuario.CIEQ(int32(input.CI))).WithVehiculo().First(ctx)
	if err!=nil {
		if ent.IsNotFound(err) {
			return dto.ChoferResponseGetFindCI{},http.StatusNotFound,fmt.Errorf("chofer no encontrado")
		}
		return dto.ChoferResponseGetFindCI{},http.StatusInternalServerError,fmt.Errorf("error al buscar chofer por CI: %w",err)
	}
	if chofer.Edges.Vehiculo==nil {
		return dto.ChoferResponseGetFindCI{},http.StatusNotFound,fmt.Errorf("usuario no tiene vehiculo")
	}
	return dto.ChoferResponseGetFindCI{
		Id: chofer.ID,
		Placa: chofer.Edges.Vehiculo.Placa,
	},http.StatusOK,nil
}
