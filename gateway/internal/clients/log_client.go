package clients

import (
	"context"
	"fmt"
	"time"

	pb "gateway/api/grpc/proto/log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type LogServiceClient struct {
	conn   *grpc.ClientConn
	client pb.LogServiceClient
}

type LogData struct {
	ServiceName  string
	Endpoint     string
	Method       string
	RequestID    string
	IPAddress    string
	UserAgent    string
	RequestBody  string
	ResponseBody string
	StatusCode   int32
	DurationMs   int64
	ErrorMessage string
	LogLevel     string
	Metadata     map[string]string
}

func NewLogServiceClient(address string) (*LogServiceClient, error) {
	conn, err := grpc.Dial(address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(grpc.WaitForReady(true)),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to log service: %w", err)
	}

	return &LogServiceClient{
		conn:   conn,
		client: pb.NewLogServiceClient(conn),
	}, nil
}

func (c *LogServiceClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

func (c *LogServiceClient) SendLog(ctx context.Context, data *LogData) error {
	req := &pb.LogRequestMessage{
		ServiceName:  data.ServiceName,
		Endpoint:     data.Endpoint,
		Method:       data.Method,
		RequestId:    data.RequestID,
		UserId:       "",
		IpAddress:    data.IPAddress,
		UserAgent:    data.UserAgent,
		RequestBody:  data.RequestBody,
		ResponseBody: data.ResponseBody,
		StatusCode:   data.StatusCode,
		DurationMs:   data.DurationMs,
		ErrorMessage: data.ErrorMessage,
		LogLevel:     data.LogLevel,
		Metadata:     data.Metadata,
		Timestamp:    time.Now().Format(time.RFC3339),
	}

	_, err := c.client.LogRequest(ctx, req)
	return err
}

func (c *LogServiceClient) SendBatchLogs(ctx context.Context, logs []*LogData) error {
	requests := make([]*pb.LogRequestMessage, 0, len(logs))

	for _, data := range logs {
		req := &pb.LogRequestMessage{
			ServiceName:  data.ServiceName,
			Endpoint:     data.Endpoint,
			Method:       data.Method,
			RequestId:    data.RequestID,
			UserId:       "",
			IpAddress:    data.IPAddress,
			UserAgent:    data.UserAgent,
			RequestBody:  data.RequestBody,
			ResponseBody: data.ResponseBody,
			StatusCode:   data.StatusCode,
			DurationMs:   data.DurationMs,
			ErrorMessage: data.ErrorMessage,
			LogLevel:     data.LogLevel,
			Metadata:     data.Metadata,
			Timestamp:    time.Now().Format(time.RFC3339),
		}
		requests = append(requests, req)
	}

	batchReq := &pb.BatchLogRequestMessage{Logs: requests}

	_, err := c.client.BatchLogRequest(ctx, batchReq)
	return err
}
