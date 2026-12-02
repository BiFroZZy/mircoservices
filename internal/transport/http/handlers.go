package http

import (
	"context"
	"microservices/internal/repository"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
)

type handler struct {
	log 	zerolog.Logger
	repo 	*repository.Repo
	ctx 	context.Context
}

func (h *handler) getOrder(c echo.Context) error{
	// orders, err := h.repo.GetOrderByID(h.ctx,)
	return nil

}

func (h *handler) getUser(c echo.Context) error{
	return nil
}
