package services

import (
	"api/Chofer/dto"
	"api/Chofer/ent"
	"context"
	"fmt"
	"net/http"
)

type VehiculoServices struct {
	client *ent.Client
}

func NewVehiculoServices(client *ent.Client) *VehiculoServices{
	return &VehiculoServices{
		client: client,
	}
}
func (s *VehiculoServices) GetAllVehiculo(ctx context.Context)([]dto.VehiculoResponse,error){
	allVehiculos,err:=s.client.Vehiculo.Query().All(ctx)
	if err!=nil {
		return []dto.VehiculoResponse{},fmt.Errorf("error al consultar la base de datos: %w",err)
	}
	var listaVehiculo []dto.VehiculoResponse
	for _, item := range allVehiculos {
		datosVehiculo:=dto.VehiculoResponse{
			Id: item.ID,
			Marca: item.Marca,
			Modelo: item.Modelo,
			Año: item.Anio,
			Placa: item.Placa,
		}
		listaVehiculo = append(listaVehiculo, datosVehiculo)
	}
	return listaVehiculo,nil
}
func (s *VehiculoServices) CreateVehiculo(ctx context.Context, input dto.VehiculoCreate)(dto.VehiculoResponse,int,error){
	tx,err:=s.client.Tx(ctx)
	if err!=nil {
		return dto.VehiculoResponse{},http.StatusInternalServerError,fmt.Errorf("error al crear tx: %w",err)
	}
	defer tx.Rollback()
	vehiculoCreado,err:=tx.Vehiculo.
		Create().
		SetMarca(input.Marca).
		SetModelo(input.Modelo).
		SetAnio(input.Año).
		SetPlaca(input.Placa).
		Save(ctx)
	if err!=nil {
		if ent.IsConstraintError(err) {
			return dto.VehiculoResponse{},http.StatusConflict,fmt.Errorf("el vehiculo ya existe")
		}
		return dto.VehiculoResponse{},http.StatusInternalServerError,fmt.Errorf("error al crear vehiculo: %w",err)
	}
	if err:=tx.Commit();err!=nil {
		return dto.VehiculoResponse{},http.StatusInternalServerError,fmt.Errorf("error la hacer commit: %w",err)
	}
	return dto.VehiculoResponse{
		Id: vehiculoCreado.ID,
		Marca: vehiculoCreado.Marca,
		Modelo: vehiculoCreado.Modelo,
		Año: vehiculoCreado.Anio,
		Placa: vehiculoCreado.Placa,
	},http.StatusOK,nil
}
func (s *VehiculoServices) UpdateVehiculo(ctx context.Context,id int,input dto.VehiculoUpdate)(dto.VehiculoResponse,int,error){
	tx,err:=s.client.Tx(ctx)
	if err!=nil {
		return dto.VehiculoResponse{},http.StatusInternalServerError,fmt.Errorf("error al crear tx: %w",err)
	}
	defer tx.Rollback()
	updateBuilder:=tx.Vehiculo.UpdateOneID(id)
	if input.Usuario_id!=0 {
		updateBuilder.SetChoferID(input.Usuario_id)
	}
	if input.Marca!="" {
		updateBuilder.SetMarca(input.Marca)
	}
	if input.Modelo!="" {
		updateBuilder.SetModelo(input.Modelo)
	}
	if input.Año!=0 {
		updateBuilder.SetAnio(input.Año)
	}
	if input.Placa!="" {
		updateBuilder.SetPlaca(input.Placa)
	}
	vehiculoUpdate,err:=updateBuilder.Save(ctx)

	if err!=nil {
		if ent.IsNotFound(err) {
			return dto.VehiculoResponse{},http.StatusNotFound,fmt.Errorf("vehiculo no encotrado: %w",err)
		}
		if ent.IsConstraintError(err) {
			return dto.VehiculoResponse{},http.StatusConflict,fmt.Errorf("la placa ya existe en otro vehiculo: %w",err)
		}
		return dto.VehiculoResponse{},http.StatusInternalServerError,fmt.Errorf("error al actulizar vehiculo: %w",err)
	}
	if err:=tx.Commit();err!=nil {
		return dto.VehiculoResponse{},http.StatusInternalServerError,fmt.Errorf("error al hacer commit: %w",err)
	}

	return dto.VehiculoResponse{
		Id: vehiculoUpdate.ID,
		Marca: vehiculoUpdate.Marca,
		Modelo: vehiculoUpdate.Modelo,
		Año: vehiculoUpdate.Anio,
		Placa: vehiculoUpdate.Placa,
	},http.StatusOK,nil	
}