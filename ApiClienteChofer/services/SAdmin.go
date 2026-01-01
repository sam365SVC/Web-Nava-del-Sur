package services

import (
	requestloggind "ApiChofer/RequestLoggind"
	"ApiChofer/dto"
	"ApiChofer/ent"
	"ApiChofer/ent/admin"
	responseapi "ApiChofer/responseAPI"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type AdminServices struct {
	client *ent.Client
}

func NewAdminServices(client *ent.Client) *AdminServices{
	return &AdminServices{
		client: client,
	}	
}

func (s *AdminServices)CreateAdmin(ctx context.Context,email string) (dto.AdminResponse,error){
	requestBody,err:=json.Marshal(map[string]string{
		"email":email,
	})
	if err!=nil {
		return dto.AdminResponse{},fmt.Errorf("error creando JSON: %w",err)
	}
	req,err:=http.NewRequestWithContext(ctx,"POST","http://api-chofer:8080/chofer/email",bytes.NewBuffer(requestBody))
	if err!=nil {
		return dto.AdminResponse{},fmt.Errorf("error creando request: %w",err)
	}
	req.Header.Set("Content-Type","application/json")
	clienteHttp:=&http.Client{}

	resp,err:=clienteHttp.Do(req)
	if err!=nil {
		return dto.AdminResponse{},fmt.Errorf("error contactando API chofer: %w",err)
	}
	defer resp.Body.Close()
	if resp.StatusCode!=http.StatusOK {
		return dto.AdminResponse{},fmt.Errorf("la API chofer respondio con un status: %d",resp.StatusCode)
	}

	var datosAdmin responseapi.GetFindEmail
	if err:=json.NewDecoder(req.Body).Decode(&datosAdmin);err!=nil {
		return dto.AdminResponse{},fmt.Errorf("error al decodificar respuesta de admin: %w",err)
	}
	tx,err:=s.client.Tx(ctx)
	if err!=nil {
		return dto.AdminResponse{},fmt.Errorf("error al hacer transaccion: %w",err)
	}
	var AdminId int

	AdminId,err=tx.Admin.
		Query().
		Where(admin.APIChoferID(datosAdmin.Id)).
		OnlyID(ctx)
	if err!=nil{
		if !ent.IsNotFound(err) {
			return dto.AdminResponse{},fmt.Errorf("error al buscar admin: %w",err)
		}
		createAdmin,err:=tx.Admin.
			Create().
			SetAPIChoferID(datosAdmin.Id).
			Save(ctx)
		if err!=nil {
			tx.Rollback()
			return dto.AdminResponse{},fmt.Errorf("error al crear admin: %w",err)
		}
		AdminId=createAdmin.ID
	}
	passwordStr:=fmt.Sprintf("NDS.%d",datosAdmin.CI)
	passwordService:=NewPasswordService()
	Hash,Salt,Algoritmo,err:=passwordService.HashPassword(passwordStr)
	if err!=nil {
		tx.Rollback()
		return dto.AdminResponse{},err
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
		return dto.AdminResponse{},fmt.Errorf("error al crear contraseña")
	}
	if err:=tx.Commit();err!=nil {
		return dto.AdminResponse{},fmt.Errorf("error haciendo commit de la transaccion: %w",err)
	}
	return dto.AdminResponse{
		Id:AdminId,
		ApiChoferId: datosAdmin.Id,
	},nil
}
func (s *AdminServices)LoggindAdmin(ctx context.Context,inputLoggind requestloggind.RequestLoggind)(int,string,bool,int,error){
	baseURL:=os.Getenv("API_CHOFER_URL")
	loggindService:=NewLoggindServices(nil,baseURL)
	UsuarioId,status,err:=loggindService.GetFindEmail(ctx,inputLoggind.UserName)
	if err!=nil{
		return 0,"",false,status,err
	}
	tx,err:=s.client.Tx(ctx)
	if err!=nil {
		return 0,"",false,http.StatusInternalServerError,fmt.Errorf("error iniciando tx: %w",err)
	}
	defer tx.Rollback()
	admindPassword,err:=tx.Admin.
		Query().
		Where(admin.APIChoferID(UsuarioId)).
		WithPasswordAdmin().
		Only(ctx)
	if err!=nil {
		if ent.IsNotFound(err) {
			return 0,"",false,http.StatusNotFound,fmt.Errorf("error no se encontro al admin")
		}
		return 0,"",false,http.StatusInternalServerError,fmt.Errorf("error DB: %w",err)
	}
	if admindPassword.Edges.PasswordAdmin==nil {
		return 0,"",false,http.StatusInternalServerError,fmt.Errorf("inconsistencia grave: el usuario existe pero no tiene contraseña asignada")
	}

	passwordService:=NewPasswordService()

	verify:=passwordService.verifyPassword(admindPassword.Edges.PasswordAdmin.Algoritmo,
											inputLoggind.Password,
											admindPassword.Edges.PasswordAdmin.PasswordHash,
											admindPassword.Edges.PasswordAdmin.PasswordSalt)
	
	if !verify {
		return 0,"",false,http.StatusUnauthorized,nil
	}
	if err:=tx.Commit();err!=nil {
		return 0,"",false,http.StatusInternalServerError,err
	}
	return admindPassword.ID,string(admindPassword.Rol),verify,http.StatusOK,nil
}