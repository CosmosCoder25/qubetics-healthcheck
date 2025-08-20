package routes

import (
	"github.com/CosmosCoder25/qubetics-healthcheck/internal/controllers"
	"github.com/labstack/echo/v4"
)

func InitRoutes(e *echo.Echo) {
	e.POST("/healthcheck", controllers.HealthCheckController)
}
