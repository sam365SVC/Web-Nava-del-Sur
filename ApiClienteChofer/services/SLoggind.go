package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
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

func (s *LoggindServices) GetFindEmail(ctx context.Context,email string) (int, int, error) {
	ctx,cancel:=context.WithTimeout(ctx,5*time.Second)
	defer cancel()
	requestBody,err:=json.Marshal(map[string]string{
		"email":email,
	})
	if err!=nil {
		return 0,http.StatusInternalServerError,fmt.Errorf("error creando JSON: %w",err)
	}
	url:=s.baseURL+"/chofer/email"

	req,err:=http.NewRequestWithContext(ctx,http.MethodPost,url,bytes.NewBuffer(requestBody))
	if err!=nil {
		return 0,http.StatusInternalServerError,fmt.Errorf("error creando request: %w",err)
	}
	req.Header.Set("Content-Type","application/json")
	resp,err:=s.client.Do(req)
	if err!=nil {
		return 0,http.StatusBadGateway,fmt.Errorf("error contactando API chofer: %w",err)
	}
	defer resp.Body.Close()
	if resp.StatusCode!=http.StatusOK {
		limited,_:=io.ReadAll(io.LimitReader(resp.Body,4096))
		_=limited
		return 0,http.StatusBadGateway,fmt.Errorf("la API Chofer respondio con un status: %d",resp.StatusCode)
	}
	type ApiChoferId struct{
		Id	int	`json:"id"`
	}
	var datosAdmin ApiChoferId
	if err:=json.NewDecoder(resp.Body).Decode(&datosAdmin);err!=nil {
		return 0,http.StatusInternalServerError,fmt.Errorf("error al decoficar respuesta de api chofer: %w",err)
	}
	if datosAdmin.Id<=0 {
		return 0,http.StatusInternalServerError,fmt.Errorf("id invalido en la respuesta de api chofer")
	}
	return datosAdmin.Id,http.StatusOK, nil
}
