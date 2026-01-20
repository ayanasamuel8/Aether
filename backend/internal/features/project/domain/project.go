package domain

import "time"

// Project represents the core domain entity for a project graph.
// Uses pointer fields to distinguish between null and zero values.
type Project struct {
	ID          string     `json:"id"`
	UserID      string     `json:"user_id"`
	Name        string     `json:"name"`
	Description *string    `json:"description,omitempty"`
	Prompt      string     `json:"prompt"`
	GraphData   *GraphData `json:"graph_data,omitempty"`
	TechStack   []string   `json:"tech_stack,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// GraphData represents the React Flow node/edge structure.
type GraphData struct {
	Nodes []Node `json:"nodes"`
	Edges []Edge `json:"edges"`
}

// Node represents a single node in the project graph.
type Node struct {
	ID       string                 `json:"id"`
	Type     string                 `json:"type"`
	Position Position               `json:"position"`
	Data     map[string]interface{} `json:"data"`
}

// Edge represents a connection between nodes.
type Edge struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	Target string `json:"target"`
	Type   *string `json:"type,omitempty"`
}

// Position represents x,y coordinates for a node.
type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// CreateProjectInput represents the input for creating a new project.
type CreateProjectInput struct {
	UserID      string   `json:"user_id"`
	Name        string   `json:"name"`
	Description *string  `json:"description,omitempty"`
	Prompt      string   `json:"prompt"`
	TechStack   []string `json:"tech_stack,omitempty"`
}

// UpdateProjectInput represents the input for updating a project.
type UpdateProjectInput struct {
	Name        *string    `json:"name,omitempty"`
	Description *string    `json:"description,omitempty"`
	GraphData   *GraphData `json:"graph_data,omitempty"`
	TechStack   []string   `json:"tech_stack,omitempty"`
}
