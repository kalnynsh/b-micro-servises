package config

import (
	"log"

	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

type Config struct {
	ServiceName string `env:"SERVICE_NAME" json:"service_name" required:"true" default:"account-service"`
	AppEnv string `env:"APP_ENV" json:"app_environment" required:"true" default:"development"`	
	Host string `env:"HTTP_HOST" required:"true" default:"localhost"`
	Port string `env:"HTTP_PORT" required:"true" default:"9000"`
	LogLevel string `env:"LOG_LEVEL" required:"true" default:"info"`
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}

	cfg := &Config{}
	err := env.Parse(cfg)

	if err != nil {
		return nil, err
	}

	return cfg, nil
}
