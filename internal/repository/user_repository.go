package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/belvatd/first-go/internal/domain"
	"github.com/belvatd/first-go/pkg/supabase"
)

// userRepository implements domain.UserRepository
type userRepository struct {
	db *supabase.Client
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *supabase.Client) domain.UserRepository {
	return &userRepository{db: db}
}

// Create creates a new user
func (r *userRepository) Create(ctx context.Context, req *domain.CreateUserRequest) (*domain.User, error) {
	var users []domain.User

	// Insert the user into Supabase public.users
	insertData := map[string]interface{}{
		"auth_id": req.AuthID,
		"email":   req.Email,
	}
	
	if req.Name != "" {
		insertData["name"] = req.Name
	}
	if req.Phone != "" {
		insertData["phone"] = req.Phone
	}

	data, _, err := r.db.From("users").
		Insert(insertData, false, "", "", "").
		Execute()

	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	if err := parseResponse(data, &users); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(users) == 0 {
		return nil, domain.ErrInternal
	}

	return &users[0], nil
}

// GetByID retrieves a user by ID
func (r *userRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	var user domain.User

	data, _, err := r.db.From("users").
		Select("*", "", false).
		Eq("id", id).
		Single().
		Execute()

	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	if len(data) == 0 {
		return nil, domain.ErrNotFound
	}

	if err := parseResponse(data, &user); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &user, nil
}

// GetByAuthID retrieves a user by auth ID
func (r *userRepository) GetByAuthID(ctx context.Context, authID string) (*domain.User, error) {
	var user domain.User

	data, _, err := r.db.From("users").
		Select("*", "", false).
		Eq("auth_id", authID).
		Single().
		Execute()

	if err != nil {
		return nil, fmt.Errorf("failed to get user by auth_id: %w", err)
	}

	if len(data) == 0 {
		return nil, domain.ErrNotFound
	}

	if err := parseResponse(data, &user); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &user, nil
}

// List retrieves all users
func (r *userRepository) List(ctx context.Context) ([]*domain.User, error) {
	var users []domain.User

	data, _, err := r.db.From("users").
		Select("*", "", false).
		Execute()

	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}

	if err := parseResponse(data, &users); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	// Convert []User to []*User
	result := make([]*domain.User, len(users))
	for i := range users {
		result[i] = &users[i]
	}

	return result, nil
}

// Update updates a user
func (r *userRepository) Update(ctx context.Context, id string, req *domain.UpdateUserRequest) (*domain.User, error) {
	updateData := make(map[string]interface{})

	if req.Name != "" {
		updateData["name"] = req.Name
	}
	if req.Phone != "" {
		updateData["phone"] = req.Phone
	}
	if req.AvatarURL != "" {
		updateData["avatar_url"] = req.AvatarURL
	}
	if req.Bio != "" {
		updateData["bio"] = req.Bio
	}

	if len(updateData) == 0 {
		return r.GetByID(ctx, id)
	}

	var users []domain.User

	data, _, err := r.db.From("users").
		Update(updateData, "", "").
		Eq("id", id).
		Execute()

	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	if err := parseResponse(data, &users); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if len(users) == 0 {
		return nil, domain.ErrNotFound
	}

	return &users[0], nil
}

// Delete deletes a user
func (r *userRepository) Delete(ctx context.Context, id string) error {
	var users []domain.User

	data, _, err := r.db.From("users").
		Delete("", "").
		Eq("id", id).
		Execute()

	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	if err := parseResponse(data, &users); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if len(users) == 0 {
		return domain.ErrNotFound
	}

	return nil
}

// parseResponse is a helper function to parse Supabase response
func parseResponse(data []byte, v interface{}) error {
	if len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, v)
}
