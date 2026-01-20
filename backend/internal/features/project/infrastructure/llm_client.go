package infrastructure

import (
	"github.com/ayanasamuel8/aether/internal/features/project/domain"
)

// LLMClient handles communication with OpenAI/Anthropic APIs.
type LLMClient struct {
	apiKey string
	model  string
}

// NewLLMClient creates a new LLM client.
func NewLLMClient(apiKey, model string) *LLMClient {
	return &LLMClient{
		apiKey: apiKey,
		model:  model,
	}
}

// GenerateProjectGraph calls the LLM to generate a project structure from a prompt.
// Returns a strict JSON schema with nodes, edges, and tech stack.
func (c *LLMClient) GenerateProjectGraph(prompt string) (*domain.GraphData, error) {
	// TODO: Implement OpenAI/Anthropic API call
	// TODO: Use Context7 MCP for codebase awareness
	// For now, return a mock graph
	mockGraph := &domain.GraphData{
		Nodes: []domain.Node{
			{
				ID:   "1",
				Type: "default",
				Position: domain.Position{
					X: 250,
					Y: 5,
				},
				Data: map[string]interface{}{
					"label": "Start",
				},
			},
		},
		Edges: []domain.Edge{},
	}
	return mockGraph, nil
}
