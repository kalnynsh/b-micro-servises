package config

import (
	"log"

	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

type Config struct {
	ServiceName string `env:"SERVICE_NAМE" json:"service_name" required:"true" default:"account-service"`
	AppEnv      string `env:"APP_ENV" json:"app_environment" required:"true" default:"development"`
	Host        string `env:"HTTP_HOST" required:"true" default:"localhost"`
	Port        string `env:"HTTP_PORT" required:"true" default:"50051"`
	LogLevel    string `env:"LOG_LEVEL" required:"true" default:"info"`
	DbDsn       string `env:"DB_DSN" json:"db_dsn" required:"true"`

	KafkaBrokers []string `env:"KAFKA_BROKER_HOST" envSeparator:"," json:"kafka_brokers" required:"true"`
	KafkaGroupID string `env:"KAFKA_CONSUMER_GROUP" json:"kafka_consumer_group" required:"true"`
	KafkaTransactionTopic string `env:"KAFKA_TRANSACTION_TOPIC" json:"kafka_transaction_topic" required:"true"`
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using code`s environment variables")

		cfg := &Config{
			ServiceName: "account",
			AppEnv:      "dev",
			Host:        "localhost",
			LogLevel:    "debug",
			DbDsn:       "postgres://postgres:postgres@localhost:5432/account?sslmode=disable",
		}

		return cfg, nil
	}

	cfg := &Config{}
	err := env.Parse(cfg)

	if err != nil {
		return nil, err
	}

	return cfg, nil
}
