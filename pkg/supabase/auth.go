package supabase

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// AuthResponse represents Supabase auth response
type AuthResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
	User         User   `json:"user"`
}

// User represents Supabase user
type User struct {
	ID                 string                 `json:"id"`
	Email              string                 `json:"email"`
	EmailConfirmedAt   *time.Time             `json:"email_confirmed_at"`
	Phone              string                 `json:"phone"`
	ConfirmationSentAt *time.Time             `json:"confirmation_sent_at"`
	ConfirmedAt        *time.Time             `json:"confirmed_at"`
	LastSignInAt       *time.Time             `json:"last_sign_in_at"`
	Role               string                 `json:"role"`
	UpdatedAt          *time.Time             `json:"updated_at"`
	CreatedAt          time.Time              `json:"created_at"`
	AppMetadata        map[string]interface{} `json:"app_metadata"`
	UserMetadata       map[string]interface{} `json:"user_metadata"`
}

// SignUp creates a new user
func (c *Client) SignUp(ctx context.Context, email, password string) (*AuthResponse, error) {
	url := fmt.Sprintf("%s/auth/v1/signup", c.URL)
	
	payload := map[string]string{
		"email":    email,
		"password": password,
	}
	
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", c.Key)
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("signup failed: %s", string(respBody))
	}
	
	var authResp AuthResponse
	if err := json.Unmarshal(respBody, &authResp); err != nil {
		return nil, err
	}
	
	return &authResp, nil
}

// SignIn authenticates a user
func (c *Client) SignIn(ctx context.Context, email, password string) (*AuthResponse, error) {
	url := fmt.Sprintf("%s/auth/v1/token?grant_type=password", c.URL)
	
	payload := map[string]string{
		"email":    email,
		"password": password,
	}
	
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", c.Key)
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("login failed: %s", string(respBody))
	}
	
	var authResp AuthResponse
	if err := json.Unmarshal(respBody, &authResp); err != nil {
		return nil, err
	}
	
	return &authResp, nil
}

// GetUser gets user info from JWT token
func (c *Client) GetUser(ctx context.Context, token string) (*User, error) {
	url := fmt.Sprintf("%s/auth/v1/user", c.URL)
	
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("apikey", c.Key)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("get user failed: %s", string(respBody))
	}
	
	var user User
	if err := json.Unmarshal(respBody, &user); err != nil {
		return nil, err
	}
	
	return &user, nil
}

// SignOut signs out a user
func (c *Client) SignOut(ctx context.Context, token string) error {
	url := fmt.Sprintf("%s/auth/v1/logout", c.URL)
	
	req, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return err
	}
	
	req.Header.Set("apikey", c.Key)
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("logout failed: %s", string(respBody))
	}
	
	return nil
}

// RefreshToken refreshes an access token
func (c *Client) RefreshToken(ctx context.Context, refreshToken string) (*AuthResponse, error) {
	url := fmt.Sprintf("%s/auth/v1/token?grant_type=refresh_token", c.URL)
	
	payload := map[string]string{
		"refresh_token": refreshToken,
	}
	
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", c.Key)
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("refresh token failed: %s", string(respBody))
	}
	
	var authResp AuthResponse
	if err := json.Unmarshal(respBody, &authResp); err != nil {
		return nil, err
	}
	
	return &authResp, nil
}
