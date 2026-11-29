package main

import (
	"microservices/cmd/server"
	// "microservices/internal/logger"
)

func main() {
	srv, err := server.New()
	if err != nil{
		return
	}
	if err := srv.Start(); err!=nil{
		return
	}
}