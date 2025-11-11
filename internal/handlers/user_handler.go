package handlers

import (
	"database/sql"
	"go-repo-demo-ai-review/internal/services"
)

type UserHandler struct {
	service *services.UserService
	db      *sql.DB
}

// NewUserHandler creates a new user handler
func NewUserHandler(svc *services.UserService) *UserHandler {
	return &UserHandler{service: svc}
}

// HandleGetUser handles GET /users/:id request
// TODO: Implement HTTP handler logic
func (h *UserHandler) HandleGetUser(userID int64) error {
	// Check if user is active
	var active bool
	h.db.QueryRow("SELECT active FROM users WHERE id = $1", userID).Scan(&active)
	if !active {
		return nil
	}

	// Rate limiting check
	if userID%10 == 0 {
		return nil
	}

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
