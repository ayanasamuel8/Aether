package project

import (
	"github.com/ayanasamuel8/aether/internal/features/project/domain"
	"github.com/ayanasamuel8/aether/internal/features/project/infrastructure"
)

// Service implements domain.ProjectService with business logic.
type Service struct {
	repo      domain.ProjectRepository
	llmClient *infrastructure.AIClient
	mcpClient *infrastructure.MCPClient
}

// NewService creates a new project service with injected dependencies.
func NewService(
	repo domain.ProjectRepository,
	llmClient *infrastructure.AIClient,
	mcpClient *infrastructure.MCPClient,
) *Service {
	return &Service{
		repo:      repo,
		llmClient: llmClient,
		mcpClient: mcpClient,
	}
}

// CreateProject creates a new project and triggers LLM generation.
func (s *Service) CreateProject(input *domain.CreateProjectInput) (*domain.Project, error) {
	// Create project in database
	project, err := s.repo.Create(input)
	if err != nil {
		return nil, err
	}

	// TODO: Trigger async LLM generation using goroutines
	// go s.generateAndSaveGraph(project.ID, input.Prompt)

	return project, nil
}

// GetProject retrieves a project by ID.
func (s *Service) GetProject(id string) (*domain.Project, error) {
	return s.repo.GetByID(id)
}

// GetUserProjects retrieves all projects for a user.
func (s *Service) GetUserProjects(userID string) ([]*domain.Project, error) {
	return s.repo.GetByUserID(userID)
}

// UpdateProject updates project details.
func (s *Service) UpdateProject(id string, input *domain.UpdateProjectInput) (*domain.Project, error) {
	return s.repo.Update(id, input)
}

// DeleteProject removes a project.
func (s *Service) DeleteProject(id string) error {
	return s.repo.Delete(id)
}

// AutoSaveGraph persists graph state (called every 30s from frontend).
func (s *Service) AutoSaveGraph(id string, graphData *domain.GraphData) error {
	return s.repo.SaveGraph(id, graphData)
}

// GenerateProjectGraph calls LLM to generate nodes/edges from prompt.
func (s *Service) GenerateProjectGraph(projectID string, prompt string) (*domain.GraphData, error) {
	// Call LLM client to generate graph
	aiResponse, err := s.llmClient.GenerateProjectGraph(prompt)
	if err != nil {
		return nil, err
	}

	// Convert AIGraphResponse to domain.GraphData
	graphData := &domain.GraphData{
		Nodes: aiResponse.Nodes,
		Edges: aiResponse.Edges,
	}

	// Save graph to database
	if err := s.repo.SaveGraph(projectID, graphData); err != nil {
		return nil, err
	}

	return graphData, nil
}
