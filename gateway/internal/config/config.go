package config

import (
	"os"
)

type Config struct {
	Server     ServerConfig
	Services   ServicesConfig
	JWT        JWTConfig
	LogService LogServiceConfig
}

type ServerConfig struct {
	Port string
	Host string
}

type ServicesConfig struct {
	AuthService    ServiceConfig
	ProductService ServiceConfig
}

type ServiceConfig struct {
	URL string
}

type JWTConfig struct {
	Secret string
}

type LogServiceConfig struct {
	LogServiceGRPC string
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port: os.Getenv("PORT"),
			Host: os.Getenv("HOST"),
		},
		Services: ServicesConfig{
			AuthService: ServiceConfig{
				URL: os.Getenv("AUTH_SERVICE_URL"),
			},
			ProductService: ServiceConfig{
				URL: os.Getenv("PRODUCT_SERVICE_URL"),
			},
		},
		JWT: JWTConfig{
			Secret: os.Getenv("JWT_SECRET"),
		},
		LogService: LogServiceConfig{
			LogServiceGRPC: os.Getenv("LOG_SERVICE_GRPC"),
		},
	}
}
