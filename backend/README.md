# Aether Backend

Go backend for the Aether project architect platform, built with Clean Architecture principles.

## Architecture

This backend follows Clean Architecture with feature-based modularity:

```
/cmd/api              # Entry point (main.go)
/internal
  /platform           # Shared platform utilities
    /response         # Standardized JSON envelope
    /logger           # Logging utility
    /middleware       # Auth, recovery, CORS
    /router           # Route definitions
  /features
    /project          # Project feature
      /domain         # Entities & interfaces
      /data           # Supabase implementation
      /infrastructure # External API clients (OpenAI, MCP)
      service.go      # Business logic
      handler.go      # HTTP handlers
```

## Four Strict Go Patterns

### 1. Generic Response Wrapper
All API responses use a standardized JSON envelope:

```go
type Envelope struct {
    Success bool   `json:"success"`
    Data    any    `json:"data,omitempty"`
    Error   string `json:"error,omitempty"`
}
```

### 2. Pointer-First Domain Strategy
- All repository and service methods return pointers for entities
- DTOs use pointers to distinguish between null and zero values
- Example: `GetProject(id string) (*Project, error)`

### 3. Supabase Client Singleton
- Client initialized once in `main.go`
- Injected into repositories via constructors
- No handler-level initialization

### 4. Strict Modularity (200-Line Rule)
- No file exceeds 200 lines
- Router definitions in `internal/platform/router`
- Middleware logic in `internal/platform/middleware`
- `main.go` only handles high-level initialization

## Setup

1. Install dependencies:
```bash
cd backend
go mod download
```

2. Create `.env` file:
```bash
cp .env.example .env
```

3. Update environment variables:
```env
SUPABASE_URL=https://your-project.supabase.co
SUPABASE_KEY=your-anon-key-here
OPENAI_API_KEY=your-openai-key
PORT=8080
```

4. Run the server:
```bash
go run cmd/api/main.go
```

5. Test the health endpoint:
```bash
curl http://localhost:8080/health
```

## Environment Variables

- `SUPABASE_URL` - Your Supabase project URL
- `SUPABASE_KEY` - Your Supabase anon key
- `OPENAI_API_KEY` - OpenAI API key for LLM generation
- `MCP_ENDPOINT` - Context7 MCP server endpoint (optional)
- `PORT` - Server port (default: 8080)

## Development

### Adding New Features

1. Create feature directory under `/internal/features/{feature-name}`
2. Add domain entities and interfaces in `/domain`
3. Implement data layer in `/data`
4. Add infrastructure clients in `/infrastructure`
5. Implement service logic in `service.go`
6. Create HTTP handlers in `handler.go`
7. Wire dependencies in `main.go`

### Testing

```bash
go test ./...
```

## API Endpoints

- `GET /health` - Health check endpoint

### Project Endpoints (Coming Soon)
- `POST /api/projects` - Create a new project
- `GET /api/projects/{id}` - Get project by ID
- `GET /api/projects?user_id={user_id}` - Get user's projects
- `POST /api/projects/{id}/autosave` - Auto-save graph state
- `POST /api/projects/{id}/generate` - Generate project graph from prompt

## Tech Stack

- **Framework**: Go 1.21+ (standard library `net/http`)
- **Database**: Supabase (PostgreSQL)
- **Auth**: Supabase Auth (JWT)
- **AI**: OpenAI GPT-4
- **Tools**: Context7 MCP Server
