package handler

import (
	"ApiChofer/dto"
	"ApiChofer/services"
	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type ClienteChoferrHandler struct {
	service *services.ClienteChoferServices
}
var vadas=validator.New()

func NewClienteChoferHadler(service *services.ClienteChoferServices)*ClienteChoferrHandler{
	return &ClienteChoferrHandler{
		service: service,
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
	if err:=vadas.Struct(&input);err!=nil {
		return c.JSON(http.StatusBadRequest,echo.Map{
			"error":"error en la validacion: "+err.Error(),
		})
	}
	resp,err:=h.service.CreateClienteChofer(c.Request().Context(),input)
	if err!=nil {
		return c.JSON(http.StatusInternalServerError,echo.Map{
			"error":""+err.Error(),
		})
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