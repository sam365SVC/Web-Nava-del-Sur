package handler

import (
	"api/Chofer/ent"
	"api/Chofer/ent/chofer"
	"net/http"
	"strconv"

	"api/Chofer/handler/dto"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type ChoferHandler struct {
	DB *ent.Client
}
var vadas=validator.New()

func (h *ChoferHandler)GetAll(c echo.Context)error {
	ctx:=c.Request().Context()

	choferes,err:=h.DB.Chofer.Query().WithVehiculo().All(ctx)

	if err!=nil {
		return c.JSON(http.StatusInternalServerError,echo.Map{
			"error":"error al obtener choferes: "+err.Error(),
		})
	}
	response:=make([]dto.ApiChoferResponse,0)

	for _, chofer := range choferes {
		choferResp:=dto.ChoferResponse{
			Id: chofer.ID,
			Nombre: chofer.Nombre,
			Apellido: chofer.Apellido,
			CI: chofer.CI,
			CI_expedido: chofer.CIExpedido,
			NumeroCel: chofer.NumeroCel,
			Gmail: chofer.Gmail,
		}
		var vehiculoResp dto.VehiculoResponse
		
		if chofer.Edges.Vehiculo!=nil {
			v:=chofer.Edges.Vehiculo
			vehiculoResp=dto.VehiculoResponse{
				Id: v.ID,
				Chofer_id: chofer.ID,
				Marca: v.Marca,
				Modelo: v.Modelo,
				Año: v.Anio,
				Placa: v.Placa,
			}
		}
		response=append(response, dto.ApiChoferResponse{
			Chofer: choferResp,
			Vehiculo: vehiculoResp,
		})
	}
	return c.JSON(http.StatusOK,response)
}
func (h *ChoferHandler)Create(c echo.Context)error{
	var body dto.ApiChoferCreate
	ctx:=c.Request().Context()

	if err:=c.Bind(&body);err!=nil {
		return c.JSON(http.StatusBadRequest,echo.Map{
			"error":"json invalido: "+err.Error(),
		})
	}
	if err:=vadas.Struct(&body);err!=nil {
		return c.JSON(http.StatusBadRequest,echo.Map{
			"error":"json invalido: "+err.Error(),
		})
	}
	tx,err:=h.DB.Tx(ctx)

	if err!=nil{
		return c.JSON(http.StatusInternalServerError,echo.Map{
			"error":"error iniciando transaccion",
		})
	}

	choferCreado,err:=tx.Chofer.Create().
		SetNombre(body.Chofer.Nombre).
		SetApellido(body.Chofer.Apellido).
		SetCI(body.Chofer.CI).
		SetCIExpedido(body.Chofer.CI_expedido).
		SetNumeroCel(body.Chofer.NumeroCel).
		SetGmail(body.Chofer.Gmail).
		Save(ctx)
	if err!=nil {
		tx.Rollback()
		return c.JSON(http.StatusInternalServerError,echo.Map{
			"error":"error al crear chofer: "+err.Error(),
		})
	}
	vehiculoCreado,err:=tx.Vehiculo.Create().
		SetMarca(body.Vehiculo.Marca).
		SetModelo(body.Vehiculo.Modelo).
		SetAnio(body.Vehiculo.Año).
		SetPlaca(body.Vehiculo.Placa).
		SetChoferID(choferCreado.ID).
		Save(ctx)
	if err!=nil {
		tx.Rollback()
		return c.JSON(http.StatusInternalServerError,echo.Map{
			"error":"error al crear vehiculo: "+err.Error(),
		})
	}

	if err:=tx.Commit();err!=nil {
		return c.JSON(http.StatusInternalServerError,echo.Map{
			"error":"Error al confirmar datos",
		})
	}
	response:=dto.ApiChoferResponse{
		Chofer: dto.ChoferResponse{
			Id: choferCreado.ID,
			Nombre: choferCreado.Nombre,
			Apellido: choferCreado.Apellido,
			CI: choferCreado.CI,
			CI_expedido: choferCreado.CIExpedido,
			NumeroCel: choferCreado.NumeroCel,
			Gmail: choferCreado.Gmail,
		},
		Vehiculo: dto.VehiculoResponse{
			Id: vehiculoCreado.ID,
			Chofer_id: choferCreado.ID,
			Marca: vehiculoCreado.Marca,
			Modelo: vehiculoCreado.Modelo,
			Año: vehiculoCreado.Anio,
			Placa: vehiculoCreado.Placa,
		},
	}

	return c.JSON(http.StatusCreated,response)
}
func (h *ChoferHandler)GetFindGmail(c echo.Context)error{
	type RequestGmail struct{
		Email string `json:"email" validate:"required,email"`
	}
	var body RequestGmail
	ctx:=c.Request().Context()
	if err:=c.Bind(&body);err!=nil {
		return c.JSON(http.StatusBadRequest,echo.Map{
			"error":"json invalido: "+err.Error(),
		})
	}
	if err:=vadas.Struct(&body);err!=nil {
		return c.JSON(http.StatusBadRequest,echo.Map{
			"error":"json invalido: "+err.Error(),
		})
	}
	Id,err:=h.DB.Chofer.
		Query().
		Where(chofer.GmailEQ(body.Email)).
		OnlyID(ctx)
	if err!=nil {
		if ent.IsNotFound(err) {
			return c.JSON(http.StatusNotFound,echo.Map{
				"error":"no existe ningun chofer con ese correo",
			})
		}
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error":"error de DB: "+err.Error(),
		})
	}
	
	return c.JSON(http.StatusOK,echo.Map{
		"id":Id,
	})
}
func (h *ChoferHandler)Update(c echo.Context) error{
	ctx:=c.Request().Context()
	var body dto.ApiChoferUpdate
	if err:=c.Bind(&body);err!=nil {
		return c.JSON(http.StatusBadRequest,echo.Map{
			"error":"json invalido: "+err.Error(),
		})
	}
	
	IDStr:=c.Param("id")
	Id,err:=strconv.Atoi(IDStr)
	if err!=nil {
		return c.JSON(http.StatusBadRequest,echo.Map{
			"error":"id debe ser un numero",
		})
	}
	if err:=vadas.Struct(&body);err!=nil{
		return c.JSON(http.StatusBadRequest,echo.Map{
			"error":"json invalido: "+err.Error(),
		})
	}

	tx,err:=h.DB.Tx(ctx)
	if err!=nil {
		return c.JSON(http.StatusInternalServerError,echo.Map{
			"error":"error iniciando transaccion: "+err.Error(),
		})
	}
	u:=tx.Chofer.UpdateOneID(Id)

	if body.Chofer.Nombre!=nil {
		u.SetNombre(*body.Chofer.Nombre)
	}
	if body.Chofer.Apellido!=nil {
		u.SetApellido(*body.Chofer.Apellido)
	}
	if body.Chofer.CI!=nil {
		u.SetCI(*body.Chofer.CI)
	}
	if body.Chofer.CI_expedido!=nil{
		u.SetCIExpedido(*body.Chofer.CI_expedido)
	}
	if body.Chofer.NumeroCel!=nil {
		u.SetNumeroCel(*body.Chofer.NumeroCel)
	}
	if body.Chofer.Gmail!=nil {
		u.SetGmail(*body.Chofer.Gmail)
	}
	updateChofer,err:=u.Save(ctx)
	if err!=nil {
		tx.Rollback()
		return c.JSON(http.StatusInternalServerError,echo.Map{
			"error":""+err.Error(),
		})
	}
	hasVehiculoUpdate:=body.Vehiculo.Marca!=nil||body.Vehiculo.Modelo!=nil||body.Vehiculo.Año!=nil||body.Vehiculo.Placa!=nil
	if hasVehiculoUpdate {
		vehiculoId,err:=tx.Chofer.QueryVehiculo(updateChofer).OnlyID(ctx)
		if err!=nil {
			tx.Rollback()
			return c.JSON(http.StatusInternalServerError,echo.Map{
				"error":"el chofer no tiene vehiculo asigado para actualizar",
			})
		}
		uv:=tx.Vehiculo.UpdateOneID(vehiculoId)
		if body.Vehiculo.Marca!=nil {
			uv.SetMarca(*body.Vehiculo.Marca)
		}
		if body.Vehiculo.Modelo!=nil {
			uv.SetModelo(*body.Vehiculo.Modelo)
		}
		if body.Vehiculo.Año!=nil {
			uv.SetAnio(*body.Vehiculo.Año)
		}
		if body.Vehiculo.Placa!=nil {
			uv.SetPlaca(*body.Vehiculo.Placa)
		}
		if err:=uv.Exec(ctx);err!=nil {
			tx.Rollback()
			return c.JSON(http.StatusInternalServerError,echo.Map{
				"error":"error actulizando vehiculo: %w"+err.Error(),
			})
		}
	}
	if err:=tx.Commit();err!=nil {
		return  c.JSON(http.StatusInternalServerError,echo.Map{
			"error":"error haciendo commit: %w"+err.Error(),
		})
	}
	return c.JSON(http.StatusOK, echo.Map{"message": "Actualizado",})
}
func (h *ChoferHandler)GetFindCI(c echo.Context) error{
	var body dto.ChoferGetCI
	ctx:=c.Request().Context()

	if err:=c.Bind(&body);err!=nil {
		return c.JSON(http.StatusBadRequest,echo.Map{
			"error":"json invalido: "+err.Error(),
		})
	}
	if err:=vadas.Struct(body);err!=nil {
		return c.JSON(http.StatusBadRequest,echo.Map{
			"error":"json invalido: "+err.Error(),
		})
	}
	tx,err:=h.DB.Tx(ctx)
	if err!=nil {
		return c.JSON(http.StatusInternalServerError,echo.Map{
			"error":"inciando transaccion: "+err.Error(),
		})
	}
	GetUsuario,err:=tx.Chofer.
		Query().
		Where(chofer.CI(int32(body.CI))).
		WithVehiculo().
		First(ctx)
	if err!=nil {
		return c.JSON(http.StatusNotFound,echo.Map{
			"error":"chofer no encontrado: "+err.Error(),
		})
	}
	if GetUsuario.Edges.Vehiculo==nil {
		return c.JSON(http.StatusInternalServerError,echo.Map{
			"error":"el chofer no tiene vehiculo",
		})
	}
	if err := tx.Commit(); err != nil {
        return c.JSON(http.StatusInternalServerError, echo.Map{"error": "error commit transaction"})
    }
	return c.JSON(http.StatusOK,echo.Map{
		"id":GetUsuario.ID,
		"placa":GetUsuario.Edges.Vehiculo.Placa,
	})
}