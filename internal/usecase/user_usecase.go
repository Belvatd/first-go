package usecase

import (
	"context"
	"fmt"

	"github.com/belvatd/first-go/internal/domain"
)

// UserUsecase represents the user business logic
type UserUsecase interface {
	CreateUser(ctx context.Context, req *domain.CreateUserRequest) (*domain.User, error)
	GetUser(ctx context.Context, id string) (*domain.User, error)
	GetUserByAuthID(ctx context.Context, authID string) (*domain.User, error)
	ListUsers(ctx context.Context) ([]*domain.User, error)
	UpdateUser(ctx context.Context, id string, req *domain.UpdateUserRequest) (*domain.User, error)
	DeleteUser(ctx context.Context, id string) error
}

// userUsecase implements UserUsecase
type userUsecase struct {
	userRepo domain.UserRepository
}

// NewUserUsecase creates a new user usecase
func NewUserUsecase(userRepo domain.UserRepository) UserUsecase {
	return &userUsecase{
		userRepo: userRepo,
	}
}

// CreateUser creates a new user with business logic validation
func (u *userUsecase) CreateUser(ctx context.Context, req *domain.CreateUserRequest) (*domain.User, error) {
	// Additional business logic can be added here
	// For example: check if email already exists, send welcome email, etc.

	user, err := u.userRepo.Create(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

// GetUser retrieves a user by ID
func (u *userUsecase) GetUser(ctx context.Context, id string) (*domain.User, error) {
	user, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

// GetUserByAuthID retrieves a user by auth ID
func (u *userUsecase) GetUserByAuthID(ctx context.Context, authID string) (*domain.User, error) {
	user, err := u.userRepo.GetByAuthID(ctx, authID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by auth_id: %w", err)
	}

	return user, nil
}

// ListUsers retrieves all users
func (u *userUsecase) ListUsers(ctx context.Context) ([]*domain.User, error) {
	users, err := u.userRepo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	return users, nil
}

// UpdateUser updates a user
func (u *userUsecase) UpdateUser(ctx context.Context, id string, req *domain.UpdateUserRequest) (*domain.User, error) {
	// Additional business logic can be added here
	// For example: validate permissions, audit log, etc.

	user, err := u.userRepo.Update(ctx, id, req)
	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return user, nil
}

// DeleteUser deletes a user
func (u *userUsecase) DeleteUser(ctx context.Context, id string) error {
	// Additional business logic can be added here
	// For example: check dependencies, soft delete, etc.

	err := u.userRepo.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}
