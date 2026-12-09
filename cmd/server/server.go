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
	cfg 	*configs.Config
	repo 	*repository.Repo
	log 	zerolog.Logger
}

func New(cfg *configs.Config) (*Server, error){
	echo := echo.New()
	logger := logger.Logger()
	r, err := repository.NewConn(context.Background(), cfg)
	if err != nil{
		logger.Err(err).Msg("Error occured while creating new connection to database")
		return nil, err 
	}
	return &Server{
		echo: 	echo,
		cfg:	cfg,
		repo: 	r,
		log:	logger,
	}, nil
}

func (s *Server) Start() (error){
	s.log.Info().Msg("Starting App!")

	http.NewRouter(s.echo, s.repo.Pool, s.cfg, s.repo)
	if err := s.echo.Start(":"+s.cfg.SERVER_PORT); err != nil{
		s.log.Err(err).Msg("Couldn't start server")
		return err
	}
	return nil
}

