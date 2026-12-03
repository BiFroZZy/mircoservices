package http

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Healthz(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status":"ok"})
}

func Readyz(pool *pgxpool.Pool) echo.HandlerFunc{
	return func(c echo.Context) error{
		ctx, cancel := context.WithTimeout(c.Request().Context(), 4*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err !=nil{
			
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"status":"unavailable"})
		}
		return c.JSON(http.StatusOK, map[string]string{"status":"ready"})
	}
}
