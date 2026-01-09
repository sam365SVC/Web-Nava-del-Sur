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

type UsuarioServices struct {
	client *ent.Client
}

func NewUsuarioServices(client *ent.Client) *UsuarioServices{
	return &UsuarioServices{
		client:client,
	}
}
func (s *UsuarioServices)GetAllUsuario(ctx context.Context)([]dto.UsuarioResponse,error){
	allUsuario,err:=s.client.Usuario.Query().All(ctx)
	if err!=nil {
		return []dto.UsuarioResponse{},fmt.Errorf("error al consultar la base de datos: %w",err)
	}
	var listaUsuario []dto.UsuarioResponse
	for _, item := range allUsuario {
		datosUsuario:= dto.UsuarioResponse{
			Id: item.ID,
			Nombre: item.Nombre,
			Apellido: item.Apellido,
			FechaNacimiento: item.FechaNacimiento.Format("02/01/2006"),
			CI: item.CI,
			CI_expedido: item.CIExpedido,
			NumeroCel: item.NumeroCel,
			Gmail: item.Gmail,
		}
		listaUsuario = append(listaUsuario,datosUsuario)
	}
	return listaUsuario,nil
}
func (s *UsuarioServices)CreateUsuario(ctx context.Context,input dto.UsuarioCreate)(dto.UsuarioResponse,int,error){
	tx,err:=s.client.Tx(ctx)
	if err!=nil {
		return dto.UsuarioResponse{},http.StatusInternalServerError,fmt.Errorf("error al crear tx: %w",err)
	}
	defer tx.Rollback()
	fechaNacimiento,_:=time.Parse("02/01/2006",input.FechaNacimiento)
	usuarioCreado,err:=tx.Usuario.
		Create().
		SetNombre(input.Nombre).
		SetApellido(input.Apellido).
		SetFechaNacimiento(fechaNacimiento).
		SetCI(input.CI).
		SetCIExpedido(input.CI_expedido).
		SetNumeroCel(input.NumeroCel).
		SetGmail(input.Gmail).
		Save(ctx)
	if err!=nil {
		if ent.IsConstraintError(err) {
			return dto.UsuarioResponse{},http.StatusConflict,fmt.Errorf("el usuario ya existe")
		}
		return dto.UsuarioResponse{},http.StatusInternalServerError,fmt.Errorf("error al crear usuario: %w",err)
	}
	if err:=tx.Commit();err!=nil {
		return dto.UsuarioResponse{},http.StatusInternalServerError,fmt.Errorf("error al hacer commit: %w",err)
	}

	return dto.UsuarioResponse{
		Id: usuarioCreado.ID,
		Nombre: usuarioCreado.Nombre,
		Apellido: usuarioCreado.Apellido,
		FechaNacimiento: usuarioCreado.FechaNacimiento.Format("02/01/2006"),
		CI: usuarioCreado.CI,
		CI_expedido: usuarioCreado.CIExpedido,
		NumeroCel: usuarioCreado.NumeroCel,
		Gmail: usuarioCreado.Gmail,
	},http.StatusCreated,nil
}
func (s *UsuarioServices)GetFindGmailUsuario(ctx context.Context,input dto.UsuarioInputGetFindGmail)(dto.UsuarioResponseGetFindGmail,int,error){
	findUsuario,err:=s.client.Usuario.
		Query().
		Where(usuario.GmailEQ(input.Gmail)).
		OnlyID(ctx)
	if err!=nil {
		if ent.IsNotFound(err) {
			return dto.UsuarioResponseGetFindGmail{},http.StatusNotFound,fmt.Errorf("error no se encontro al usuario: %w",err)
		}
		return dto.UsuarioResponseGetFindGmail{},http.StatusInternalServerError,fmt.Errorf("error con la base de datos: %w",err)
	}
	return dto.UsuarioResponseGetFindGmail{
		Id: findUsuario,
	},http.StatusOK,nil
}