package main

import (
	"microservices/cmd/server"
	"microservices/internal/configs"
	"microservices/internal/logger"
)

func main() {
	log := logger.Logger()
	cfg, err := configs.Load()
	if err != nil{
		log.Err(err).Msg("Error while loading configs")
	}
	srv, err := server.New(cfg)
	if err != nil{
		log.Err(err).Msg("Error while init server")
	}
	if err := srv.Start(); err!=nil{
		log.Err(err).Msg("Error while starting server")
	}
	log.Info().Msg("App Started")
}