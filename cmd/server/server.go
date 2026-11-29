package server

import (
	"context"
	"microservices/internal/configs"
	"microservices/internal/logger"
	"microservices/internal/repository"
	"microservices/internal/transport/http"

	"github.com/labstack/echo/v4"
	"github.com/rs/zerolog"
)

type Server struct {
	echo 	*echo.Echo
	cfg 	configs.Config
	repo 	*repository.Repo
	log 	zerolog.Logger
}

func New() (*Server, error){
	echo := echo.New()
	logger := logger.Logger()
	cfg, err := configs.Load()
	if err != nil{
		return nil, err 
	}
	r, err := repository.NewConn(context.Background())
	if err != nil{
		return nil, err 
	}
	return &Server{
		echo: 	echo,
		cfg:	*cfg,
		repo: 	r,
		log:	logger,
	}, nil
}

func (s *Server) Start() (error){
	s.log.Info().Msg("Starting App!")
	http.Router(s.echo, s.repo.Pool)
	if err := s.echo.Start(s.cfg.SERVER_PORT); err != nil{
		s.log.Err(err).Msg("Couldn't start server")
		return err
	}
	return nil
}

