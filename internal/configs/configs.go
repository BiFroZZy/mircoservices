package configs

import (
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type Config struct{
	SERVER_PORT 	string `envconfig:"SERVER_PORT" default:"8080"`
	PSQL_USER		string `envconfig:"PSQL_USER" required:"true"`
	PSQL_PASSWORD	string `envconfig:"PSQL_PASSWORD" required:"true"`
	PSQL_DB			string `envconfig:"PSQL_DB" required:"true"`
	PSQL_PORT 		string `envconfig:"PSQL_PORT" default:"5432"`
	PSQL_HOST		string `envconfig:"PSQL_HOST" default:"localhost"`
}

func Load() (*Config,error){
	var cfg Config
	if err := godotenv.Load();err != nil {
		return nil, err
	}
	if err := envconfig.Process("", &cfg);err !=nil{
		return nil, err
	}
	return &cfg, nil
}