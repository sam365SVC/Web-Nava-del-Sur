package services

import (
	"ApiChofer/dto"
	"ApiChofer/ent"
	"ApiChofer/ent/admin"
	responseapi "ApiChofer/responseAPI"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type AdminServices struct {
	client *ent.Client
	baseURL string
}

func NewAdminServices(client *ent.Client,baseURL string) *AdminServices{
	return &AdminServices{
		client: client,
		baseURL: baseURL,
	}	
}
func (s *AdminServices)GetAllAdmin(ctx context.Context)([]dto.AdminResponse,error){
	allAdmin,err:=s.client.Admin.Query().All(ctx)
	if err!=nil {
		return nil,fmt.Errorf("error al obtener admins: %w",err)
	}
	var listaAdmins []dto.AdminResponse
	for _, item := range allAdmin {
		datosAdmin:=dto.AdminResponse{
			Id: item.ID,
			ApiChoferId: item.APIChoferID,
			Rol: item.Rol.String(),
		}
		listaAdmins = append(listaAdmins, datosAdmin)
	}
	return listaAdmins,nil
}

func (s *AdminServices)CreateAdmin(ctx context.Context,input dto.AdminCreate) (dto.AdminResponse,int,error){
	requestBody,err:=json.Marshal(dto.ApiUsuarioInputFindGmail{
		Gmail: input.Email,
	})
	if err!=nil {
		return dto.AdminResponse{},http.StatusInternalServerError,fmt.Errorf("error creando JSON: %w",err)
	}
	url:=s.baseURL+"/api/v1/usuario/buscar/email"
	req,err:=http.NewRequestWithContext(ctx,"POST",url,bytes.NewBuffer(requestBody))
	if err!=nil {
		return dto.AdminResponse{},http.StatusInternalServerError,fmt.Errorf("error creando request: %w",err)
	}
	req.Header.Set("Content-Type","application/json")
	clienteHttp:=&http.Client{Timeout: 5*time.Second}

	resp,err:=clienteHttp.Do(req)
	if err!=nil {
		return dto.AdminResponse{},http.StatusBadGateway,fmt.Errorf("error contactando API chofer: %w",err)
	}
	defer resp.Body.Close()
	if resp.StatusCode!=http.StatusOK {
		return dto.AdminResponse{},resp.StatusCode,fmt.Errorf("la API chofer respondio con un status: %d",resp.StatusCode)
	}

	var datosAdmin responseapi.GetFindEmail
	if err:=json.NewDecoder(resp.Body).Decode(&datosAdmin);err!=nil {
		return dto.AdminResponse{},http.StatusInternalServerError,fmt.Errorf("error al decodificar respuesta de admin: %w",err)
	}
	tx,err:=s.client.Tx(ctx)
	if err!=nil {
		return dto.AdminResponse{},http.StatusInternalServerError,fmt.Errorf("error al hacer transaccion: %w",err)
	}
	var AdminId int

	AdminId,err=tx.Admin.
		Query().
		Where(admin.APIChoferID(datosAdmin.Id)).
		OnlyID(ctx)
	if err!=nil{
		if !ent.IsNotFound(err) {
			return dto.AdminResponse{},http.StatusInternalServerError,fmt.Errorf("error al buscar admin: %w",err)
		}
		createAdmin,err:=tx.Admin.
			Create().
			SetAPIChoferID(datosAdmin.Id).
			SetRol(admin.Rol(input.Rol)).
			Save(ctx)
		if err!=nil {
			tx.Rollback()
			return dto.AdminResponse{},http.StatusInternalServerError,fmt.Errorf("error al crear admin: %w",err)
		}
		AdminId=createAdmin.ID
	}
	passwordStr:=fmt.Sprintf("NDS.%d",datosAdmin.CI)
	passwordService:=NewPasswordService()
	Hash,Salt,Algoritmo,err:=passwordService.HashPassword(passwordStr)
	if err!=nil {
		tx.Rollback()
		return dto.AdminResponse{},http.StatusInternalServerError,err
	}
	_,err=tx.PasswordAdmin.
		Create().
		SetPasswordHash(Hash).
		SetPasswordSalt(Salt).
		SetAlgoritmo(Algoritmo).
		SetAdminID(AdminId).
		Save(ctx)
	if err!=nil {
		tx.Rollback()
		return dto.AdminResponse{},http.StatusInternalServerError,fmt.Errorf("error al crear contraseña: %w",err)
	}
	if err:=tx.Commit();err!=nil {
		return dto.AdminResponse{},http.StatusInternalServerError,fmt.Errorf("error haciendo commit de la transaccion: %w",err)
	}
	return dto.AdminResponse{
		Id:AdminId,
		ApiChoferId: datosAdmin.Id,
		Rol: input.Rol,
	},http.StatusCreated,nil
}

func (s *AdminServices) UpdateAdmin(ctx context.Context,input dto.AdminUpdate){
	
}
func (s *AdminServices)LoggindAdmin(ctx context.Context,responseApiUsuario dto.ApiUsuarioResponseFindGmail,password string)(int,string,int,error){
	tx,err:=s.client.Tx(ctx)
	if err!=nil {
		return 0,"",http.StatusInternalServerError,fmt.Errorf("error iniciando tx: %w",err)
	}
	defer tx.Rollback()
	admindPassword,err:=tx.Admin.
		Query().
		Where(admin.APIChoferID(responseApiUsuario.Id)).
		WithPasswordAdmin().
		Only(ctx)
	if err!=nil {
		if ent.IsNotFound(err) {
			return 0,"",http.StatusNotFound,fmt.Errorf("error no se encontro al admin")
		}
		return 0,"",http.StatusInternalServerError,fmt.Errorf("error DB: %w",err)
	}
	if admindPassword.Edges.PasswordAdmin==nil {
		return 0,"",http.StatusInternalServerError,fmt.Errorf("inconsistencia grave: el usuario existe pero no tiene contraseña asignada")
	}

	passwordService:=NewPasswordService()

	verify:=passwordService.verifyPassword(admindPassword.Edges.PasswordAdmin.Algoritmo,
											password,
											admindPassword.Edges.PasswordAdmin.PasswordHash,
											admindPassword.Edges.PasswordAdmin.PasswordSalt)
	
	if !verify {
		return 0,"",http.StatusUnauthorized,nil
	}
	if err:=tx.Commit();err!=nil {
		return 0,"",http.StatusInternalServerError,err
	}
	return admindPassword.ID,string(admindPassword.Rol),http.StatusOK,nil
}