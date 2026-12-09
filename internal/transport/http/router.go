package http

import (
	"context"
	"microservices/internal/configs"
	"microservices/internal/logger"
	"microservices/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	
)

func NewRouter(e *echo.Echo, pool *pgxpool.Pool, cfg *configs.Config, r *repository.Repo) {
	logger := logger.Logger()
	ctx := context.Background()
	e.GET("/healthz", Healthz)
	e.GET("/readyz", Readyz(pool))
	h := &handler{
		log: logger,
		repo: r,
		ctx: ctx,
	}
	
	connMiddlewares(e)
	users := e.Group("/users")
	users.GET("/get-order", h.getOrder)
	users.POST("add-order", h.addOrder)
	users.DELETE("/delete-order", h.deleteOrder)

	admin := e.Group("/admin")
	admin.GET("/get-user",  h.getUser)
	admin.POST("add-user", h.addUser)
	admin.DELETE("/delete-user", h.deleteUser)
}