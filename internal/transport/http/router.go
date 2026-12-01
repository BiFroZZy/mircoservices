package http

import (
	"microservices/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

func NewRouter(e *echo.Echo, pool *pgxpool.Pool) {
	e.GET("/healthz", Healthz)
	e.GET("/readyz", Readyz(pool))

	users := e.Group("/users")
	admin := e.Group("/admin")
	users.GET("/get-order", repository.Get)
	admin.GET("/get-user",  )
}