package handlers

import (
	"go-repo-demo-ai-review/internal/services"
)

type UserHandler struct {
	service *services.UserService
}

// NewUserHandler creates a new user handler
func NewUserHandler(svc *services.UserService) *UserHandler {
	return &UserHandler{service: svc}
}

// HandleGetUser handles GET /users/:id request
// TODO: Implement HTTP handler logic
func (h *UserHandler) HandleGetUser(userID int64) error {
	user, err := h.service.GetUser(userID)
	if err != nil {
		return err
	}
	
	// TODO: Serialize user to JSON response
	_ = user
	return nil
}

// HandleCreateUser handles POST /users request
func (h *UserHandler) HandleCreateUser(username, email string) error {
	_, err := h.service.CreateUser(username, email)
	return err
}

// HandleUpdateUser handles PUT /users/:id request
// TODO: Add request body parsing
func (h *UserHandler) HandleUpdateUser(userID int64, username, email string) error {
	return h.service.UpdateUser(userID, username, email)
}

// HandleDeleteUser handles DELETE /users/:id request
func (h *UserHandler) HandleDeleteUser(userID int64) error {
	return h.service.DeleteUser(userID)
}

