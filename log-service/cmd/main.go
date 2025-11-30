package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	grpcServer "log-service/api/grpc"
	pb "log-service/api/grpc/proto/log"
	"log-service/internal/config"
	customLogger "log-service/internal/logger"
	"log-service/internal/services"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	loadEnvFile()

	cfg := config.Load()

	logger := customLogger.NewLogger(cfg.Server.Env)
	logger.Info("Starting Log Service...")

	lokiClient := services.NewLokiClient(&cfg.Loki, logger)
	logger.WithField("loki_url", cfg.Loki.URL).Info("Loki client initialized")

	logService := services.NewLogService(lokiClient, logger)

	grpcListener, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.GRPC.Port))
	if err != nil {
		logger.Fatalf("Failed to listen on gRPC port: %v", err)
	}

	grpcSrv := grpc.NewServer()
	pb.RegisterLogServiceServer(grpcSrv, grpcServer.NewLogGRPCServer(logService, logger))

	reflection.Register(grpcSrv)
	httpServer := startHTTPServer(cfg.Server.Port, logger)

	// Start gRPC server in a goroutine
	go func() {
		logger.WithField("port", cfg.GRPC.Port).Info("gRPC server starting...")
		if err := grpcSrv.Serve(grpcListener); err != nil {
			logger.Fatalf("Failed to serve gRPC: %v", err)
		}
	}()

	logger.Info("Log Service is running...")
	logger.WithField("grpc_port", cfg.GRPC.Port).Info("Listening for gRPC requests")
	logger.WithField("http_port", cfg.Server.Port).Info("HTTP health endpoint ready")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down Log Service...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		logger.Errorf("HTTP server shutdown error: %v", err)
	}

	// Shutdown gRPC server
	grpcSrv.GracefulStop()

	logger.Info("Log Service stopped")
}

func startHTTPServer(port string, logger *logrus.Logger) *http.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","service":"log-service"}`))
	})

	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: mux,
	}

	go func() {
		logger.WithField("port", port).Info("HTTP server starting...")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Failed to start HTTP server: %v", err)
		}
	}()

	return server
}

func loadEnvFile() {
	env := os.Getenv("GO_ENV")
	if env == "" {
		env = "dev"
	}

	execDir, err := os.Getwd()
	if err != nil {
		log.Printf("Warning: Could not get working directory: %v", err)
		return
	}

	envFile := filepath.Join(execDir, "envs", ".env."+env)
	if err := godotenv.Load(envFile); err != nil {
		log.Printf("Warning: Could not load %s: %v", envFile, err)
		log.Println("No fallback .env file will be loaded to prevent port conflicts")
	} else {
		log.Printf("Environment loaded from: %s", envFile)
	}
}
