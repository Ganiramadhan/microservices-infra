package grpc

import (
	"context"
	"time"

	pb "product-service/api/grpc/proto/log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type LogClient struct {
	client pb.LogServiceClient
	conn   *grpc.ClientConn
}

func NewLogClient(address string) (*LogClient, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.DialContext(ctx, address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	client := pb.NewLogServiceClient(conn)

	return &LogClient{
		client: client,
		conn:   conn,
	}, nil
}

func (lc *LogClient) Close() error {
	if lc.conn != nil {
		return lc.conn.Close()
	}
	return nil
}

func (lc *LogClient) LogRequest(ctx context.Context, req *pb.LogRequestMessage) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := lc.client.LogRequest(ctx, req)
	return err
}

func (lc *LogClient) BatchLogRequest(ctx context.Context, logs []*pb.LogRequestMessage) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := lc.client.BatchLogRequest(ctx, &pb.BatchLogRequestMessage{
		Logs: logs,
	})
	return err
}

// Helper function to create a log request message
func CreateLogRequest(serviceName, endpoint, method, requestID, userID, ipAddress, userAgent string,
	requestBody, responseBody string, statusCode int, durationMs int64, errorMessage, logLevel string) *pb.LogRequestMessage {
	return &pb.LogRequestMessage{
		ServiceName:  serviceName,
		Endpoint:     endpoint,
		Method:       method,
		RequestId:    requestID,
		UserId:       userID,
		IpAddress:    ipAddress,
		UserAgent:    userAgent,
		RequestBody:  requestBody,
		ResponseBody: responseBody,
		StatusCode:   int32(statusCode),
		DurationMs:   durationMs,
		ErrorMessage: errorMessage,
		Timestamp:    time.Now().Format(time.RFC3339),
		LogLevel:     logLevel,
	}
}
