package grpc

import (
	"context"
	"encoding/json"
	"time"

	pb "log-service/api/grpc/proto/log"
	"log-service/internal/models"
	"log-service/internal/services"

	"github.com/sirupsen/logrus"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type LogGRPCServer struct {
	pb.UnimplementedLogServiceServer
	logService services.LogService
	logger     *logrus.Logger
}

func NewLogGRPCServer(logService services.LogService, logger *logrus.Logger) *LogGRPCServer {
	return &LogGRPCServer{
		logService: logService,
		logger:     logger,
	}
}

func (s *LogGRPCServer) LogRequest(ctx context.Context, req *pb.LogRequestMessage) (*pb.LogResponse, error) {
	s.logger.WithFields(logrus.Fields{
		"service":    req.ServiceName,
		"endpoint":   req.Endpoint,
		"request_id": req.RequestId,
	}).Info("Received log request")

	logEntry, err := s.protoToLogEntry(req)
	if err != nil {
		s.logger.WithError(err).Error("Failed to convert proto to log entry")
		return nil, status.Errorf(codes.InvalidArgument, "invalid log data: %v", err)
	}

	if err := s.logService.LogRequest(ctx, logEntry); err != nil {
		s.logger.WithError(err).Error("Failed to save log")
		return nil, status.Errorf(codes.Internal, "failed to save log: %v", err)
	}

	return &pb.LogResponse{
		Success:   true,
		Message:   "Log saved successfully",
		LogsCount: 1,
	}, nil
}

func (s *LogGRPCServer) BatchLogRequest(ctx context.Context, req *pb.BatchLogRequestMessage) (*pb.LogResponse, error) {
	s.logger.WithField("count", len(req.Logs)).Info("Received batch log request")

	if len(req.Logs) == 0 {
		return nil, status.Errorf(codes.InvalidArgument, "no logs provided")
	}

	logEntries := make([]*models.LogEntry, 0, len(req.Logs))
	for _, protoLog := range req.Logs {
		logEntry, err := s.protoToLogEntry(protoLog)
		if err != nil {
			s.logger.WithError(err).Warn("Skipping invalid log entry")
			continue
		}
		logEntries = append(logEntries, logEntry)
	}

	if len(logEntries) == 0 {
		return nil, status.Errorf(codes.InvalidArgument, "no valid logs to process")
	}

	if err := s.logService.BatchLogRequest(ctx, logEntries); err != nil {
		s.logger.WithError(err).Error("Failed to save batch logs")
		return nil, status.Errorf(codes.Internal, "failed to save logs: %v", err)
	}

	return &pb.LogResponse{
		Success:   true,
		Message:   "Batch logs saved successfully",
		LogsCount: int32(len(logEntries)),
	}, nil
}

func (s *LogGRPCServer) protoToLogEntry(proto *pb.LogRequestMessage) (*models.LogEntry, error) {
	timestamp := time.Now()
	if proto.Timestamp != "" {
		if t, err := time.Parse(time.RFC3339, proto.Timestamp); err == nil {
			timestamp = t
		}
	}

	metadataJSON := "{}"
	if len(proto.Metadata) > 0 {
		if jsonBytes, err := json.Marshal(proto.Metadata); err == nil {
			metadataJSON = string(jsonBytes)
		}
	}

	logEntry := &models.LogEntry{
		ServiceName:  proto.ServiceName,
		Endpoint:     proto.Endpoint,
		Method:       proto.Method,
		RequestID:    proto.RequestId,
		UserID:       proto.UserId,
		IPAddress:    proto.IpAddress,
		UserAgent:    proto.UserAgent,
		RequestBody:  proto.RequestBody,
		ResponseBody: proto.ResponseBody,
		StatusCode:   int(proto.StatusCode),
		DurationMs:   proto.DurationMs,
		ErrorMessage: proto.ErrorMessage,
		LogLevel:     proto.LogLevel,
		Metadata:     metadataJSON,
		Timestamp:    timestamp,
	}

	if logEntry.LogLevel == "" {
		if logEntry.StatusCode >= 500 {
			logEntry.LogLevel = "ERROR"
		} else if logEntry.StatusCode >= 400 {
			logEntry.LogLevel = "WARN"
		} else {
			logEntry.LogLevel = "INFO"
		}
	}

	return logEntry, nil
}
