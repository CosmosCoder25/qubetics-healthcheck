package main

import (
	"github.com/CosmosCoder25/qubetics-healthcheck/internal/routes"
	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()
	routes.InitRoutes(e)

	e.Logger.Fatal(e.Start(":8080"))
}
