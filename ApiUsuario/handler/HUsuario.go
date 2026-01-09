package handler

import (
	"api/Chofer/dto"
	"api/Chofer/services"
	"fmt"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type UsuarioHandler struct {
	service  *services.UsuarioServices
	validato *validator.Validate
}

func NewUsuarioHandler(service *services.UsuarioServices, validator *validator.Validate) *UsuarioHandler {
	return &UsuarioHandler{
		service:  service,
		validato: validator,
	}
}

func (h *UsuarioHandler) GetAll(c echo.Context) error {
	listaUsuarios, err := h.service.GetAllUsuario(c.Request().Context())
	if err != nil {
		c.Logger().Errorf("FALLO INTERNO -ALL USUARIO: %v", err)
		return c.JSON(http.StatusInternalServerError, echo.Map{
			"error": "error conectandose a la base de datos",
		})
	}
	return c.JSON(http.StatusOK, listaUsuarios)
}
func (h *UsuarioHandler) Create(c echo.Context) error {
	var body dto.UsuarioCreate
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
					errores[e.Field()] = "Este campo es obligatorio"
				case "max":
					errores[e.Field()] = fmt.Sprintf("no puede superar los %s caracteres", e.Param())
				case "is_name":
					errores[e.Field()] = "este campo no puede tener numeros"
				case "have_gte_14_years":
					errores[e.Field()] = "el usuario debe tener 14 o mas años de edad"
				case "datetime":
					errores[e.Field()] = "El formato debe ser dd/mm/yyyy (ej:02/01/2006)"
				case "gt":
					errores[e.Field()] = fmt.Sprintf("el valor debe ser mayor a %s", e.Param())
				case "lt":
					errores[e.Field()] = fmt.Sprintf("el valor debe ser menor a %s", e.Param())
				case "oneof":
					errores[e.Field()] = "Debe ser una expedición válida (ej: SC, LP, CB)"
				case "email":
					errores[e.Field()] = "no ingreso un correo electronico"
				default:
					errores[e.Field()] = "error de validacion: " + e.Tag()
				}
			}
		}
		return c.JSON(http.StatusBadRequest, echo.Map{
			"mensaje": "datos incorrectos",
			"errores": errores,
		})
	}
	usuarioCreate, status, err := h.service.CreateUsuario(c.Request().Context(), body)
	if err != nil {
		c.Logger().Errorf("FALLO INTERNO - CREATE USUARIO: %v |INPUT:%v", err, body)
		switch status {
		case http.StatusInternalServerError:
			return c.JSON(status, echo.Map{
				"error": "error interno",
			})
		case http.StatusConflict:
			return c.JSON(status, echo.Map{
				"error": "el usuario ya existe",
			})
		default:
			return c.JSON(status, echo.Map{
				"error":"comuniquese urgentemente con soporte",
			})
		}
	}

	return c.JSON(http.StatusCreated, dto.UsuarioResponse{
		Id:              usuarioCreate.Id,
		Nombre:          usuarioCreate.Nombre,
		Apellido:        usuarioCreate.Apellido,
		FechaNacimiento: usuarioCreate.FechaNacimiento,
		CI:              usuarioCreate.CI,
		CI_expedido:     usuarioCreate.CI_expedido,
		NumeroCel:       usuarioCreate.NumeroCel,
		Gmail:           usuarioCreate.Gmail,
	})
}
func (h *UsuarioHandler) GetFindGmail(c echo.Context) error {
	var body dto.UsuarioInputGetFindGmail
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
				case "email":
					errores[e.Field()] = "debe ser un gmail"
				default:
					errores[e.Field()] = "error de validacion: " + e.Tag()
				}
			}
		}
		return c.JSON(http.StatusBadRequest, errores)
	}
	getFindGmail, status, err := h.service.GetFindGmailUsuario(c.Request().Context(), body)
	if err != nil {
		switch status {
		case http.StatusNotFound:
			return c.JSON(status, echo.Map{
				"error": "no existe usuario con ese gmail",
			})
		case http.StatusInternalServerError:
			return c.JSON(status, echo.Map{
				"error": "error interno",
			})
		default:
			return c.JSON(status, echo.Map{
				"error": "comuniquese urgentemente con soporte",
			})
		}
	}
	return c.JSON(http.StatusOK, getFindGmail)
}
