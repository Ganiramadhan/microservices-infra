package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"log-service/internal/config"
	"log-service/internal/models"

	"github.com/sirupsen/logrus"
)

type LokiClient interface {
	SendLog(log *models.LogEntry) error
	SendBatchLogs(logs []*models.LogEntry) error
}

type lokiClient struct {
	config *config.LokiConfig
	client *http.Client
	logger *logrus.Logger
}

type LokiStream struct {
	Stream map[string]string `json:"stream"`
	Values [][]string        `json:"values"`
}

type LokiPushRequest struct {
	Streams []LokiStream `json:"streams"`
}

func NewLokiClient(cfg *config.LokiConfig, logger *logrus.Logger) LokiClient {
	return &lokiClient{
		config: cfg,
		client: &http.Client{Timeout: 10 * time.Second},
		logger: logger,
	}
}

func (l *lokiClient) SendLog(log *models.LogEntry) error {
	return l.SendBatchLogs([]*models.LogEntry{log})
}

func (l *lokiClient) SendBatchLogs(logs []*models.LogEntry) error {
	if len(logs) == 0 {
		return nil
	}

	streams := make(map[string]*LokiStream)

	for _, log := range logs {
		streamKey := fmt.Sprintf("%s_%s_%s", log.ServiceName, log.Method, log.LogLevel)

		stream, exists := streams[streamKey]
		if !exists {
			stream = &LokiStream{
				Stream: map[string]string{
					"job":          "econtract_log_service",
					"service_name": log.ServiceName,
					"method":       log.Method,
					"level":        log.LogLevel,
					"environment":  "staging",
				},
				Values: [][]string{},
			}
			streams[streamKey] = stream
		}

		logMessage := l.formatLogMessage(log)
		timestamp := fmt.Sprintf("%d", log.Timestamp.UnixNano())
		stream.Values = append(stream.Values, []string{timestamp, logMessage})
	}

	var streamsList []LokiStream
	for _, stream := range streams {
		streamsList = append(streamsList, *stream)
	}

	pushRequest := LokiPushRequest{Streams: streamsList}
	return l.pushToLoki(pushRequest)
}

func (l *lokiClient) formatLogMessage(log *models.LogEntry) string {
	logData := map[string]interface{}{
		"service_name": log.ServiceName,
		"endpoint":     log.Endpoint,
		"method":       log.Method,
		"request_id":   log.RequestID,
		"ip_address":   log.IPAddress,
		"status_code":  log.StatusCode,
		"duration_ms":  log.DurationMs,
		"log_level":    log.LogLevel,
		"timestamp":    log.Timestamp.Format(time.RFC3339),
	}

	if log.UserID != "" {
		logData["user_id"] = log.UserID
	}

	if len(log.RequestBody) > 0 && len(log.RequestBody) < 10000 {
		var requestBodyJSON interface{}
		if err := json.Unmarshal([]byte(log.RequestBody), &requestBodyJSON); err == nil {
			logData["request_body"] = requestBodyJSON
		} else {
			logData["request_body"] = log.RequestBody
		}
	}

	if len(log.ResponseBody) > 0 && len(log.ResponseBody) < 10000 {
		var responseBodyJSON interface{}
		if err := json.Unmarshal([]byte(log.ResponseBody), &responseBodyJSON); err == nil {
			logData["response_body"] = responseBodyJSON
		} else {
			logData["response_body"] = log.ResponseBody
		}
	}

	if log.ErrorMessage != "" {
		logData["error_message"] = log.ErrorMessage
	}
	if log.Metadata != "" && log.Metadata != "{}" {
		var metadataJSON interface{}
		if err := json.Unmarshal([]byte(log.Metadata), &metadataJSON); err == nil {
			logData["metadata"] = metadataJSON
		} else {
			logData["metadata"] = log.Metadata
		}
	}

	buffer := new(bytes.Buffer)
	encoder := json.NewEncoder(buffer)
	encoder.SetEscapeHTML(false)

	if err := encoder.Encode(logData); err != nil {
		l.logger.WithError(err).Error("Failed to marshal log message")
		return fmt.Sprintf(`{"error": "failed to marshal log", "request_id": "%s"}`, log.RequestID)
	}

	result := buffer.String()
	if len(result) > 0 && result[len(result)-1] == '\n' {
		result = result[:len(result)-1]
	}

	return result
}

func (l *lokiClient) pushToLoki(request LokiPushRequest) error {
	jsonData, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("failed to marshal push request: %w", err)
	}

	url := fmt.Sprintf("%s/loki/api/v1/push", l.config.URL)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	if l.config.Username != "" && l.config.Password != "" {
		req.SetBasicAuth(l.config.Username, l.config.Password)
	}
	if l.config.TenantID != "" {
		req.Header.Set("X-Scope-OrgID", l.config.TenantID)
	}

	resp, err := l.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request to Loki: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("loki returned non-success status code: %d", resp.StatusCode)
	}

	return nil
}
