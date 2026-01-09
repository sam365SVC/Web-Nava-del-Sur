package main

import (
	"ApiChofer/ent"
	"ApiChofer/handler"
	"ApiChofer/services"
	"ApiChofer/utilidades"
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
	validate.RegisterValidation("is_gea",utilidades.ValidarGEA)
	validate.RegisterValidation("is_name",utilidades.ValidarNombre)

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
	baseURL:=os.Getenv("API_CHOFER_URL")
	//servicios
	SLogin:=services.NewLoggindServices(nil,baseURL)
	SClienteChofer:=services.NewClienteChoferService(cliente,baseURL)
	SAdmin:=services.NewAdminServices(cliente,baseURL)
	SJWT:=services.NewJWTService(os.Getenv("JWT_SECRET"),"api-cliente-chofer",48)

	//handlers
	HClienteChofer:=handler.NewClienteChoferHadler(SClienteChofer,validate)
	HLoggind:=handler.NewLoggindHadler(SLogin,SClienteChofer,SAdmin,SJWT)
	HAdmin:=handler.NewAdminHandler(SAdmin,validate)
	//rutas Grupo
	api:=e.Group("/api/v1")
	//Rutas Cliente Chofer
	RClienteChofer:=api.Group("/cliente/chofer")
	{
		RClienteChofer.GET("",HClienteChofer.GetAll)
		RClienteChofer.POST("",HClienteChofer.Create)
		RClienteChofer.DELETE("/:id",HClienteChofer.Delete)	
	}
	RAdmin:=api.Group("/admin")
	{
		RAdmin.GET("",HAdmin.GetAll)
		RAdmin.POST("",HAdmin.Create)
	}
	RLoggind:=api.Group("/login")
	{
		RLoggind.POST("",HLoggind.Loggind)
	}
	//Ruta Loggind
	e.POST("/loggind",HLoggind.Loggind)
	
	e.Logger.Fatal(e.Start(":8080"))
}