# Aether Backend Architecture

## Overview

The Aether backend is built using **Clean Architecture** with **feature-based modularity**. It follows four strict Go patterns to ensure maintainability, testability, and scalability.

## Directory Structure

```
backend/
├── cmd/
│   └── api/
│       └── main.go                    # Entry point (DI + server start only)
├── internal/
│   ├── platform/                      # Shared platform utilities
│   │   ├── response/                  # Generic JSON envelope
│   │   │   └── response.go           # Envelope{Success, Data any, Error}
│   │   ├── logger/                    # Structured logging
│   │   │   └── logger.go
│   │   ├── middleware/                # HTTP middleware
│   │   │   ├── auth.go               # JWT authentication
│   │   │   ├── cors.go               # CORS headers
│   │   │   └── recovery.go           # Panic recovery
│   │   └── router/                    # Route definitions
│   │       └── router.go             # Middleware chain + routes
│   └── features/
│       └── project/                   # Project feature module
│           ├── domain/                # Core business entities
│           │   ├── project.go        # Entity definitions
│           │   ├── repository.go     # Repository interface
│           │   └── service.go        # Service interface
│           ├── data/                  # Data layer implementation
│           │   ├── client.go         # Supabase client singleton
│           │   ├── errors.go         # Data layer errors
│           │   └── repository.go     # Repository implementation
│           ├── infrastructure/        # External API clients
│           │   ├── llm_client.go     # OpenAI/Anthropic client
│           │   └── mcp_client.go     # Context7 MCP client
│           ├── service.go             # Business logic implementation
│           └── handler.go             # HTTP handlers
├── docs/
│   ├── architecture.md                # This file
│   └── database-schema.sql            # PostgreSQL schema
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## Four Strict Go Patterns

### 1. Generic Response Wrapper

All API responses use a standardized `Envelope` struct:

```go
type Envelope struct {
    Success bool   `json:"success"`
    Data    any    `json:"data,omitempty"`  // Go 1.18+ generic type
    Error   string `json:"error,omitempty"`
}
```

**Benefits:**
- Consistent API contract
- Type-safe error handling
- Generic payload support with `any`

**Usage:**
```go
response.Success(w, project)        // 200 OK
response.Created(w, project)        // 201 Created
response.BadRequest(w, "message")   // 400 Bad Request
response.InternalServerError(w, "message") // 500 Error
```

### 2. Pointer-First Domain Strategy

All domain layer methods return pointers:

```go
// Repository interface
type ProjectRepository interface {
    Create(input *CreateProjectInput) (*Project, error)
    GetByID(id string) (*Project, error)
    Update(id string, input *UpdateProjectInput) (*Project, error)
}

// Service interface
type ProjectService interface {
    CreateProject(input *CreateProjectInput) (*Project, error)
    GetProject(id string) (*Project, error)
}
```

**Benefits:**
- Idiomatic nil checks (e.g., `if project == nil`)
- Memory efficiency (avoid copying large structs)
- Clear nullability semantics

**DTOs use pointers to distinguish null vs zero:**
```go
type UpdateProjectInput struct {
    Name        *string    `json:"name,omitempty"`        // null if not provided
    Description *string    `json:"description,omitempty"` // null vs empty string
    GraphData   *GraphData `json:"graph_data,omitempty"`  // null if not updated
}
```

### 3. Supabase Client Singleton

The Supabase client is initialized **once** in `main.go` and injected via constructors:

```go
// In main.go
supabaseClient, err := data.NewClient()  // Initialize once

// Inject into repository
projectRepo := data.NewProjectRepository(supabaseClient)

// Inject into service
projectService := project.NewService(projectRepo, llmClient, mcpClient)

// Inject into handler
projectHandler := project.NewHandler(projectService, log)
```

**Benefits:**
- Single source of truth
- Testable (mock injection)
- No handler-level initialization overhead

### 4. Strict Modularity (200-Line Rule)

**Rule:** No file exceeds 200 lines. If it does, refactor immediately.

**Implementation:**
- **main.go**: 69 lines (only DI + server start)
- **response.go**: 70 lines (envelope + helpers)
- **router.go**: Separate package for routes
- **middleware**: Each middleware in its own file (auth.go, cors.go, recovery.go)

**Refactoring Checklist:**
1. If `main.go` > 200 lines → Move routes to `internal/platform/router`
2. If handler > 200 lines → Split by HTTP method
3. If service > 200 lines → Extract sub-services or helpers

## Data Flow

```
[HTTP Request]
    ↓
[Middleware Chain] (CORS → Recovery → Auth)
    ↓
[Router] (Route matching)
    ↓
[Handler] (Request parsing, validation)
    ↓
[Service] (Business logic, orchestration)
    ↓
[Repository] (Data persistence)
    ↓
[Supabase Client] (PostgreSQL queries)
```

## Dependency Injection Flow

```
main.go
  ↓
  ├─→ Logger
  ├─→ Supabase Client (singleton)
  ├─→ LLM Client
  ├─→ MCP Client
  │
  ├─→ Project Repository (+ Supabase Client)
  ├─→ Project Service (+ Repository, LLM, MCP)
  └─→ Project Handler (+ Service, Logger)
```

## Feature Module Pattern

Each feature follows this structure:

```
/features/{feature-name}/
  /domain/              # Pure business logic (no external dependencies)
    entity.go           # Core entities
    repository.go       # Repository interface
    service.go          # Service interface
  /data/                # Data layer (Supabase, PostgreSQL)
    client.go           # Database client
    repository.go       # Repository implementation
    errors.go           # Data-specific errors
  /infrastructure/      # External integrations
    llm_client.go       # AI/LLM client
    mcp_client.go       # MCP server client
  service.go            # Service implementation
  handler.go            # HTTP handlers
```

## Adding a New Feature

1. **Create feature directory:**
   ```bash
   mkdir -p internal/features/{feature-name}/{domain,data,infrastructure}
   ```

2. **Define domain entities and interfaces:**
   ```go
   // domain/entity.go
   type Entity struct { /* fields */ }
   
   // domain/repository.go
   type EntityRepository interface { /* methods */ }
   
   // domain/service.go
   type EntityService interface { /* methods */ }
   ```

3. **Implement data layer:**
   ```go
   // data/repository.go
   type EntityRepository struct {
       client *Client
   }
   
   func NewEntityRepository(client *Client) *EntityRepository {
       return &EntityRepository{client: client}
   }
   ```

4. **Implement service:**
   ```go
   // service.go
   type Service struct {
       repo domain.EntityRepository
   }
   
   func NewService(repo domain.EntityRepository) *Service {
       return &Service{repo: repo}
   }
   ```

5. **Implement handler:**
   ```go
   // handler.go
   type Handler struct {
       service domain.EntityService
       log     *logger.Logger
   }
   
   func NewHandler(service domain.EntityService, log *logger.Logger) *Handler {
       return &Handler{service: service, log: log}
   }
   ```

6. **Wire dependencies in main.go:**
   ```go
   // In main()
   repo := data.NewEntityRepository(supabaseClient)
   service := feature.NewService(repo)
   handler := feature.NewHandler(service, log)
   ```

7. **Add routes in router.go:**
   ```go
   mux.Handle("/api/entities", handler.Routes())
   ```

## Concurrency Pattern (TODO)

For LLM generation and database operations:

```go
func (s *Service) CreateProject(input *domain.CreateProjectInput) (*domain.Project, error) {
    // Create project in DB
    project, err := s.repo.Create(input)
    if err != nil {
        return nil, err
    }
    
    // Trigger async LLM generation
    go func() {
        graphData, err := s.llmClient.GenerateProjectGraph(input.Prompt)
        if err != nil {
            s.log.Error("failed to generate graph: %v", err)
            return
        }
        
        // Save graph to DB
        if err := s.repo.SaveGraph(project.ID, graphData); err != nil {
            s.log.Error("failed to save graph: %v", err)
        }
    }()
    
    return project, nil
}
```

## Testing Strategy

### Unit Tests
- Mock repository/service interfaces
- Test business logic in isolation

### Integration Tests
- Use Supabase local development
- Test full request/response cycle

### Example Test Structure
```go
func TestService_CreateProject(t *testing.T) {
    mockRepo := &mockProjectRepository{}
    service := NewService(mockRepo, nil, nil)
    
    input := &domain.CreateProjectInput{
        UserID: "user-123",
        Name:   "Test Project",
        Prompt: "Build a web app",
    }
    
    project, err := service.CreateProject(input)
    assert.NoError(t, err)
    assert.NotNil(t, project)
}
```

## Environment Configuration

Required environment variables:

```bash
# Supabase
SUPABASE_URL=https://your-project.supabase.co
SUPABASE_KEY=your-anon-key

# AI
OPENAI_API_KEY=sk-...

# MCP (Optional)
MCP_ENDPOINT=http://localhost:8081

# Server
PORT=8080
```

## Next Steps

1. **Implement Supabase queries** in `data/repository.go`
2. **Add JWT authentication** in `middleware/auth.go`
3. **Integrate OpenAI API** in `infrastructure/llm_client.go`
4. **Connect Context7 MCP** in `infrastructure/mcp_client.go`
5. **Add proper routing** with path parameters (consider using `gorilla/mux` or `chi`)
6. **Implement auto-save** graph endpoint with 30-second interval support
7. **Add unit and integration tests**

## References

- [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Supabase Go Client](https://github.com/supabase-community/supabase-go)
- [Go Project Layout](https://github.com/golang-standards/project-layout)
