package service

import (
	"auth-service/internal/models"
	"auth-service/internal/repository"
	"auth-service/pkg/broker"
	"auth-service/pkg/jwt"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(req *models.RegisterRequest) (*models.User, error)
	Login(req *models.LoginRequest) (*models.LoginResponse, error)
	RefreshToken(req *models.RefreshTokenRequest) (*models.RefreshTokenResponse, error)
	ValidateToken(token string) (*models.ValidateTokenResponse, error)
	Logout(userID string) error
}

type authService struct {
	userRepo         repository.UserRepository
	refreshTokenRepo repository.RefreshTokenRepository
	jwtManager       *jwt.JWTManager
	rabbitMQ         *broker.RabbitMQ
}

func NewAuthService(
	userRepo repository.UserRepository,
	refreshTokenRepo repository.RefreshTokenRepository,
	jwtManager *jwt.JWTManager,
	rabbitMQ *broker.RabbitMQ,
) AuthService {
	return &authService{
		userRepo:         userRepo,
		refreshTokenRepo: refreshTokenRepo,
		jwtManager:       jwtManager,
		rabbitMQ:         rabbitMQ,
	}
}

func (s *authService) Register(req *models.RegisterRequest) (*models.User, error) {
	existingEmail, _ := s.userRepo.FindByEmail(req.Email)
	if existingEmail != nil {
		return nil, errors.New("email already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &models.User{
		Email:    req.Email,
		Password: string(hashedPassword),
		Name:     req.Name,
		Phone:    req.Phone,
		IsActive: true,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	if s.rabbitMQ != nil {
		_ = s.rabbitMQ.PublishUserCreated(user.ID, user.Email, map[string]interface{}{
			"name":  user.Name,
			"phone": user.Phone,
		})
	}

	return user, nil
}

func (s *authService) Login(req *models.LoginRequest) (*models.LoginResponse, error) {
	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	if !user.IsActive {
		return nil, errors.New("user account is inactive")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid email or password")
	}

	accessToken, err := s.jwtManager.GenerateAccessToken(user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshTokenString, expiresAt, err := s.jwtManager.GenerateRefreshToken(user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	refreshToken := &models.RefreshToken{
		UserID:    user.ID,
		Token:     refreshTokenString,
		ExpiresAt: expiresAt,
	}

	if err := s.refreshTokenRepo.Create(refreshToken); err != nil {
		return nil, fmt.Errorf("failed to save refresh token: %w", err)
	}

	return &models.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshTokenString,
		TokenType:    "Bearer",
		ExpiresIn:    int(s.jwtManager.GetAccessTokenExpiry().Seconds()),
		User: &models.UserInfo{
			ID:       user.ID,
			Email:    user.Email,
			Name:     user.Name,
			Phone:    user.Phone,
			IsActive: user.IsActive,
		},
	}, nil
}

func (s *authService) RefreshToken(req *models.RefreshTokenRequest) (*models.RefreshTokenResponse, error) {
	_, err := s.refreshTokenRepo.FindByToken(req.RefreshToken)
	if err != nil {
		return nil, errors.New("invalid or expired refresh token")
	}

	claims, err := s.jwtManager.ValidateToken(req.RefreshToken)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}

	user, err := s.userRepo.FindByID(claims.UserID.String())
	if err != nil {
		return nil, errors.New("user not found")
	}

	if !user.IsActive {
		return nil, errors.New("user account is inactive")
	}

	accessToken, err := s.jwtManager.GenerateAccessToken(user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	return &models.RefreshTokenResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int(s.jwtManager.GetAccessTokenExpiry().Seconds()),
	}, nil
}

func (s *authService) ValidateToken(token string) (*models.ValidateTokenResponse, error) {
	claims, err := s.jwtManager.ValidateToken(token)
	if err != nil {
		return &models.ValidateTokenResponse{
			Valid: false,
		}, nil
	}

	user, err := s.userRepo.FindByID(claims.UserID.String())
	if err != nil {
		return &models.ValidateTokenResponse{
			Valid: false,
		}, nil
	}

	if !user.IsActive {
		return &models.ValidateTokenResponse{
			Valid: false,
		}, nil
	}

	return &models.ValidateTokenResponse{
		Valid:  true,
		UserID: user.ID,
		User: &models.UserInfo{
			ID:       user.ID,
			Email:    user.Email,
			Name:     user.Name,
			Phone:    user.Phone,
			IsActive: user.IsActive,
		},
	}, nil
}

func (s *authService) Logout(userID string) error {
	if err := s.refreshTokenRepo.RevokeAllUserTokens(userID); err != nil {
		return fmt.Errorf("failed to revoke tokens: %w", err)
	}
	return nil
}
