package config

import (
	"os"
	"strconv"
)

type Config struct {
	Server     ServerConfig
	Database   DatabaseConfig
	JWT        JWTConfig
	MailerSend MailerSendConfig
	RabbitMQ   RabbitMQConfig
	LogService LogServiceConfig
}

type ServerConfig struct {
	Port     string
	Host     string
	GRPCPort string
}

type LogServiceConfig struct {
	GRPCAddress string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type JWTConfig struct {
	Secret             string
	AccessTokenExpiry  int // in minutes
	RefreshTokenExpiry int // in hours
}

type MailerSendConfig struct {
	APIKey   string
	Host     string
	Port     string
	Username string
	Password string
	From     string
}

type RabbitMQConfig struct {
	URL string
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
		JWT: JWTConfig{
			Secret:             os.Getenv("JWT_SECRET"),
			AccessTokenExpiry:  getEnvAsInt("JWT_ACCESS_TOKEN_EXPIRY", 15),   // default 15 minutes
			RefreshTokenExpiry: getEnvAsInt("JWT_REFRESH_TOKEN_EXPIRY", 168), // default 7 days (168 hours)
		},
		RabbitMQ: RabbitMQConfig{
			URL: os.Getenv("RABBITMQ_URL"),
		},
		LogService: LogServiceConfig{
			GRPCAddress: os.Getenv("LOG_SERVICE_GRPC"),
		},
	}
}

func getEnvAsInt(key string, defaultValue int) int {
	valStr := os.Getenv(key)
	if valStr == "" {
		return defaultValue
	}
	val, err := strconv.Atoi(valStr)
	if err != nil {
		return defaultValue
	}
	return val
}
