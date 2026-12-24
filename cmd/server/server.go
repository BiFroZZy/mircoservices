package server

import (
	"context"
	"microservices/internal/configs"
	"microservices/internal/repository"
	"microservices/internal/transport/http"

	"github.com/labstack/echo/v4"
)

type Server struct {
	echo 	*echo.Echo
	cfg 	*configs.Config
	repo 	*repository.Repo
}

func New(cfg *configs.Config) (*Server, error){
	echo := echo.New()
	r, err := repository.NewConn(context.Background(), cfg)
	if err != nil{
		return nil, err 
	}
	return &Server{
		echo: 	echo,
		cfg:	cfg,
		repo: 	r,
	}, nil
}

func (s *Server) Start() (error){
	http.NewRouter(s.echo, s.repo.Pool, s.cfg, s.repo)
	if err := s.echo.Start(":"+s.cfg.SERVER_PORT); err != nil{
		return err
	}
	return nil
}

