package handler

import (
	"ApiChofer/dto"
	"ApiChofer/services"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type ClienteChoferrHandler struct {
	service *services.ClienteChoferServices
	validato *validator.Validate
}

func NewClienteChoferHadler(service *services.ClienteChoferServices,validato *validator.Validate)*ClienteChoferrHandler{
	return &ClienteChoferrHandler{
		service: service,
		validato: validato,
	}
}
func (h *ClienteChoferrHandler)GetAll(c echo.Context) error{
	lista,err:=h.service.GetAllClienteChofer(c.Request().Context())
	if err!=nil {
		return c.JSON(http.StatusInternalServerError,echo.Map{
			"error":err.Error(),
		})
	}
	return c.JSON(http.StatusOK,lista)
}

func (h *ClienteChoferrHandler)Create(c echo.Context) error{
	var input dto.ClienteChoferCreate

	if err:=c.Bind(&input);err!=nil {
		return c.JSON(http.StatusBadRequest,echo.Map{
			"error":"Datos invalidos",
		})
	}
	if err:=h.validato.Struct(&input);err!=nil {
		errores:=make(map[string]string)
		if validatorErrors,ok:=err.(validator.ValidationErrors);ok {
			for _, e := range validatorErrors {
				switch e.Tag() {
				case "required":
					errores[e.Field()]="este campo es obligatorio"
				case "gt":
					errores[e.Field()]=fmt.Sprintf("deber ser mayos a %s",e.Param())
				case "gte":
					errores[e.Field()]=fmt.Sprintf("debe ser mayor o igual a %s",e.Param())
				case "lte":
					errores[e.Field()]=fmt.Sprintf("debe ser menor o igual a %s",e.Param())
				case "is_gea":
					errores[e.Field()]="el formato debe ser 1234AAA o 123AAA"
				default:
					errores[e.Field()]="error de validacion: " + e.Tag()
				}
			}
		}
		return c.JSON(http.StatusBadRequest, echo.Map{
			"mensaje": "datos incorrectos",
			"errores": errores,
		})
	}
	resp,status,err:=h.service.CreateClienteChofer(c.Request().Context(),input)
	if err!=nil {
		c.Logger().Errorf("FALLO INTERNO CREATE CLIENTE CHOFER: %v|INPUT: %v",err,input)
		switch status {
		case http.StatusInternalServerError:
			return c.JSON(status,echo.Map{
				"error":"fallo la aplicacion intente denuevo",
			})
		case http.StatusBadGateway:
			return c.JSON(status,echo.Map{
				"error":"error contactando Api Usuario",
			})
		case http.StatusConflict:
			return c.JSON(status,echo.Map{
				"error":"no se puede crear clientes repetidos",
			})
		case http.StatusNotFound:
			return c.JSON(http.StatusInternalServerError,echo.Map{
				"error":"usuario no encontrado",
			})
		default:
			return c.JSON(http.StatusInternalServerError,echo.Map{
				"error":"comuniquese con soporte urgentemente",
			})
		}
	}
	return c.JSON(http.StatusCreated,resp)
}
func (h *ClienteChoferrHandler) Delete(c echo.Context) error{
	idStr:=c.Param("id")
	id,err:=strconv.Atoi(idStr)
	if err!=nil {
		return c.JSON(http.StatusBadRequest,echo.Map{
			"error":"error no introdujo numero",
		})
	}
	status,err:=h.service.DeleteClienteChofer(c.Request().Context(),id)
	if status==500 {
		return c.JSON(http.StatusInternalServerError,echo.Map{
			"error":err.Error(),
		})
	}
	if status==404 {
		return c.JSON(http.StatusNotFound,echo.Map{
			"error":err.Error(),
		})
	}
	return c.JSON(http.StatusOK,echo.Map{
		"mensaje":"cliente chofer borrado con exito",
	})
}