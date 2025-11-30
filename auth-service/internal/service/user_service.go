package service

import (
	"auth-service/internal/models"
	"auth-service/internal/repository"
	"auth-service/pkg/broker"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	GetUserByID(id string) (*models.UserInfo, error)
	GetUsers(page, limit int) (*models.UserListResponse, int64, error)
	UpdateUser(id string, req *models.UpdateUserRequest) (*models.UserInfo, error)
	ChangePassword(id string, req *models.ChangePasswordRequest) error
	UpdateUserStatus(id string, req *models.UpdateUserStatusRequest) error
	DeleteUser(id string) error
}

type userService struct {
	userRepo repository.UserRepository
	rabbitMQ *broker.RabbitMQ
}

func NewUserService(userRepo repository.UserRepository, rabbitMQ *broker.RabbitMQ) UserService {
	return &userService{
		userRepo: userRepo,
		rabbitMQ: rabbitMQ,
	}
}

func (s *userService) GetUserByID(id string) (*models.UserInfo, error) {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	return &models.UserInfo{
		ID:       user.ID,
		Email:    user.Email,
		Name:     user.Name,
		Phone:    user.Phone,
		IsActive: user.IsActive,
	}, nil
}

func (s *userService) GetUsers(page, limit int) (*models.UserListResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	users, total, err := s.userRepo.List(page, limit)
	if err != nil {
		return nil, 0, err
	}

	userInfos := make([]models.UserInfo, 0, len(users))
	for _, user := range users {
		userInfos = append(userInfos, models.UserInfo{
			ID:       user.ID,
			Email:    user.Email,
			Name:     user.Name,
			Phone:    user.Phone,
			IsActive: user.IsActive,
		})
	}

	return &models.UserListResponse{
		Users: userInfos,
	}, total, nil
}

func (s *userService) UpdateUser(id string, req *models.UpdateUserRequest) (*models.UserInfo, error) {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}

	if err := s.userRepo.Update(user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	if s.rabbitMQ != nil {
		_ = s.rabbitMQ.PublishUserUpdated(user.ID, user.Email, map[string]interface{}{
			"name":  user.Name,
			"phone": user.Phone,
		})
	}

	return &models.UserInfo{
		ID:       user.ID,
		Email:    user.Email,
		Name:     user.Name,
		Phone:    user.Phone,
		IsActive: user.IsActive,
	}, nil
}

func (s *userService) ChangePassword(id string, req *models.ChangePasswordRequest) error {
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		return errors.New("old password is incorrect")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	user.Password = string(hashedPassword)

	if err := s.userRepo.Update(user); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	return nil
}

func (s *userService) UpdateUserStatus(id string, req *models.UpdateUserStatusRequest) error {
	if err := s.userRepo.UpdateStatus(id, req.IsActive); err != nil {
		return fmt.Errorf("failed to update user status: %w", err)
	}

	user, _ := s.userRepo.FindByID(id)
	if user != nil && s.rabbitMQ != nil {
		_ = s.rabbitMQ.PublishUserUpdated(user.ID, user.Email, map[string]interface{}{
			"is_active": req.IsActive,
		})
	}

	return nil
}

func (s *userService) DeleteUser(id string) error {
	// Verify user exists before deleting
	user, err := s.userRepo.FindByID(id)
	if err != nil {
		return err
	}

	if err := s.userRepo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	if s.rabbitMQ != nil {
		_ = s.rabbitMQ.PublishUserDeleted(user.ID, user.Email)
	}

	return nil
}
