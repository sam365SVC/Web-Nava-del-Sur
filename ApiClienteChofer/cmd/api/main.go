package main

import (
	"ApiChofer/ent"
	"ApiChofer/handler"
	"ApiChofer/services"
	"context"
	"fmt"
	"log"
	"os"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	_ "github.com/lib/pq" // Driver de Postgres
)

func main() {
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

	SClienteChofer:=services.NewClienteChoferService(cliente)
	HClienteChofer:=handler.NewClienteChoferHadler(SClienteChofer)

	SAdmin:=services.NewAdminServices(cliente)
	SJWT:=services.NewJWTService(os.Getenv("JWT_SECRET"),"api-cliente-chofer",48)
	HLoggind:=handler.NewLoggindHadler(SClienteChofer,SAdmin,SJWT)
	
	// RUTAS CLIENTE CHOFER
	e.GET("/cliente/chofer",HClienteChofer.GetAll)
	e.POST("/cliente/chofer",HClienteChofer.Create)
	e.DELETE("/cliente/chofer/:id",HClienteChofer.Delete)

	//Ruta Loggind
	e.POST("/loggind",HLoggind.Loggind)
	
	e.Logger.Fatal(e.Start(":8080"))
}