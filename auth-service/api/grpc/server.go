package grpc

import (
	proto "auth-service/api/grpc/proto/auth"
	"auth-service/pkg/jwt"
	"context"
	"fmt"
	"net"

	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
)

type AuthServer struct {
	proto.UnimplementedAuthServiceServer
	jwtManager *jwt.JWTManager
}

func NewAuthServer(jwtManager *jwt.JWTManager) *AuthServer {
	return &AuthServer{
		jwtManager: jwtManager,
	}
}

func (s *AuthServer) ValidateToken(ctx context.Context, req *proto.ValidateTokenRequest) (*proto.ValidateTokenResponse, error) {
	claims, err := s.jwtManager.ValidateToken(req.Token)
	if err != nil {
		return &proto.ValidateTokenResponse{
			Valid:        false,
			ErrorMessage: err.Error(),
		}, nil
	}

	return &proto.ValidateTokenResponse{
		Valid:  true,
		UserId: claims.UserID.String(),
		Email:  claims.Email,
		Name:   "", // Add name to JWT claims if needed
	}, nil
}

func StartGRPCServer(port string, jwtManager *jwt.JWTManager) error {
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	grpcServer := grpc.NewServer()
	authServer := NewAuthServer(jwtManager)
	proto.RegisterAuthServiceServer(grpcServer, authServer)

	logrus.Infof("Auth gRPC server starting on port %s", port)

	if err := grpcServer.Serve(lis); err != nil {
		return fmt.Errorf("failed to serve: %w", err)
	}

	return nil
}
