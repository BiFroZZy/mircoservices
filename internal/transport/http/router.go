package http

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

func Router(e *echo.Echo, pool *pgxpool.Pool) {
	e.GET("/healthz", Healthz)
	e.GET("/readyz", Readyz(pool))
	
	// users := s.echo.Group("/users")
	// admin := s.echo.Group("/admin")
	// users.GET("/", )
	// admin.GET("/get_user",  )
}