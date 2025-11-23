package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type healthResponse struct {
	Status string `json:"status"`
}

func RegisterHealthRoutes(e *echo.Echo, db *gorm.DB) {
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, healthResponse{Status: "ok"})
	})
	// Readiness: приложение готово обслуживать (есть соединение с БД)
	e.GET("/health/ready", func(c echo.Context) error {
		sqlDB, err := db.DB()
		if err != nil {
			return c.JSON(http.StatusInternalServerError, healthResponse{Status: "db_error"})
		}

		if err := sqlDB.PingContext(c.Request().Context()); err != nil {
			// БД недоступна – сигналим 503, чтобы оркестратор/балансер понимал
			return c.JSON(http.StatusServiceUnavailable, healthResponse{Status: "db_unavailable"})
		}

		return c.JSON(http.StatusOK, healthResponse{Status: "ok"})
	})
}
