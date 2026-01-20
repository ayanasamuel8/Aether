# Aether - Complete Setup Guide

## 🚀 Quick Start

This guide will walk you through setting up and running the complete Aether stack.

## Prerequisites

- **Node.js** 18+ and npm/yarn
- **Go** 1.21+
- **Supabase Account** (free tier works)
- **OpenAI API Key** (optional - uses mock data by default)

## 📦 1. Database Setup (Supabase)

### Create Supabase Project

1. Go to [supabase.com](https://supabase.com) and create a new project
2. Wait for the database to provision (~2 minutes)
3. Go to **Project Settings** → **API** and note:
   - `Project URL`
   - `anon` key (public)
   - `service_role` key (secret)

### Run Migration

```bash
# Install Supabase CLI
npm install -g supabase

# Login to Supabase
npx supabase login

# Link to your project
npx supabase link --project-ref your-project-ref

# Run the migration
npx supabase db push
```

Alternatively, run the migration manually in the Supabase SQL Editor:
1. Go to **SQL Editor** in Supabase dashboard
2. Copy contents of `supabase/migrations/20240121000000_init_aether.sql`
3. Paste and execute

## 🔧 2. Backend Setup (Go)

```bash
cd backend

# Install dependencies
go mod download

# Create .env file
cat > .env << EOF
PORT=8080
SUPABASE_URL=https://your-project.supabase.co
SUPABASE_SERVICE_ROLE_KEY=your-service-role-key
OPENAI_API_KEY=your-openai-key-optional
MCP_ENDPOINT=http://localhost:3000
EOF

# Run the backend
go run cmd/api/main.go
```

The backend will start on `http://localhost:8080`

### Verify Backend Health

```bash
curl http://localhost:8080/health
# Should return: {"success":true,"data":{"status":"ok"}}
```

## 💻 3. Frontend Setup (React + Vite)

```bash
cd frontend

# Install dependencies
npm install

# Create .env file
cat > .env << EOF
VITE_API_URL=http://localhost:8080
VITE_SUPABASE_URL=https://your-project.supabase.co
VITE_SUPABASE_ANON_KEY=your-anon-key
EOF

# Run development server
npm run dev
```

The frontend will start on `http://localhost:5173`

## 🧪 4. Testing the Integration

### Test 1: Health Check

```bash
# Backend health
curl http://localhost:8080/health

# Expected output:
# {"success":true,"data":{"status":"ok"}}
```

### Test 2: Create a Project

```bash
curl -X POST http://localhost:8080/api/projects/generate \
  -H "Content-Type: application/json" \
  -d '{
    "prompt": "Build a REST API for a todo app with authentication"
  }'
```

Expected output: A JSON response with `success: true` and a project object with generated nodes and edges.

### Test 3: List Projects

```bash
curl http://localhost:8080/api/projects?user_id=dev-user
```

### Test 4: Frontend UI

1. Open `http://localhost:5173` in your browser
2. Click "New Project"
3. Enter a prompt like: "Build a React dashboard with user analytics"
4. Submit and watch the project graph generate
5. Nodes should appear on the canvas after ~2-5 seconds
6. Make changes to the canvas - they will auto-save every 30 seconds

## 🔐 5. Authentication (Optional)

### Development Mode
- The app works without authentication in development
- Uses a `dev-user` ID for all operations
- Good for testing and local development

### Production Mode
1. Enable Supabase Auth in your project
2. Go to **Authentication** → **Providers** → Enable Email
3. Update the RLS policies if needed (already configured)
4. In production builds, users will be required to sign in

## 📁 6. Project Structure

```
Aether/
├── backend/                    # Go backend (Clean Architecture)
│   ├── cmd/api/               # Entry point
│   ├── internal/
│   │   ├── features/          # Feature modules
│   │   │   └── project/       # Project feature
│   │   │       ├── domain/    # Business logic
│   │   │       ├── data/      # Database layer
│   │   │       └── infrastructure/ # External APIs
│   │   └── platform/          # Shared utilities
│   └── go.mod
├── frontend/                   # React + Vite frontend
│   ├── src/
│   │   ├── components/        # UI components
│   │   ├── lib/              # Utilities (API, Supabase)
│   │   └── utils/            # Helpers (toast, etc.)
│   └── package.json
└── supabase/
    └── migrations/            # Database schema
```

## 🎨 7. Key Features

### Backend Features
✅ Clean Architecture with feature-based modularity  
✅ Generic response wrapper with Go Generics  
✅ Pointer-first domain strategy  
✅ Singleton Supabase client  
✅ JWT authentication middleware  
✅ CORS-enabled API  
✅ Structured logging  
✅ Auto-save graph data  

### Frontend Features
✅ Dark mode glassmorphism UI  
✅ React Flow canvas with custom nodes  
✅ Framer Motion animations  
✅ Custom toast notifications (happy/crying face SVGs)  
✅ Radix UI accessible modals  
✅ 30-second auto-save  
✅ Project management dashboard  
✅ Authentication flow  

## 🐛 8. Troubleshooting

### Backend Issues

**"Failed to initialize Supabase client"**
- Check your `SUPABASE_URL` and `SUPABASE_SERVICE_ROLE_KEY` in `.env`
- Ensure Supabase project is active

**"Port already in use"**
```bash
# Find process using port 8080
lsof -i :8080
# Kill it
kill -9 <PID>
```

### Frontend Issues

**"Cannot connect to backend"**
- Ensure backend is running on `http://localhost:8080`
- Check `VITE_API_URL` in frontend `.env`
- Check browser console for CORS errors

**"Supabase client error"**
- Verify `VITE_SUPABASE_URL` and `VITE_SUPABASE_ANON_KEY`
- Check network tab in browser DevTools

### Database Issues

**"Migration failed"**
- Ensure you're using the correct project reference
- Check Supabase dashboard for existing tables
- Try running migration manually in SQL Editor

## 🚢 9. Production Deployment

### Backend (Go)

```bash
# Build binary
cd backend
go build -o aether-api cmd/api/main.go

# Run
./aether-api
```

Deploy to:
- **Railway** (recommended)
- **Fly.io**
- **Google Cloud Run**
- **AWS Lambda** (with adapter)

### Frontend (React)

```bash
# Build for production
cd frontend
npm run build

# Output in dist/
```

Deploy to:
- **Vercel** (recommended)
- **Netlify**
- **Cloudflare Pages**

## 📚 10. Next Steps

1. **Add OpenAI Integration**: Replace mock AI client with real OpenAI calls
2. **Context7 MCP**: Integrate Context7 for codebase analysis
3. **Real-time Collaboration**: Add WebSocket support for multi-user editing
4. **Export Features**: Export project graphs as PNG, JSON, or Markdown
5. **Template Library**: Pre-built project templates
6. **Analytics Dashboard**: Track project creation metrics

## 🆘 Support

- **Issues**: Check existing issues or open a new one
- **Documentation**: See `README.md` and `ARCHITECTURE_CONFIRMATION.md`
- **Backend Docs**: See `backend/docs/architecture.md`

## 📄 License

MIT License - see LICENSE file for details
