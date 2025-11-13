package domain

import (
	"context"
	"time"
)

// User represents a user entity in our domain
// Data ini disimpan di public.users dan terhubung dengan auth.users
type User struct {
	ID        string    `json:"id"`
	AuthID    string    `json:"auth_id"`     // Foreign key to auth.users
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone,omitempty"`
	AvatarURL string    `json:"avatar_url,omitempty"`
	Bio       string    `json:"bio,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateUserRequest represents the data needed to create a new user
type CreateUserRequest struct {
	AuthID string `json:"auth_id" binding:"required"`
	Email  string `json:"email" binding:"required,email"`
	Name   string `json:"name" binding:"omitempty,min=2"`
	Phone  string `json:"phone" binding:"omitempty"`
}

// UpdateUserRequest represents the data needed to update a user
type UpdateUserRequest struct {
	Name      string `json:"name" binding:"omitempty,min=2"`
	Phone     string `json:"phone" binding:"omitempty"`
	AvatarURL string `json:"avatar_url" binding:"omitempty"`
	Bio       string `json:"bio" binding:"omitempty"`
}

// UserRepository defines the interface for user data operations
type UserRepository interface {
	Create(ctx context.Context, req *CreateUserRequest) (*User, error)
	GetByID(ctx context.Context, id string) (*User, error)
	GetByAuthID(ctx context.Context, authID string) (*User, error)
	List(ctx context.Context) ([]*User, error)
	Update(ctx context.Context, id string, req *UpdateUserRequest) (*User, error)
	Delete(ctx context.Context, id string) error
}
