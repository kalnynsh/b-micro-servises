package config

import (
	"fmt"
	"log"

	"github.com/caarlos0/env"
	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

type Config struct {
	ServiceName string `env:"SERVICE_NAME" json:"service_name" required:"true" default:"gateway"`
	AppEnv string `env:"APP_ENV" json:"app_environment" required:"true" default:"dev"`
	Host string `env:"GRPC_HOST" json:"host" required:"true" default:"localhost"`
	Port int `env:"GRPC_PORT" json:"port" required:"true" default:"50053"`
	LogLevel string `env:"LOG_LEVEL" json:"log_level" required:"true" default:"info"`
	AccountGrpcHost string `env:"ACCOUNT_GRPC_HOST" json:"account_grpc_host" required:"true"`
	AuthGrpcHost string `env:"AUTH_GRPC_HOST" json:"auth_grpc_host" required:"true"`
	TransactionGrpcHost string `env:"TRANSACTION_GRPC_HOST" json:"transaction_grpc_host" required:"true"`
	JwtSecret string `env:"JWT_SECRET" json:"jwt_secret" required:"true"`
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}

	cfg := &Config{}
	err := env.Parse(cfg)

	if err != nil {
		errorMessage := fmt.Errorf("Parsing .env file has error: %w", err)
		log.Println(errorMessage)
		return nil, err
	}

	return cfg, nil
}