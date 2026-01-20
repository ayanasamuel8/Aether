package data

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/ayanasamuel8/aether/internal/features/project/domain"
)

// ProjectRepository implements domain.ProjectRepository using Supabase.
type ProjectRepository struct {
	client *Client
}

// NewProjectRepository creates a new project repository with injected client.
func NewProjectRepository(client *Client) *ProjectRepository {
	return &ProjectRepository{client: client}
}

// DBProject represents the database model for projects.
type DBProject struct {
	ID          string                 `json:"id"`
	UserID      string                 `json:"user_id"`
	Title       string                 `json:"title"`
	Description *string                `json:"description"`
	Prompt      string                 `json:"prompt"`
	GraphData   map[string]interface{} `json:"graph_data"`
	TechStack   []string               `json:"tech_stack"`
	Status      string                 `json:"status"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// Create inserts a new project into Supabase.
func (r *ProjectRepository) Create(input *domain.CreateProjectInput) (*domain.Project, error) {
	// Prepare database model
	dbProject := map[string]interface{}{
		"user_id":     input.UserID,
		"title":       input.Name,
		"description": input.Description,
		"prompt":      input.Prompt,
		"tech_stack":  input.TechStack,
		"status":      "draft",
	}

	// Insert into Supabase
	data, _, err := r.client.Supabase().From("projects").
		Insert(dbProject, false, "", "", "").
		Execute()

	if err != nil {
		return nil, fmt.Errorf("failed to create project: %w", err)
	}

	// Parse response
	var projects []DBProject
	if err := json.Unmarshal(data, &projects); err != nil {
		return nil, fmt.Errorf("failed to parse project: %w", err)
	}

	if len(projects) == 0 {
		return nil, fmt.Errorf("no project returned from insert")
	}

	return r.dbToDomain(&projects[0]), nil
}

// GetByID retrieves a project by ID from Supabase.
func (r *ProjectRepository) GetByID(id string) (*domain.Project, error) {
	data, _, err := r.client.Supabase().From("projects").
		Select("*", "", false).
		Eq("id", id).
		Single().
		Execute()

	if err != nil {
		return nil, ErrProjectNotFound
	}

	var dbProject DBProject
	if err := json.Unmarshal(data, &dbProject); err != nil {
		return nil, fmt.Errorf("failed to parse project: %w", err)
	}

	return r.dbToDomain(&dbProject), nil
}

// GetByUserID retrieves all projects for a user from Supabase.
func (r *ProjectRepository) GetByUserID(userID string) ([]*domain.Project, error) {
	data, _, err := r.client.Supabase().From("projects").
		Select("*", "", false).
		Eq("user_id", userID).
		Order("created_at", nil).
		Execute()

	if err != nil {
		return nil, fmt.Errorf("failed to get projects: %w", err)
	}

	var dbProjects []DBProject
	if err := json.Unmarshal(data, &dbProjects); err != nil {
		return nil, fmt.Errorf("failed to parse projects: %w", err)
	}

	projects := make([]*domain.Project, len(dbProjects))
	for i, dbProject := range dbProjects {
		projects[i] = r.dbToDomain(&dbProject)
	}

	return projects, nil
}

// Update updates a project in Supabase.
func (r *ProjectRepository) Update(id string, input *domain.UpdateProjectInput) (*domain.Project, error) {
	// Build update map
	updates := make(map[string]interface{})
	if input.Name != nil {
		updates["title"] = *input.Name
	}
	if input.Description != nil {
		updates["description"] = *input.Description
	}
	if input.GraphData != nil {
		updates["graph_data"] = input.GraphData
	}
	if input.TechStack != nil {
		updates["tech_stack"] = input.TechStack
	}

	// Execute update
	data, _, err := r.client.Supabase().From("projects").
		Update(updates, "", "").
		Eq("id", id).
		Execute()

	if err != nil {
		return nil, fmt.Errorf("failed to update project: %w", err)
	}

	var projects []DBProject
	if err := json.Unmarshal(data, &projects); err != nil {
		return nil, fmt.Errorf("failed to parse updated project: %w", err)
	}

	if len(projects) == 0 {
		return nil, ErrProjectNotFound
	}

	return r.dbToDomain(&projects[0]), nil
}

// Delete removes a project from Supabase.
func (r *ProjectRepository) Delete(id string) error {
	_, _, err := r.client.Supabase().From("projects").
		Delete("", "").
		Eq("id", id).
		Execute()

	if err != nil {
		return fmt.Errorf("failed to delete project: %w", err)
	}

	return nil
}

// SaveGraph updates only the graph_data field for a project.
func (r *ProjectRepository) SaveGraph(id string, graphData *domain.GraphData) error {
	updates := map[string]interface{}{
		"graph_data": graphData,
		"status":     "ready",
	}

	_, _, err := r.client.Supabase().From("projects").
		Update(updates, "", "").
		Eq("id", id).
		Execute()

	if err != nil {
		return fmt.Errorf("failed to save graph: %w", err)
	}

	return nil
}

// UpdateStatus updates the project status.
func (r *ProjectRepository) UpdateStatus(id string, status string) error {
	updates := map[string]interface{}{
		"status": status,
	}

	_, _, err := r.client.Supabase().From("projects").
		Update(updates, "", "").
		Eq("id", id).
		Execute()

	if err != nil {
		return fmt.Errorf("failed to update status: %w", err)
	}

	return nil
}

// dbToDomain converts a database model to domain model.
func (r *ProjectRepository) dbToDomain(db *DBProject) *domain.Project {
	var graphData *domain.GraphData
	if db.GraphData != nil {
		// Convert map to GraphData
		nodes := []domain.Node{}
		edges := []domain.Edge{}

		if nodesData, ok := db.GraphData["nodes"].([]interface{}); ok {
			for _, n := range nodesData {
				if nodeMap, ok := n.(map[string]interface{}); ok {
					node := domain.Node{
						ID:   nodeMap["id"].(string),
						Type: nodeMap["type"].(string),
						Data: nodeMap["data"].(map[string]interface{}),
					}
					if pos, ok := nodeMap["position"].(map[string]interface{}); ok {
						node.Position = domain.Position{
							X: pos["x"].(float64),
							Y: pos["y"].(float64),
						}
					}
					nodes = append(nodes, node)
				}
			}
		}

		if edgesData, ok := db.GraphData["edges"].([]interface{}); ok {
			for _, e := range edgesData {
				if edgeMap, ok := e.(map[string]interface{}); ok {
					edge := domain.Edge{
						ID:     edgeMap["id"].(string),
						Source: edgeMap["source"].(string),
						Target: edgeMap["target"].(string),
					}
					if edgeType, ok := edgeMap["type"].(string); ok {
						edge.Type = &edgeType
					}
					edges = append(edges, edge)
				}
			}
		}

		graphData = &domain.GraphData{
			Nodes: nodes,
			Edges: edges,
		}
	}

	return &domain.Project{
		ID:          db.ID,
		UserID:      db.UserID,
		Name:        db.Title,
		Description: db.Description,
		Prompt:      db.Prompt,
		GraphData:   graphData,
		TechStack:   db.TechStack,
		CreatedAt:   db.CreatedAt,
		UpdatedAt:   db.UpdatedAt,
	}
}
