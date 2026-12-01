package main

import (
	"microservices/cmd/server"
	"microservices/internal/configs"
)

func main() {
	cfg, err := configs.Load()
	if err != nil{
		return 
	}
	srv, err := server.New(cfg)
	if err != nil{
		return
	}
	if err := srv.Start(); err!=nil{
		return
	}
}