package main

import (
	"api/Chofer/ent"
	"api/Chofer/handler"
	"context"
	"fmt"
	"log"
	"os"

	"github.com/labstack/echo/v4/middleware"
	"github.com/labstack/echo/v4"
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

	h := &handler.ChoferHandler{DB: cliente}

	e.GET("/chofer", h.GetAll)
	e.POST("/chofer", h.Create)
	e.POST("/chofer/email",h.GetFindGmail)
	e.PUT("/chofer/:id",h.Update)
	e.POST("/chofer/CI",h.GetFindCI)

	e.Logger.Fatal(e.Start(":8080"))
}
