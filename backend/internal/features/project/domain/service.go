package domain

// ProjectService defines business logic operations for projects.
// All methods return pointers following the pointer-first domain strategy.
type ProjectService interface {
	// CreateProject creates a new project and triggers LLM generation.
	CreateProject(input *CreateProjectInput) (*Project, error)

	// GetProject retrieves a project by ID.
	GetProject(id string) (*Project, error)

	// GetUserProjects retrieves all projects for a user.
	GetUserProjects(userID string) ([]*Project, error)

	// UpdateProject updates project details.
	UpdateProject(id string, input *UpdateProjectInput) (*Project, error)

	// DeleteProject removes a project.
	DeleteProject(id string) error

	// AutoSaveGraph persists graph state (called every 30s from frontend).
	AutoSaveGraph(id string, graphData *GraphData) error

	// GenerateProjectGraph calls LLM to generate nodes/edges from prompt.
	GenerateProjectGraph(projectID string, prompt string) (*GraphData, error)
}
