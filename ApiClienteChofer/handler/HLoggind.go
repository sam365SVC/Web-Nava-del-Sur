package handler

import (
	requestloggind "ApiChofer/RequestLoggind"
	"ApiChofer/dto"
	"ApiChofer/services"
	"net/http"
	"regexp"
	"strings"
	"sync"

	"github.com/labstack/echo/v4"
)

type LoggindHadler struct {
	logginEmail		*services.LoggindServices
	clienteChofer	*services.ClienteChoferServices
	admin			*services.AdminServices
	jtw				*services.JwtService
}

func NewLoggindHadler(serviceLoggindEmail *services.LoggindServices,serviceClienteChofer *services.ClienteChoferServices, serviceAdmin *services.AdminServices,JWT *services.JwtService)*LoggindHadler{
	return &LoggindHadler{
		logginEmail: serviceLoggindEmail,
		clienteChofer: serviceClienteChofer,
		admin: serviceAdmin,
		jtw: JWT,
	}	
}
var (
    emailRegex   = regexp.MustCompile(`^[\w-\.]+@([\w-]+\.)+[\w-]{2,4}$`)
    geaRegex     = regexp.MustCompile(`^[A-Z]-\d{1,3}$`)
    noSpaceRegex = regexp.MustCompile(`^\S+$`)
)

func (h *LoggindHadler)Loggind(c echo.Context)error{
	var input requestloggind.RequestLoggind
	if err:=c.Bind(&input);err!=nil{
		return c.JSON(http.StatusBadRequest,echo.Map{
			"error":"datos invalidos",
		})
	}
	// Limpiar espacios extra por seguridad
	input.UserName = strings.TrimSpace(input.UserName)
	input.Password = strings.TrimSpace(input.Password)

	if !noSpaceRegex.MatchString(input.Password) {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "la contraseña no puede tener espacios ni tab"})
	}
	
	if emailRegex.MatchString(input.UserName){
		
		responseApiUsuarioFindGmail,status,err:=h.logginEmail.GetFindEmail(c.Request().Context(),dto.ApiUsuarioInputFindGmail{
			Gmail: input.UserName,
		})
		if err!=nil {
			c.Logger().Errorf("FALLO INTERNO LOGGIND: %v|INPUT: %v",err,input)
			switch status {
			case http.StatusInternalServerError:
				return c.JSON(status,echo.Map{
					"error":"fallo la aplicacion intente de nuevo",
				})
			case http.StatusBadGateway:
				return c.JSON(status,echo.Map{
					"error":"error contactando Api Usuario",
				})
			case http.StatusNotFound:
				return c.JSON(status,echo.Map{
					"error":"credenciales inválidas",
				})
			default:
				return c.JSON(http.StatusInternalServerError,echo.Map{
					"error":"contacte con soporte urgentemente",
				})
			}
		}
		type loggindVariable struct{
			id		int
			rol		string
			status 	int
			err		error
		}
		var wg sync.WaitGroup
		var loggindAdmin loggindVariable
		var loggindClienteCHofer loggindVariable
		wg.Add(1)
		go func() {
			defer wg.Done()
			id,status,err:=h.clienteChofer.LoggindClienteCHoferEmail(c.Request().Context(),responseApiUsuarioFindGmail,input.Password)
			loggindClienteCHofer=loggindVariable{
				id: id,
				rol: "chofer",
				status:status,
				err:err,
			}
		}()
		wg.Add(1)
		go func() {
			defer wg.Done()
			id,rol,status,err:=h.admin.LoggindAdmin(c.Request().Context(),responseApiUsuarioFindGmail,input.Password)
			loggindAdmin=loggindVariable{
				id: id,
				rol: rol,
				status:status,
				err:err,
			}
		}()
		wg.Wait()
		if loggindAdmin.status==http.StatusOK {
			jwt,err:=h.jtw.GenerateToken(loggindAdmin.id,loggindAdmin.rol)
			if err!=nil {
				return c.JSON(http.StatusInternalServerError,echo.Map{
					"error":"error creando token",
				})
			}
			return c.JSON(loggindAdmin.status,echo.Map{
				"mensaje":"loggind exitoso admin",
				"token":jwt,
			})
		}
		if loggindClienteCHofer.status==http.StatusOK {
			jwt,err:=h.jtw.GenerateToken(loggindClienteCHofer.id,loggindClienteCHofer.rol)
			if err!=nil {
				return c.JSON(http.StatusInternalServerError,echo.Map{
					"error":"error creando token",
				})
			}
			return c.JSON(http.StatusOK,echo.Map{
				"mensaje":"loggind exitoso chofer email",
				"token":jwt,
			})
		}
		c.Logger().Errorf("FALLO INTERNO LOGGIND EMAIL: %v|INPUT:%v",err,input)
		if loggindAdmin.status==http.StatusInternalServerError || loggindClienteCHofer.status==http.StatusInternalServerError{
			return c.JSON(http.StatusInternalServerError,echo.Map{
				"error":"error interno",
			})			
		}
		if loggindAdmin.status==http.StatusUnauthorized || loggindClienteCHofer.status==http.StatusUnauthorized{
			return c.JSON(http.StatusUnauthorized,echo.Map{
				"error":"contraseña incorrecta",
			})
		}
		return c.JSON(http.StatusInternalServerError,echo.Map{
			"error":"comuniquese con soporte urgentemente",
		})
	}
	if geaRegex.MatchString(input.UserName) {
		id,status,err:=h.clienteChofer.LoggindClienteCHoferGea(c.Request().Context(),input)
		if status!=http.StatusOK {
			c.Logger().Errorf("FALLO INTERNO LOGGIND GEA: %v|INPUT:%v",err,input)
			switch status {
			case http.StatusInternalServerError:
				return c.JSON(status,echo.Map{
					"error":"error interno",
				})
			case http.StatusNotFound:
				return c.JSON(status,echo.Map{
					"error":"gea no encontrado",
				})
			case http.StatusUnauthorized:
				return c.JSON(status,echo.Map{
					"error":"contraseña incorrecta",
				})
			default:
				return c.JSON(http.StatusInternalServerError,echo.Map{
					"error":"comuniquese urgentemente con soporte",
				})
			}
		}
		return c.JSON(http.StatusOK,echo.Map{
			"mensaje":"loggind exitoso chofer gea",
			"token":id,
		})
	}
	return c.JSON(http.StatusBadRequest,echo.Map{
		"error":"no ingreso ni un correo ni un gea",
	})
}