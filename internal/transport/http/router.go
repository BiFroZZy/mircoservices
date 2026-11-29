package http

import (
	"github.com/labstack/echo/v4"
)

func Router(e *echo.Echo) {
	e.GET("/healthz", Healthz)
	// users := s.echo.Group("/users")
	// admin := s.echo.Group("/admin")
	// users.GET("/", )
	// admin.GET("/get_user",  )

}