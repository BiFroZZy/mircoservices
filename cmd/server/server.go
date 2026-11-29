package server

import (
	"microservices/internal/configs"
	"microservices/internal/logger"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
)

type Server struct {
	echo 	*echo.Echo
	cfg 	configs.Config
	log 	zerolog.Logger
}

func New() (*Server, error){
	echo := echo.New()
	logger := logger.Logger()
	cfg, err := configs.Load()
	if err != nil{
		return nil, err 
	}
	return &Server{
		echo: 	echo,
		cfg:	*cfg,
		log:	logger,
	}, nil
}

func (s *Server) Start() (error){
	s.log.Info().Msg("Starting App!")
	if err := s.echo.Start(s.cfg.SERVER_PORT); err != nil{
		s.log.Err(err).Msg("Couldn't start server")
		return err
	}
	return nil
}

