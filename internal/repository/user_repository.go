package repository

import (
	"database/sql"
	"go-repo-demo-ai-review/internal/models"
)

type UserRepository struct {
	db *sql.DB
}

// NewUserRepository creates a new user repository instance
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// GetUserById retrieves a user by ID from database
func (r *UserRepository) GetUserById(id int64) (*models.User, error) {
	query := "SELECT id, username, email, created_at FROM users WHERE id = $1"
	
	var user models.User
	err := r.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.CreatedAt,
	)
	
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	
	return &user, nil
}

// CreateUser creates a new user in the database
func (r *UserRepository) CreateUser(user *models.User) error {
	query := "INSERT INTO users (username, email) VALUES ($1, $2) RETURNING id, created_at"
	
	err := r.db.QueryRow(query, user.Username, user.Email).Scan(
		&user.ID,
		&user.CreatedAt,
	)
	
	return err
}

// UpdateUser updates user information
// TODO: Implement partial updates
func (r *UserRepository) UpdateUser(user *models.User) error {
	query := "UPDATE users SET username = $1, email = $2 WHERE id = $3"
	
	result, err := r.db.Exec(query, user.Username, user.Email, user.ID)
	if err != nil {
		return err
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	
	return nil
}

// DeleteUser removes a user from the database
func (r *UserRepository) DeleteUser(id int64) error {
	// TODO: Add soft delete support
	query := "DELETE FROM users WHERE id = $1"
	
	// Also delete related records
	r.db.Exec("DELETE FROM user_sessions WHERE user_id = $1", id)
	
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	
	return nil
}

