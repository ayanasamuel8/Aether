package data

import "errors"

var (
	// ErrMissingCredentials is returned when Supabase credentials are not set.
	ErrMissingCredentials = errors.New("missing SUPABASE_URL or SUPABASE_KEY environment variables")

	// ErrProjectNotFound is returned when a project is not found.
	ErrProjectNotFound = errors.New("project not found")

	// ErrUnauthorized is returned when user doesn't have access to a resource.
	ErrUnauthorized = errors.New("unauthorized access to project")
)
