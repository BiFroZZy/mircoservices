package configs

import (
	"microservices/internal/logger"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

var log = logger.Logger()

type Config struct{
	SERVER_PORT string `envconfig:"SERVER_PORT"`
	DB_URL 		string `envconfig:"DB_URL"`

}

func Load() (*Config,error){
	var cfg Config
	if err := godotenv.Load();err != nil {
		log.Error().Msg("Error loading .env file")
	}
	if err := envconfig.Process("", &cfg);err !=nil{
		return nil, err
	}
	return &cfg, nil
}