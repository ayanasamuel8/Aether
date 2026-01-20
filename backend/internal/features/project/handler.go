package project

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/ayanasamuel8/aether/internal/features/project/domain"
	"github.com/ayanasamuel8/aether/internal/platform/logger"
	"github.com/ayanasamuel8/aether/internal/platform/response"
)

// Handler handles HTTP requests for project endpoints.
type Handler struct {
	service domain.ProjectService
	log     *logger.Logger
}

// NewHandler creates a new project handler with injected dependencies.
func NewHandler(service domain.ProjectService, log *logger.Logger) *Handler {
	return &Handler{
		service: service,
		log:     log,
	}
}

// Routes returns a Chi router with all project routes.
func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()

	r.Post("/", h.CreateProject)
	r.Post("/generate", h.GenerateProject)
	r.Get("/", h.ListProjects)
	r.Get("/{id}", h.GetProject)
	r.Put("/{id}", h.UpdateProject)
	r.Delete("/{id}", h.DeleteProject)
	r.Post("/{id}/autosave", h.AutoSaveGraph)
	r.Post("/{id}/generate", h.RegenerateGraph)

	return r
}

// GenerateProjectRequest represents the request for generating a project.
type GenerateProjectRequest struct {
	Prompt string `json:"prompt"`
}

// CreateProject handles POST /api/projects
func (h *Handler) CreateProject(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateProjectInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	// Extract user_id from context (set by auth middleware)
	userID := r.Context().Value("user_id")
	if userID == nil {
		// For development, use from request body
		if input.UserID == "" {
			response.Unauthorized(w, "Missing user authentication")
			return
		}
	} else {
		input.UserID = userID.(string)
	}

	// Validate input
	if input.Name == "" || input.Prompt == "" {
		response.BadRequest(w, "Name and prompt are required")
		return
	}

	project, err := h.service.CreateProject(&input)
	if err != nil {
		h.log.Error("failed to create project: %v", err)
		response.InternalServerError(w, "Failed to create project")
		return
	}

	response.Created(w, project)
}

// GenerateProject handles POST /api/projects/generate
func (h *Handler) GenerateProject(w http.ResponseWriter, r *http.Request) {
	var req GenerateProjectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if req.Prompt == "" {
		response.BadRequest(w, "Prompt is required")
		return
	}

	// Get user ID
	userID := r.Context().Value("user_id")
	if userID == nil {
		// For development without auth
		userID = "dev-user"
	}

	// Create project input
	input := &domain.CreateProjectInput{
		UserID:      userID.(string),
		Name:        "Generated Project",
		Description: nil,
		Prompt:      req.Prompt,
	}

	// Create project
	project, err := h.service.CreateProject(input)
	if err != nil {
		h.log.Error("failed to create project: %v", err)
		response.InternalServerError(w, "Failed to create project")
		return
	}

	// Generate graph asynchronously
	go func() {
		graphData, err := h.service.GenerateProjectGraph(project.ID, req.Prompt)
		if err != nil {
			h.log.Error("failed to generate graph: %v", err)
		} else {
			h.log.Info("Graph generated for project %s", project.ID)
			// Update project with generated data
			project.GraphData = graphData
		}
	}()

	response.Created(w, project)
}

// GetProject handles GET /api/projects/{id}
func (h *Handler) GetProject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.BadRequest(w, "Missing project ID")
		return
	}

	project, err := h.service.GetProject(id)
	if err != nil {
		response.NotFound(w, "Project not found")
		return
	}

	response.Success(w, project)
}

// ListProjects handles GET /api/projects
func (h *Handler) ListProjects(w http.ResponseWriter, r *http.Request) {
	// Extract user_id from context
	userID := r.Context().Value("user_id")
	if userID == nil {
		// For development, try query parameter
		userID = r.URL.Query().Get("user_id")
		if userID == "" || userID == nil {
			userID = "dev-user"
		}
	}

	projects, err := h.service.GetUserProjects(userID.(string))
	if err != nil {
		h.log.Error("failed to get user projects: %v", err)
		response.InternalServerError(w, "Failed to retrieve projects")
		return
	}

	// Wrap slice in a struct for the generic response
	type ProjectListResponse struct {
		Projects []*domain.Project `json:"projects"`
	}
	resp := &ProjectListResponse{Projects: projects}
	response.Success(w, resp)
}

// UpdateProject handles PUT /api/projects/{id}
func (h *Handler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.BadRequest(w, "Missing project ID")
		return
	}

	var input domain.UpdateProjectInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	project, err := h.service.UpdateProject(id, &input)
	if err != nil {
		h.log.Error("failed to update project: %v", err)
		response.InternalServerError(w, "Failed to update project")
		return
	}

	response.Success(w, project)
}

// DeleteProject handles DELETE /api/projects/{id}
func (h *Handler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.BadRequest(w, "Missing project ID")
		return
	}

	if err := h.service.DeleteProject(id); err != nil {
		h.log.Error("failed to delete project: %v", err)
		response.InternalServerError(w, "Failed to delete project")
		return
	}

	type DeleteResponse struct {
		Message string `json:"message"`
	}
	msg := &DeleteResponse{Message: "Project deleted successfully"}
	response.Success(w, msg)
}

// AutoSaveGraph handles POST /api/projects/{id}/autosave
func (h *Handler) AutoSaveGraph(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.BadRequest(w, "Missing project ID")
		return
	}

	var graphData domain.GraphData
	if err := json.NewDecoder(r.Body).Decode(&graphData); err != nil {
		response.BadRequest(w, "Invalid graph data")
		return
	}

	if err := h.service.AutoSaveGraph(id, &graphData); err != nil {
		h.log.Error("failed to autosave graph: %v", err)
		response.InternalServerError(w, "Failed to save graph")
		return
	}

	type SaveResponse struct {
		Message string `json:"message"`
		SavedAt string `json:"saved_at"`
	}
	msg := &SaveResponse{
		Message: "Graph saved successfully",
		SavedAt: "",
	}
	response.Success(w, msg)
}

// RegenerateGraph handles POST /api/projects/{id}/generate
func (h *Handler) RegenerateGraph(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		response.BadRequest(w, "Missing project ID")
		return
	}

	// Get existing project
	project, err := h.service.GetProject(id)
	if err != nil {
		response.NotFound(w, "Project not found")
		return
	}

	// Generate new graph
	graphData, err := h.service.GenerateProjectGraph(id, project.Prompt)
	if err != nil {
		h.log.Error("failed to regenerate graph: %v", err)
		response.InternalServerError(w, "Failed to regenerate graph")
		return
	}

	response.Success(w, graphData)
}
