package config

import (
	"os"
)

type Config struct {
	Server ServerConfig
	Loki   LokiConfig
	GRPC   GRPCConfig
}

type ServerConfig struct {
	Port string
	Env  string
}

type LokiConfig struct {
	URL      string
	Username string
	Password string
	TenantID string
}

type GRPCConfig struct {
	Port string
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port: os.Getenv("SERVER_PORT"),
			Env:  os.Getenv("ENVIRONMENT"),
		},
		Loki: LokiConfig{
			URL:      os.Getenv("LOKI_URL"),
			Username: os.Getenv("LOKI_USERNAME"),
			Password: os.Getenv("LOKI_PASSWORD"),
			TenantID: os.Getenv("LOKI_TENANT_ID"),
		},
		GRPC: GRPCConfig{
			Port: os.Getenv("GRPC_PORT"),
		},
	}
}
