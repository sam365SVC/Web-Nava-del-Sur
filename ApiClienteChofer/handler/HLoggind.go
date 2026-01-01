package handler

import (
	requestloggind "ApiChofer/RequestLoggind"
	"ApiChofer/services"
	"net/http"
	"regexp"
	"sync"

	"github.com/labstack/echo/v4"
)

type LoggindHadler struct {
	clienteChofer	*services.ClienteChoferServices
	admin			*services.AdminServices
	jtw				*services.JwtService
}

func NewLoggindHadler(serviceClienteChofer *services.ClienteChoferServices, serviceAdmin *services.AdminServices,JWT *services.JwtService)*LoggindHadler{
	return &LoggindHadler{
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
	if !noSpaceRegex.MatchString(input.Password){
		return c.JSON(http.StatusBadRequest,echo.Map{
			"error":"la contraseña no puede tener espacios ni tab",
		})
	}
	
	if emailRegex.MatchString(input.UserName){
		type loggindVariable struct{
			id		int
			rol		string
			verify 	bool
			status 	int
			err		error
		}
		var wg sync.WaitGroup
		
		var loggindAdmin loggindVariable
		var loggindClienteCHofer loggindVariable
		wg.Add(1)
		go func() {
			defer wg.Done()
			id,verify,status,err:=h.clienteChofer.LoggindClienteCHoferEmail(c.Request().Context(),input)
			loggindClienteCHofer=loggindVariable{
				id: id,
				rol: "chofer",
				verify:verify,
				status:status,
				err:err,
			}
		}()
		wg.Add(1)
		go func() {
			defer wg.Done()
			id,rol,verify,status,err:=h.admin.LoggindAdmin(c.Request().Context(),input)
			loggindAdmin=loggindVariable{
				id: id,
				rol: rol,
				verify:verify,
				status:status,
				err:err,
			}
		}()
		wg.Wait()
		if loggindAdmin.verify {
			if loggindAdmin.status!=http.StatusOK {
				return c.JSON(loggindAdmin.status,echo.Map{
					"error":loggindAdmin.err.Error(),
				})
			}
			jwt,err:=h.jtw.GenerateToken(loggindAdmin.id,loggindAdmin.rol)
			if err!=nil {
				return c.JSON(http.StatusBadRequest,echo.Map{
					"error":"error creando token",
				})
			}
			return c.JSON(loggindAdmin.status,echo.Map{
				"mensaje":"loggind exitoso admin",
				"token":jwt,
			})
		}
		if loggindClienteCHofer.verify {
			jwt,err:=h.jtw.GenerateToken(loggindClienteCHofer.id,loggindClienteCHofer.rol)
			if err!=nil {
				return c.JSON(http.StatusBadRequest,echo.Map{
					"error":"error creando token",
				})
			}
			if loggindClienteCHofer.status!=http.StatusOK {
				return c.JSON(loggindClienteCHofer.status,echo.Map{
					"error":loggindClienteCHofer.err.Error(),
				})
			}
			return c.JSON(http.StatusOK,echo.Map{
				"mensaje":"loggind exitoso chofer email",
				"token":jwt,
			})
		}
		return c.JSON(http.StatusUnauthorized,echo.Map{
			"mensaje":"Fallo la autentificacion",
			"admin":echo.Map{
				"status":loggindAdmin.status,
				"error":loggindAdmin.err.Error(),
			},
			"cliente_chofer":echo.Map{
				"status":loggindClienteCHofer.status,
				"error":loggindClienteCHofer.err.Error(),
			},
		})
	}
	if geaRegex.MatchString(input.UserName) {
		id,_,status,err:=h.clienteChofer.LoggindClienteCHoferGea(c.Request().Context(),input)
		if status!=http.StatusOK {
			return c.JSON(status,echo.Map{
				"error":err.Error(),
			})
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