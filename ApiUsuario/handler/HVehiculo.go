package handler

import (
	"api/Chofer/dto"
	"api/Chofer/services"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type VehiculoHandler struct {
	service  *services.VehiculoServices
	validato *validator.Validate
}

func NewVehiculoHandler(service *services.VehiculoServices, validator *validator.Validate) *VehiculoHandler {
	return &VehiculoHandler{
		service:  service,
		validato: validator,
	}
}
func (h *VehiculoHandler) GetAll(c echo.Context) error {
	listVehiculos, err := h.service.GetAllVehiculo(c.Request().Context())
	if err != nil {
		c.Logger().Errorf("FALLO INTERNO GETALL VEHICULO: %v", err)
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "error conectandose a la base de datos",
		})
	}
	return c.JSON(http.StatusOK, listVehiculos)
}
func (h *VehiculoHandler) Create(c echo.Context) error {
	var body dto.VehiculoCreate

	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": "json invalido",
		})
	}
	if err := h.validato.Struct(&body); err != nil {
		errores := make(map[string]string)
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			for _, e := range validationErrors {
				switch e.Tag() {
				case "required":
					errores[e.Field()] = "este campo es obligatorio"
				case "max":
					errores[e.Field()] = fmt.Sprintf("no puede superar los %s caracteres", e.Param())
				case "gt":
					errores[e.Field()] = fmt.Sprintf("el valor debe ser mayor a %s", e.Param())
				case "is_pass":
					errores[e.Field()] = fmt.Sprintf("el valor debe ser menor que %d", time.Now().Year())
				case "is_placa":
					errores[e.Field()] = "formato inválido. Debe ser: 1234ABC o 123ABC (Mayúsculas)"
				default:
					errores[e.Field()] = "error de validacion: " + e.Tag()
				}
			}
		}
		return c.JSON(http.StatusBadRequest, echo.Map{
			"mensaje": "datos invalidos",
			"errores": errores,
		})
	}
	vehiculoCreate, status, err := h.service.CreateVehiculo(c.Request().Context(), body)
	if err != nil {
		c.Logger().Errorf("FALLO INTERNO CREATE VEHICULO: %v|%v", err, body)
		switch status {
		case http.StatusInternalServerError:
			return c.JSON(status, echo.Map{
				"error": "error interno",
			})
		case http.StatusConflict:
			return c.JSON(status, echo.Map{
				"error": "existe un vehiculo con la misma placa",
			})
		default:
			return c.JSON(status, echo.Map{
				"error": "comuniquese con soporte urgentemente",
			})
		}
	}
	return c.JSON(http.StatusCreated, vehiculoCreate)
}
func (h *VehiculoHandler) Update(c echo.Context) error {
	var body dto.VehiculoUpdate
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": "json invalido",
		})
	}
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": "id debe ser un numero entero",
		})
	}
	if err := h.validato.Struct(&body); err != nil {
		errores := make(map[string]string)
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			for _, e := range validationErrors {
				switch e.Tag() {
				case "required":
					errores[e.Field()] = "este campo es obligatorio"
				case "max":
					errores[e.Field()] = fmt.Sprintf("no puede superar los %s caracteres", e.Param())
				case "gt":
					errores[e.Field()] = fmt.Sprintf("el valor debe ser mayor a %s", e.Param())
				case "lt":
					errores[e.Field()] = fmt.Sprintf("el valor debe ser menor que %s", e.Param())
				case "is_placa":
					errores[e.Field()] = "formato inválido. Debe ser: 1234ABC o 123ABC (Mayúsculas)"
				default:
					errores[e.Field()] = "error de validacion: " + e.Tag()
				}
			}
		}
		return c.JSON(http.StatusBadRequest, echo.Map{
			"mensaje": "datos invalidos",
			"errores": errores,
		})
	}
	vehiculoUpdate, status, err := h.service.UpdateVehiculo(c.Request().Context(), id, body)
	if err != nil {
		c.Logger().Errorf("FALLO INTERNO - UPDATE VEHICULO: %v|INPUT:%v", err, body)
		switch status {
		case http.StatusInternalServerError:
			return c.JSON(status, echo.Map{
				"error": "error interno al procesar la actualización",
			})
		case http.StatusNotFound:
			return c.JSON(status, echo.Map{
				"error": "no se encontro el vehiculo",
			})
		case http.StatusConflict:
			return c.JSON(status, echo.Map{
				"error": "existe un vehiculo con la misma placa",
			})
		default:
			return c.JSON(status, echo.Map{
				"error": "comuniquese con soporte urgentemente",
			})
		}
	}
	return c.JSON(http.StatusOK, vehiculoUpdate)
}
