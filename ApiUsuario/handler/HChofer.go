package handler

import (
	"api/Chofer/dto"
	"api/Chofer/services"
	"fmt"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type ChoferHandler struct {
	service  *services.ChoferServices
	validato *validator.Validate
}

func NewChoferHandler(service *services.ChoferServices, validator *validator.Validate) *ChoferHandler {
	return &ChoferHandler{
		service:  service,
		validato: validator,
	}
}

func (h *ChoferHandler) GetAll(c echo.Context) error {
	listaChoferes, err := h.service.GetAllChofer(c.Request().Context())
	if err != nil {
		c.Logger().Errorf("FALLO INTERNO GETALL CHOFER: %v", err)
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "error conectandose a la base de datos",
		})
	}
	return c.JSON(http.StatusOK, listaChoferes)
}
func (h *ChoferHandler) Create(c echo.Context) error {
	var body dto.ChoferCreate
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{
			"error": "",
		})
	}
	if err := h.validato.Struct(&body); err != nil {
		errores := make(map[string]string)
		if validationErrors, ok := err.(validator.ValidationErrors); ok {
			for _, e := range validationErrors {
				// Usamos Namespace() para saber si el error es de Chofer o Vehiculo
				// Ej: "ChoferCreate.Chofer.Nombre" -> "Chofer.Nombre"
				fieldName := e.Namespace()
				// O puedes usar e.StructNamespace() si prefieres limpiar el nombre

				msg := ""
				switch e.Tag() {
				case "required":
					msg = "este campo es obligatorio"
				case "max":
					msg = fmt.Sprintf("no puede superar los %s caracteres", e.Param())
				case "gt":
					msg = fmt.Sprintf("el valor debe ser mayor a %s", e.Param())
				case "lt":
					msg = fmt.Sprintf("el valor debe ser menor a %s", e.Param())
				case "email":
					msg = "debe ser un correo válido"
				case "datetime":
					msg = "formato fecha inválido (dd/mm/yyyy)"
				case "oneof":
					msg = "opción no válida"
				case "is_placa":
					msg = "formato de placa inválido"
				default:
					msg = "error de validacion: " + e.Tag()
				}
				errores[fieldName] = msg
			}
		}
		return c.JSON(http.StatusBadRequest, echo.Map{
			"mensaje": "datos de entrada inválidos",
			"errores": errores,
		})
	}
	choferCreate, status, err := h.service.CreateChofer(c.Request().Context(), body)
	if err != nil {
		c.Logger().Errorf("FALLO INTERNO CREATE CHOFER: %v|INPUT: %v", err, body)
		switch status {
		case http.StatusInternalServerError:
			return c.JSON(status, echo.Map{
				"error": "error interno",
			})
		case http.StatusConflict:
			return c.JSON(status, echo.Map{
				"error": "usuario o vehiculo ya esta reguistrado",
			})
		default:
			return c.JSON(status, echo.Map{
				"error": "comuniquese con soporte urgentemente",
			})
		}
	}
	return c.JSON(http.StatusCreated, choferCreate)
}
func (h *ChoferHandler) GetFindCI(c echo.Context) error {
	var body dto.ChoferInputGetFindCI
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
				case "gt":
					errores[e.Field()] = fmt.Sprintf("el valor debe ser mayor a %s", e.Param())
				case "lt":
					errores[e.Field()] = fmt.Sprintf("el valor debe ser menor a %s", e.Param())
				default:
					errores[e.Field()] = "error de validacion: " + e.Tag()
				}
			}
		}
		return c.JSON(http.StatusBadRequest, errores)
	}
	findChofer, status, err := h.service.GetFindCIChofer(c.Request().Context(), body)
	if err != nil {
		c.Logger().Errorf("FALLO INTERNO FINDCI CHOFER: %v|INPUT: %v", err, body)
		switch status {
		case http.StatusInternalServerError:
			return c.JSON(status, echo.Map{
				"error": "fallo interno",
			})
		case http.StatusNotFound:
			return c.JSON(status, echo.Map{
				"error": "chofer no encontrado",
			})
		default:
			return c.JSON(status, echo.Map{
				"error": "comuniquese con soporte urgentemente",
			})
		}
	}
	return c.JSON(http.StatusOK, findChofer)
}
