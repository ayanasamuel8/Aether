package data

import (
	"os"

	"github.com/supabase-community/supabase-go"
)

// Client wraps the Supabase client for dependency injection.
type Client struct {
	supabase *supabase.Client
}

// NewClient creates a new Supabase client singleton.
// This should be called once in main.go and injected into repositories.
func NewClient() (*Client, error) {
	supabaseURL := os.Getenv("SUPABASE_URL")
	supabaseKey := os.Getenv("SUPABASE_SERVICE_ROLE_KEY")

	if supabaseURL == "" || supabaseKey == "" {
		return nil, ErrMissingCredentials
	}

	client, err := supabase.NewClient(supabaseURL, supabaseKey, &supabase.ClientOptions{})
	if err != nil {
		return nil, err
	}

	return &Client{supabase: client}, nil
}

// Supabase returns the underlying Supabase client.
func (c *Client) Supabase() *supabase.Client {
	return c.supabase
}
