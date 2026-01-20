package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/ayanasamuel8/aether/internal/features/project"
	"github.com/ayanasamuel8/aether/internal/features/project/data"
	"github.com/ayanasamuel8/aether/internal/features/project/infrastructure"
	"github.com/ayanasamuel8/aether/internal/platform/logger"
	"github.com/ayanasamuel8/aether/internal/platform/router"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		// .env file is optional in production
		fmt.Println("No .env file found, using system environment variables")
	}

	// Initialize logger
	log := logger.New()
	log.Info("Starting Aether Backend API...")

	// Initialize Supabase client singleton
	supabaseClient, err := data.NewClient()
	if err != nil {
		log.Fatal("Failed to initialize Supabase client: %v", err)
	}
	log.Info("Supabase client initialized successfully")

	// Initialize infrastructure clients
	openAIKey := os.Getenv("OPENAI_API_KEY")
	if openAIKey != "" {
		log.Info("OpenAI API key configured - using real AI generation")
	} else {
		log.Info("No OpenAI API key found - using mock AI generation")
	}
	
	aiClient := infrastructure.NewAIClient(
		openAIKey,
		"gpt-4",
	)
	mcpClient := infrastructure.NewMCPClient(
		os.Getenv("MCP_ENDPOINT"),
	)

	// Initialize repositories (dependency injection)
	projectRepo := data.NewProjectRepository(supabaseClient)

	// Initialize services (dependency injection)
	projectService := project.NewService(projectRepo, aiClient, mcpClient)

	// Initialize handlers (dependency injection)
	projectHandler := project.NewHandler(projectService, log)

	// Create router with all middleware and routes
	r := router.New(log, projectHandler)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Info("Server starting on port %s", port)
	log.Info("API endpoints available at http://localhost:%s/api", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatal("Server failed to start: %v", err)
	}
}
