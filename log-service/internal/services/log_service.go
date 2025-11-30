package services

import (
	"context"

	"log-service/internal/models"

	"github.com/sirupsen/logrus"
)

type LogService interface {
	LogRequest(ctx context.Context, log *models.LogEntry) error
	BatchLogRequest(ctx context.Context, logs []*models.LogEntry) error
}

type logService struct {
	lokiClient LokiClient
	logger     *logrus.Logger
}

func NewLogService(lokiClient LokiClient, logger *logrus.Logger) LogService {
	return &logService{
		lokiClient: lokiClient,
		logger:     logger,
	}
}

func (s *logService) LogRequest(ctx context.Context, log *models.LogEntry) error {
	if err := s.lokiClient.SendLog(log); err != nil {
		s.logger.WithError(err).Error("Failed to send log to Loki")
		return err
	}
	return nil
}

func (s *logService) BatchLogRequest(ctx context.Context, logs []*models.LogEntry) error {
	if err := s.lokiClient.SendBatchLogs(logs); err != nil {
		s.logger.WithError(err).Error("Failed to send batch logs to Loki")
		return err
	}
	return nil
}
