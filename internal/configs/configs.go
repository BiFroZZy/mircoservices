package configs

import (
	"microservices/internal/logger"
	"github.com/joho/godotenv"
	
)

var log = logger.Logger()

type Config struct{
	SERVER_PORT string
	DB_URL 		string

}

func Load() (*Config,error){
	err := godotenv.Load()
	if err != nil {
		log.Error().Msg("Error loading .env file")
	}
	var cfg Config

	return &cfg, nil
}