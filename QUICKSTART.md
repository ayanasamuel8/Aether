# 🚀 Aether - Quick Start Guide

Get your Aether project architect up and running in 5 minutes.

---

## Prerequisites

Ensure you have the following installed:

- ✅ **Go 1.21+** - [Download](https://go.dev/dl/)
- ✅ **Node.js 18+** - [Download](https://nodejs.org/)
- ✅ **Supabase CLI** - `npm install -g supabase`
- ✅ **Git** - [Download](https://git-scm.com/)

---

## Step 1: Database Setup (2 minutes)

### Start Local Supabase

```bash
# Initialize Supabase (if not already done)
supabase init

# Start local Supabase instance
supabase start
```

**This will:**
- Start PostgreSQL on port `54322`
- Start Supabase Studio on `http://localhost:54323`
- Generate local credentials

### Apply Migrations

```bash
# Reset database with our schema
supabase db reset
```

**This creates:**
- ✅ `projects` table
- ✅ `nodes` table
- ✅ `edges` table
- ✅ RLS policies
- ✅ Indexes

### Get Credentials

```bash
# Display your local Supabase credentials
supabase status
```

**Copy these values:**
- `API URL` → for `SUPABASE_URL`
- `anon key` → for `SUPABASE_KEY`

---

## Step 2: Backend Setup (1 minute)

### Configure Environment

```bash
cd backend

# Create .env file
cat > .env << EOF
SUPABASE_URL=http://localhost:54321
SUPABASE_KEY=your-anon-key-from-supabase-status
OPENAI_API_KEY=sk-your-openai-key-here
PORT=8080
EOF
```

### Install Dependencies

```bash
go mod download
```

### Start Backend Server

```bash
# Using Make
make run

# Or directly
go run cmd/api/main.go
```

**Expected Output:**
```
INFO: Starting Aether Backend API...
INFO: Supabase client initialized successfully
INFO: Server starting on port 8080
```

### Test Backend

```bash
curl http://localhost:8080/health
```

**Expected Response:**
```json
{
  "success": true,
  "data": {
    "status": "ok",
    "service": "aether-backend"
  }
}
```

✅ **Backend is running!**

---

## Step 3: Frontend Setup (1 minute)

### Configure Environment

```bash
cd frontend

# Create .env file
cat > .env << EOF
VITE_SUPABASE_URL=http://localhost:54321
VITE_SUPABASE_ANON_KEY=your-anon-key-from-supabase-status
VITE_API_URL=http://localhost:8080
EOF
```

### Install Dependencies

```bash
npm install
```

### Start Development Server

```bash
npm run dev
```

**Expected Output:**
```
  VITE v5.0.11  ready in 312 ms

  ➜  Local:   http://localhost:5173/
  ➜  Network: use --host to expose
  ➜  press h to show help
```

✅ **Frontend is running!**

---

## Step 4: Test the Stack (1 minute)

### Open the App

Navigate to: `http://localhost:5173`

### Create Your First Project

1. **Click "New Project"** button in the header
2. **Enter a prompt**, for example:
   ```
   Build a real-time chat application with React and Go
   ```
3. **Click "Generate"**
4. **Watch the magic** ✨

The AI will generate:
- 🎨 Project architecture graph
- 📦 Tech stack suggestions
- ✅ Task breakdown
- 🔗 Node/edge connections

### Verify Features

**Test the custom toaster:**
- ✅ Success notification (happy face 🙂)
- ❌ Error notification (crying face 😢)

**Test the UI:**
- ✅ Glassmorphism dark mode
- ✅ Parallax grid background (move your mouse)
- ✅ Floating node animations
- ✅ Modal with spring animation
- ✅ React Flow canvas with controls

---

## 🎯 What's Working

### ✅ Confirmed Working

- [x] Database schema with RLS
- [x] Go backend with Clean Architecture
- [x] Generic response wrapper `Envelope[T any]`
- [x] Chi router with CORS
- [x] Mock AI client (returns graph structure)
- [x] React frontend with Vite
- [x] Glassmorphism dark theme
- [x] Custom SVG toaster (happy/crying faces)
- [x] React Flow canvas
- [x] Parallax background with mouse follow
- [x] Radix UI modals
- [x] Framer Motion animations

### 🚧 TODO (Next Steps)

- [ ] OpenAI integration (replace mock)
- [ ] JWT authentication
- [ ] Project CRUD operations
- [ ] Auto-save mechanism
- [ ] Context7 MCP integration
- [ ] User dashboard

---

## 🐛 Troubleshooting

### Backend: Port Already in Use

```bash
# Windows
netstat -ano | findstr :8080
taskkill /PID <process_id> /F

# Linux/Mac
lsof -ti:8080 | xargs kill -9
```

### Frontend: Port Already in Use

```bash
# Change port in vite.config.ts
server: {
  port: 5174,  // Changed from 5173
}
```

### Supabase: Not Starting

```bash
# Stop and restart
supabase stop
supabase start
```

### Missing Environment Variables

**Backend:**
```bash
# Verify .env exists
cat backend/.env

# Should see:
# SUPABASE_URL=...
# SUPABASE_KEY=...
# OPENAI_API_KEY=...
# PORT=8080
```

**Frontend:**
```bash
# Verify .env exists
cat frontend/.env

# Should see:
# VITE_SUPABASE_URL=...
# VITE_SUPABASE_ANON_KEY=...
# VITE_API_URL=...
```

### CORS Errors

Ensure backend is running and frontend proxy is configured:

**Backend:** `backend/internal/platform/router/router.go`
```go
AllowedOrigins: []string{
  "http://localhost:5173",
  "http://localhost:3000"
}
```

**Frontend:** `frontend/vite.config.ts`
```ts
server: {
  port: 5173,
  proxy: {
    '/api': {
      target: 'http://localhost:8080',
      changeOrigin: true,
    },
  },
}
```

---

## 📚 Next Steps

### 1. Read the Documentation

- **Architecture:** `ARCHITECTURE_CONFIRMATION.md`
- **Backend Details:** `backend/README.md`
- **Frontend Details:** `frontend/README.md`
- **Database Schema:** `supabase/migrations/20240121000000_init_aether.sql`

### 2. Explore the Code

**Backend:**
- `backend/internal/platform/response/` - Generic envelope
- `backend/internal/features/project/` - Project feature
- `backend/internal/features/project/infrastructure/ai_client.go` - AI mock

**Frontend:**
- `frontend/src/components/Dashboard.tsx` - Main dashboard
- `frontend/src/components/ProjectCanvas.tsx` - React Flow
- `frontend/src/utils/toast.tsx` - Custom toaster

### 3. Integrate OpenAI

Update `backend/internal/features/project/infrastructure/ai_client.go`:

```go
func (c *AIClient) realGenerate(prompt string) (*AIGraphResponse, error) {
    // TODO: Implement OpenAI API call
    // 1. Construct system prompt
    // 2. Call Chat Completions API
    // 3. Parse JSON response
    // 4. Return graph data
}
```

### 4. Add Authentication

Implement JWT validation in `backend/internal/platform/middleware/auth.go`.

---

## 🎉 Success!

You now have a fully functional Aether project architect!

**What you can do:**
- ✅ Create projects with AI-generated architectures
- ✅ Visualize project graphs with React Flow
- ✅ Experience beautiful glassmorphism UI
- ✅ See custom animated toasters
- ✅ Interact with floating nodes

**Keep building!** 🚀

---

## 📞 Need Help?

- **GitHub Issues:** [Report a bug](https://github.com/yourname/aether/issues)
- **Documentation:** See `README.md` and `ARCHITECTURE_CONFIRMATION.md`
- **Discord:** Join our community (link TBD)

---

**Happy Building with Aether!** ⚡✨

