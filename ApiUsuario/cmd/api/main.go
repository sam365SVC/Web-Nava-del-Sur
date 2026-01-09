package main

import (
	"api/Chofer/ent"
	"api/Chofer/handler"
	"api/Chofer/services"
	"api/Chofer/utilidades"
	"context"
	"fmt"
	"log"
	"os"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	_ "github.com/lib/pq" // Driver de Postgres
)

func main() {
	validate:=validator.New()
	validate.RegisterValidation("is_placa",utilidades.ValidarPlaca)
	validate.RegisterValidation("is_name",utilidades.ValidarNombre)
	validate.RegisterValidation("have_gte_14_years",utilidades.ValidarEdad14)
	validate.RegisterValidation("is_pass",utilidades.ValidarAnioNoFuturo)

	dbHost := os.Getenv("DB_HOST")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	dbStr := fmt.Sprintf("host=%s user=%s dbname=%s password=%s sslmode=disable",
		dbHost,
		dbUser,
		dbName,
		dbPassword)
	cliente, err := ent.Open("postgres", dbStr)
	if err != nil {
		log.Fatalf("Error conectando a la DB: %v", err)
	}
	defer cliente.Close()

	if err := cliente.Schema.Create(context.Background()); err != nil {
		log.Fatalf("Error al crear schemas de DB: %v", err)
	}
	e := echo.New()

	e.Use(middleware.Logger())
    // Recover: Evita que tu servidor se apague si hay un error grave (panic)
    e.Use(middleware.Recover())
	//services
	SChofer:=services.NewChoferServices(cliente)
	SUsuario:=services.NewUsuarioServices(cliente)
	SVehiculo:=services.NewVehiculoServices(cliente)
	//handlers
	HChofer:=handler.NewChoferHandler(SChofer,validate)
	HUsuario:=handler.NewUsuarioHandler(SUsuario,validate)
	HVehiculo:=handler.NewVehiculoHandler(SVehiculo,validate)
	//ruta Grupo
	api:=e.Group("/api/v1")
	//Rutas Chofer
	RChofer:=api.Group("/chofer")
	{
		RChofer.GET("",HChofer.GetAll)
		RChofer.POST("",HChofer.Create)
		RChofer.POST("/buscar/CI",HChofer.GetFindCI)
	}
	RUsuario:=api.Group("/usuario")
	{
		RUsuario.GET("",HUsuario.GetAll)
		RUsuario.POST("",HUsuario.Create)
		RUsuario.POST("/buscar/email",HUsuario.GetFindGmail)
	}
	RVehiculo:=api.Group("/vehiculo")
	{
		RVehiculo.GET("",HVehiculo.GetAll)
		RVehiculo.POST("",HVehiculo.Create)
		RVehiculo.PUT("/:id",HVehiculo.Update)
	}
	

	e.Logger.Fatal(e.Start(":8080"))
}
