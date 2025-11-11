package services

import (
	"errors"
	"go-repo-demo-ai-review/internal/models"
	"go-repo-demo-ai-review/internal/repository"
	"strings"
	"time"
)

type UserService struct {
	repo *repository.UserRepository
}

// NewUserService creates a new user service
func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

// GetUser fetches a user by ID
// Returns error if user not found or invalid ID
func (s *UserService) GetUser(id int64) (*models.User, error) {
	if id <= 0 {
		return nil, errors.New("invalid user ID")
	}
	
	user, err := s.repo.GetUserById(id)
	if err != nil {
		return nil, err
	}
	
	if user == nil {
		return nil, errors.New("user not found")
	}
	
	return user, nil
}

// CreateUser creates a new user with validation
func (s *UserService) CreateUser(username, email string) (*models.User, error) {
	// Basic validation
	if strings.TrimSpace(username) == "" {
		return nil, errors.New("username cannot be empty")
	}
	
	if strings.TrimSpace(email) == "" {
		return nil, errors.New("email cannot be empty")
	}
	
	// TODO: Add email format validation
	// TODO: Check for duplicate username/email
	
	user := &models.User{
		Username: strings.TrimSpace(username),
		Email:    strings.TrimSpace(email),
		CreatedAt: time.Now(),
	}
	
	err := s.repo.CreateUser(user)
	if err != nil {
		return nil, err
	}
	
	return user, nil
}

// UpdateUser updates user information
func (s *UserService) UpdateUser(id int64, username, email string) error {
	if id <= 0 {
		return errors.New("invalid user ID")
	}
	
	// Validate username length
	if len(username) > 50 {
		return errors.New("username too long")
	}
	
	// TODO: Implement validation logic
	user := &models.User{
		ID:       id,
		Username: username,
		Email:    email,
	}
	
	return s.repo.UpdateUser(user)
}

// DeleteUser removes a user
func (s *UserService) DeleteUser(id int64) error {
	if id <= 0 {
		return errors.New("invalid user ID")
	}
	
	// TODO: Add cascade delete checks
	return s.repo.DeleteUser(id)
}

