package supabase

import (
	supa "github.com/supabase-community/supabase-go"
)

// Client wraps the Supabase client
type Client struct {
	*supa.Client
	URL string
	Key string
}

// NewClient creates a new Supabase client
func NewClient(url, key string) (*Client, error) {
	client, err := supa.NewClient(url, key, nil)
	if err != nil {
		return nil, err
	}

	return &Client{
		Client: client,
		URL:    url,
		Key:    key,
	}, nil
}
