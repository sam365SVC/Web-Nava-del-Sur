package handler

import (
	"ApiChofer/dto"
	"ApiChofer/services"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type AdminHadler struct {
	services *services.AdminServices
	validato *validator.Validate
}

func NewAdminHandler(service *services.AdminServices,validato *validator.Validate) *AdminHadler{
	return &AdminHadler{
		services: service,
		validato: validato,
	}
}
func (h *AdminHadler)GetAll(c echo.Context)error{
	allAdmins,err:=h.services.GetAllAdmin(c.Request().Context())
	if err!=nil {
		c.Logger().Errorf("FALLO INTERNO ALL ADMIN: %v",err)
		return c.JSON(http.StatusInternalServerError,echo.Map{
			"error":"fallo la aplicacion intente denuevo",
		})
	}
	return c.JSON(http.StatusOK,allAdmins)
}
func (h *AdminHadler) Create(c echo.Context)error{
	var input dto.AdminCreate

	if err:=c.Bind(&input);err!=nil {
		return c.JSON(http.StatusBadRequest,echo.Map{
			"error":"Datos invalidos",
		})
	}
	if err:=h.validato.Struct(&input);err!=nil {
		errores:=make(map[string]string)
		if validationsErrors,ok:=err.(validator.ValidationErrors);ok {
			for _, e := range validationsErrors {
				switch e.Tag() {
				case "required":
					errores[e.Field()]="Este campo es obligatorio"
				case "email":
					errores[e.Field()]="Debe ser un correo válido"
				case "oneof":
					errores[e.Field()]="El valor no es válido (opciones: "+e.Param()+")"
				default:
					errores[e.Field()]="Error de validacion: "+e.Tag()	
					
				}
			}
		}

		return c.JSON(http.StatusBadRequest,echo.Map{
			"mensaje":"Fallo la validacion",
			"errores":errores,
		})
	}
	response,status,err:=h.services.CreateAdmin(c.Request().Context(),input)
	if err!=nil {
		c.Logger().Errorf("FALLO INTERNO - CREATE ADMIN: %v |Input: %v",err,input)
		switch status {
		case http.StatusInternalServerError:
			return c.JSON(status,echo.Map{
				"error":"fallo la aplicacion intente denuevo",
			})
		case http.StatusBadGateway:
			return c.JSON(status,echo.Map{
				"error":"error contactando API Usuario",
			})
		case http.StatusNotFound:
			return c.JSON(status,echo.Map{
				"error":"credenciales invalidas",
			})
		default:
			return c.JSON(http.StatusInternalServerError,echo.Map{
				"error":"contactese con soporte urgentemente",
			})
		}
		
	}
	return c.JSON(http.StatusCreated,response)
}