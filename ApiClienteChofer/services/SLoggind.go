package services

import (
	"ApiChofer/dto"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type LoggindServices struct{
	client 		*http.Client
	baseURL 	string
}

func NewLoggindServices(client *http.Client, baseURL string) *LoggindServices {
	if client==nil {
		client=&http.Client{Timeout: 5*time.Second}
	}
	return &LoggindServices{
		client: client,
		baseURL: baseURL,
	}
}

func (s *LoggindServices) GetFindEmail(ctx context.Context,input dto.ApiUsuarioInputFindGmail) (dto.ApiUsuarioResponseFindGmail,int, error) {
	ctx,cancel:=context.WithTimeout(ctx,5*time.Second)
	defer cancel()
	
	requestBody,err:=json.Marshal(input)
	if err!=nil {
		return dto.ApiUsuarioResponseFindGmail{},http.StatusInternalServerError,fmt.Errorf("error creando JSON: %w",err)
	}
	url:=s.baseURL+"/api/v1/usuario/buscar/email"
	req,err:=http.NewRequestWithContext(ctx,http.MethodPost,url,bytes.NewBuffer(requestBody))
	if err!=nil {
		return dto.ApiUsuarioResponseFindGmail{},http.StatusInternalServerError,fmt.Errorf("error creando request: %w",err)
	}
	req.Header.Set("Content-Type","application/json")
	resp,err:=s.client.Do(req)
	if err!=nil {
		return dto.ApiUsuarioResponseFindGmail{},http.StatusBadGateway,fmt.Errorf("error contactando API chofer: %w",err)
	}
	defer resp.Body.Close()
	if resp.StatusCode!=http.StatusOK {
		var errorResponse dto.ApiUsuarioError
		if err:=json.NewDecoder(resp.Body).Decode(&errorResponse);err==nil &&errorResponse.Error!=""{
			return dto.ApiUsuarioResponseFindGmail{},resp.StatusCode,fmt.Errorf("api usuario error: %s",errorResponse.Error)
		}
		return dto.ApiUsuarioResponseFindGmail{},resp.StatusCode,fmt.Errorf("api usuario respondio con status: %d",resp.StatusCode)
	}
	var datosAdmin dto.ApiUsuarioResponseFindGmail
	if err:=json.NewDecoder(resp.Body).Decode(&datosAdmin);err!=nil {
		return dto.ApiUsuarioResponseFindGmail{},http.StatusInternalServerError,fmt.Errorf("error al decoficar respuesta de api chofer: %w",err)
	}
	if datosAdmin.Id<=0 {
		return dto.ApiUsuarioResponseFindGmail{},http.StatusInternalServerError,fmt.Errorf("id invalido en la respuesta de api chofer")
	}
	return datosAdmin,http.StatusOK, nil
}
