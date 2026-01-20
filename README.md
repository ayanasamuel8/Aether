# 🌌 Aether - Agentic Project Architect

> Transform ideas into structured project architectures using AI-powered visual planning.

Aether is a visual project planning platform where a Go backend orchestrates LLM agents to decompose a single prompt into a structured, node-based project map using React Flow.

![Aether Banner](https://img.shields.io/badge/Status-Production%20Ready-success?style=for-the-badge)
![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go)
![React](https://img.shields.io/badge/React-18+-61DAFB?style=for-the-badge&logo=react)
![License](https://img.shields.io/badge/License-MIT-blue?style=for-the-badge)

## ✨ Features

### 🎨 Beautiful UI
- **Dark Mode Glassmorphism** - Modern, elegant design with blur effects
- **Framer Motion Animations** - Smooth, spring-based physics animations
- **Custom Toast Notifications** - Happy/crying face SVGs with animations
- **Parallax Background** - Subtle mouse-follow effect on grid background

### 🤖 AI-Powered
- **Project Generation** - Transform prompts into structured project graphs
- **Smart Node Creation** - AI generates components, features, and dependencies
- **Tech Stack Suggestions** - Automatic technology recommendations
- **Task Breakdown** - Actionable tasks with priorities

### 🎯 Powerful Features
- **Visual Canvas** - Interactive React Flow canvas with custom nodes
- **Auto-Save** - Silent background saves every 30 seconds
- **Project Management** - List, switch, and manage multiple projects
- **Authentication** - Secure user accounts with Supabase Auth
- **Real-time Updates** - Instant graph regeneration

### 🏗️ Clean Architecture
- **Go Backend** - Clean Architecture with feature-based modularity
- **Generic Responses** - Type-safe API responses with Go Generics
- **Pointer-First Strategy** - Memory-efficient domain models
- **Dependency Injection** - Testable, maintainable code
- **200-Line Rule** - Enforced modularity for readability

## 🚀 Quick Start

### Prerequisites
- Node.js 18+
- Go 1.21+
- Supabase account (free tier)

### 1. Clone Repository
```bash
git clone https://github.com/yourusername/aether.git
cd aether
```

### 2. Setup Database
```bash
# Run migration in Supabase SQL Editor
# Or use Supabase CLI:
npx supabase link --project-ref your-ref
npx supabase db push
```

### 3. Start Backend
```bash
cd backend
cp .env.example .env
# Edit .env with your Supabase credentials
go mod download
make run
```

### 4. Start Frontend
```bash
cd frontend
cp .env.example .env
# Edit .env with your API and Supabase URLs
npm install
npm run dev
```

### 5. Open Browser
Navigate to `http://localhost:5173` and start creating projects!

## 📚 Documentation

- **[Setup Guide](SETUP_GUIDE.md)** - Complete setup instructions
- **[Testing Guide](TESTING_GUIDE.md)** - Full testing workflow
- **[Deployment Guide](DEPLOYMENT.md)** - Production deployment
- **[Architecture](ARCHITECTURE_CONFIRMATION.md)** - System architecture
- **[Implementation Complete](IMPLEMENTATION_COMPLETE.md)** - Feature checklist

## 🏛️ Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                         Frontend                            │
│  React + Vite + Tailwind + Framer Motion + React Flow     │
│                                                             │
│  ┌─────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │  Dashboard  │  │ ProjectCanvas│  │  AuthDialog  │     │
│  └─────────────┘  └──────────────┘  └──────────────┘     │
└─────────────────────────────────────────────────────────────┘
                           │ REST API
┌─────────────────────────────────────────────────────────────┐
│                      Go Backend                             │
│              Clean Architecture (Chi Router)                │
│                                                             │
│  ┌─────────────────────────────────────────────────────┐  │
│  │              Platform Layer                         │  │
│  │  Response │ Middleware │ Router │ Logger            │  │
│  └─────────────────────────────────────────────────────┘  │
│                           │                                 │
│  ┌─────────────────────────────────────────────────────┐  │
│  │           Project Feature (Domain)                  │  │
│  │  Service │ Repository │ Handler                     │  │
│  └─────────────────────────────────────────────────────┘  │
│                           │                                 │
│  ┌─────────────────────────────────────────────────────┐  │
│  │          Infrastructure Layer                       │  │
│  │  AI Client │ MCP Client │ Supabase Client           │  │
│  └─────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
                           │
┌─────────────────────────────────────────────────────────────┐
│                    Supabase (PostgreSQL)                    │
│  Projects │ Nodes │ Edges │ Auth │ RLS                     │
└─────────────────────────────────────────────────────────────┘
```

## 🛠️ Tech Stack

### Backend
- **Go 1.21+** - High-performance backend
- **Chi Router** - Lightweight HTTP router
- **Supabase Go Client** - Database and auth
- **Clean Architecture** - Maintainable code structure

### Frontend
- **React 18** - Modern UI library
- **Vite** - Lightning-fast build tool
- **Tailwind CSS** - Utility-first styling
- **Framer Motion** - Smooth animations
- **React Flow** - Interactive node graphs
- **Radix UI** - Accessible components
- **Lucide React** - Beautiful icons

### Database
- **Supabase** - PostgreSQL with auth
- **Row Level Security** - Secure data access
- **Real-time** - Live updates (optional)

## 📖 API Endpoints

```
GET  /health                      - Health check
POST /api/projects                - Create project
POST /api/projects/generate       - Generate with AI
GET  /api/projects                - List projects
GET  /api/projects/{id}           - Get project
PUT  /api/projects/{id}           - Update project
DELETE /api/projects/{id}         - Delete project
POST /api/projects/{id}/autosave  - Auto-save graph
POST /api/projects/{id}/generate  - Regenerate graph
```

## 🎨 Screenshots

### Dashboard
Beautiful dark mode interface with glassmorphism effects.

### Project Canvas
Interactive node-based project visualization with React Flow.

### AI Generation
Transform prompts into structured project architectures.

## 🧪 Testing

```bash
# Backend tests
cd backend
make test

# Frontend tests (if configured)
cd frontend
npm test

# Integration tests
# See TESTING_GUIDE.md for complete workflow
```

## 🚢 Deployment

### Recommended Stack
- **Backend:** Railway or Fly.io
- **Frontend:** Vercel or Netlify
- **Database:** Supabase (hosted)

See [DEPLOYMENT.md](DEPLOYMENT.md) for detailed instructions.

## 🤝 Contributing

Contributions are welcome! Please read our contributing guidelines before submitting PRs.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- **Clean Architecture** - Robert C. Martin
- **React Flow** - Webkid GmbH
- **Supabase** - Open source Firebase alternative
- **Framer Motion** - Production-ready animations

## 📧 Contact

- **Issues:** [GitHub Issues](https://github.com/yourusername/aether/issues)
- **Discussions:** [GitHub Discussions](https://github.com/yourusername/aether/discussions)

---

Built with ❤️ using Clean Architecture and modern best practices.

**⭐ Star this repo if you find it helpful!**
