package controllers

import (
	"net/http"

	"github.com/CosmosCoder25/qubetics-healthcheck/internal/handlers"
	"github.com/CosmosCoder25/qubetics-healthcheck/internal/models"
	"github.com/labstack/echo/v4"
)

// HealthCheckController handles POST /healthcheck
func HealthCheckController(c echo.Context) error {
	var req models.HealthCheckRequest

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	result := handlers.HealthCheckHandler(req)
	return c.JSON(http.StatusOK, result)
}
