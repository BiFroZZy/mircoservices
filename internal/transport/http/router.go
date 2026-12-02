package http

import (
	"context"
	"microservices/internal/logger"
	"microservices/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

func NewRouter(e *echo.Echo, pool *pgxpool.Pool) {
	logger := logger.Logger()
	ctx := context.Background()
	r, err := repository.NewConn(ctx)
	if err != nil{
		return 
	}
	e.GET("/healthz", Healthz)
	e.GET("/readyz", Readyz(pool))
	h := &handler{
		log: logger,
		repo: r,
		ctx: ctx,
	}
	users := e.Group("/users")
	admin := e.Group("/admin")
	users.GET("/get-order", h.getOrder)
	admin.GET("/get-user",  h.getUser)
}