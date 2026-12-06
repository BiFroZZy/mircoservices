package http

import (
	"context"
	"net/http"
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
	
	return c.JSON(http.StatusOK, map[string]string{"status":"get_order"})
}

func (h *handler) getUser(c echo.Context) error{
	return c.JSON(http.StatusOK, map[string]string{"status":"get_user"})
}

func (h *handler) addUser(c echo.Context) error{
	return c.JSON(http.StatusOK, map[string]string{"status":"add_user"})
}

func (h *handler) addOrder(c echo.Context) error{
	return c.JSON(http.StatusOK, map[string]string{"status":"add_order"})
}

func (h *handler) deleteOrder(c echo.Context) error{
	return c.JSON(http.StatusOK, map[string]string{"status":"delete_order"})
}

func (h *handler) deleteUser(c echo.Context) error{
	return c.JSON(http.StatusOK, map[string]string{"status":"delete_user"})
}