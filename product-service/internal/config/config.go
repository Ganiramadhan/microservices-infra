package config

import (
	"os"
)

type Config struct {
	Server      ServerConfig
	Database    DatabaseConfig
	RabbitMQ    RabbitMQConfig
	LogService  LogServiceConfig
	AuthService AuthServiceConfig
}

type ServerConfig struct {
	Port     string
	Host     string
	GRPCPort string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type RabbitMQConfig struct {
	URL string
}

type LogServiceConfig struct {
	GRPCAddress string
}

type AuthServiceConfig struct {
	GRPCAddress string
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port:     os.Getenv("PORT"),
			Host:     os.Getenv("HOST"),
			GRPCPort: os.Getenv("GRPC_PORT"),
		},
		Database: DatabaseConfig{
			Host:     os.Getenv("DB_HOST"),
			Port:     os.Getenv("DB_PORT"),
			User:     os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
			DBName:   os.Getenv("DB_NAME"),
			SSLMode:  os.Getenv("DB_SSLMODE"),
		},
		RabbitMQ: RabbitMQConfig{
			URL: os.Getenv("RABBITMQ_URL"),
		},
		LogService: LogServiceConfig{
			GRPCAddress: os.Getenv("LOG_SERVICE_GRPC"),
		},
		AuthService: AuthServiceConfig{
			GRPCAddress: os.Getenv("AUTH_SERVICE_GRPC"),
		},
	}
}
