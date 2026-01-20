package domain

// ProjectRepository defines the interface for project data access.
// All methods return pointers following the pointer-first domain strategy.
type ProjectRepository interface {
	// Create inserts a new project and returns a pointer to it.
	Create(input *CreateProjectInput) (*Project, error)

	// GetByID retrieves a project by ID. Returns nil if not found.
	GetByID(id string) (*Project, error)

	// GetByUserID retrieves all projects for a user.
	GetByUserID(userID string) ([]*Project, error)

	// Update updates a project and returns the updated pointer.
	Update(id string, input *UpdateProjectInput) (*Project, error)

	// Delete removes a project by ID.
	Delete(id string) error

	// SaveGraph updates only the graph_data field for a project.
	SaveGraph(id string, graphData *GraphData) error
}
