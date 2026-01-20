# Aether - Testing & Integration Guide

## 🧪 Complete Testing Workflow

This guide provides step-by-step instructions to test the full Aether stack.

## Prerequisites

Ensure you have completed the setup from `SETUP_GUIDE.md`:
- ✅ Backend running on `http://localhost:8080`
- ✅ Frontend running on `http://localhost:5173`
- ✅ Supabase database configured and migrated

## 1. Backend API Testing

### Test Suite Overview

The backend exposes the following API endpoints:

```
GET  /health                      - Health check
POST /api/projects                - Create project manually
POST /api/projects/generate       - Generate project with AI
GET  /api/projects                - List all projects
GET  /api/projects/{id}           - Get specific project
PUT  /api/projects/{id}           - Update project
DELETE /api/projects/{id}         - Delete project
POST /api/projects/{id}/autosave  - Auto-save graph data
POST /api/projects/{id}/generate  - Regenerate graph
```

### Test 1: Health Check ✅

```bash
curl http://localhost:8080/health
```

**Expected Response:**
```json
{
  "success": true,
  "data": {
    "status": "ok"
  }
}
```

### Test 2: Generate a Project 🤖

```bash
curl -X POST http://localhost:8080/api/projects/generate \
  -H "Content-Type: application/json" \
  -d '{
    "prompt": "Build a REST API for a todo app with user authentication and PostgreSQL"
  }'
```

**Expected Response:**
```json
{
  "success": true,
  "data": {
    "id": "uuid-here",
    "user_id": "dev-user",
    "name": "Generated Project",
    "prompt": "Build a REST API...",
    "status": "draft",
    "created_at": "2024-01-21T...",
    "updated_at": "2024-01-21T..."
  }
}
```

**Note:** The graph generation happens asynchronously. Wait 2-5 seconds, then fetch the project again to see the `graph_data`.

### Test 3: Get Project with Graph Data 📊

```bash
# Replace {project-id} with the ID from Test 2
curl http://localhost:8080/api/projects/{project-id}
```

**Expected Response:**
```json
{
  "success": true,
  "data": {
    "id": "uuid-here",
    "graph_data": {
      "nodes": [
        {
          "id": "1",
          "type": "input",
          "position": { "x": 0, "y": 0 },
          "data": { "label": "Start" }
        },
        {
          "id": "2",
          "type": "default",
          "position": { "x": 200, "y": 100 },
          "data": { "label": "Backend API" }
        }
      ],
      "edges": [
        {
          "id": "e1-2",
          "source": "1",
          "target": "2"
        }
      ]
    },
    "tech_stack": ["Go", "React", "Supabase"]
  }
}
```

### Test 4: List All Projects 📋

```bash
curl "http://localhost:8080/api/projects?user_id=dev-user"
```

**Expected Response:**
```json
{
  "success": true,
  "data": [
    { "id": "...", "name": "Generated Project", ... },
    { "id": "...", "name": "Another Project", ... }
  ]
}
```

### Test 5: Auto-Save Graph Data 💾

```bash
curl -X POST http://localhost:8080/api/projects/{project-id}/autosave \
  -H "Content-Type: application/json" \
  -d '{
    "nodes": [
      {
        "id": "custom-1",
        "type": "glassNode",
        "position": { "x": 100, "y": 100 },
        "data": { "label": "Custom Node" }
      }
    ],
    "edges": []
  }'
```

**Expected Response:**
```json
{
  "success": true,
  "data": {
    "message": "Graph saved successfully",
    "saved_at": ""
  }
}
```

### Test 6: Delete Project 🗑️

```bash
curl -X DELETE http://localhost:8080/api/projects/{project-id}
```

**Expected Response:**
```json
{
  "success": true,
  "data": {
    "message": "Project deleted successfully"
  }
}
```

## 2. Frontend UI Testing

### Test 1: Load Dashboard ✅

1. Open `http://localhost:5173` in your browser
2. **Expected:** See the Aether dashboard with:
   - Purple gradient "Aether" logo
   - Dark glassmorphic background with parallax effect
   - "New Project" button in the header
   - Empty canvas with grid background

### Test 2: Create New Project 🎨

1. Click **"New Project"** button
2. **Expected:** Radix UI Dialog opens with:
   - Glassmorphic modal with blur effect
   - Textarea input for prompt
   - "Generate" and "Cancel" buttons
3. Enter prompt: `"Build a dashboard with analytics and user management"`
4. Click **"Generate"**
5. **Expected:**
   - Toast notification: "Generating project architecture..." (loading spinner)
   - Modal closes
   - After 2-5 seconds: "Project generated successfully!" (happy face icon)
   - Canvas updates with generated nodes

### Test 3: Interact with Canvas 🖱️

1. **Drag a Node:**
   - Click and drag any node on the canvas
   - **Expected:** Node moves smoothly, position updates
2. **Zoom:**
   - Use mouse wheel to zoom in/out
   - **Expected:** Canvas zooms smoothly
3. **Pan:**
   - Click and drag on empty canvas space
   - **Expected:** Canvas pans
4. **Connect Nodes:**
   - Drag from a node's bottom handle to another node's top handle
   - **Expected:** Edge (connection line) appears
5. **Hover Animation:**
   - Hover over a node
   - **Expected:** Node scales up slightly with glassmorphic glow

### Test 4: Auto-Save Mechanism ⏰

1. Make changes to the canvas (move nodes, add edges)
2. Wait 30 seconds
3. **Expected:**
   - Check browser console: "✅ Auto-saved graph at HH:MM:SS"
   - No toast notification (auto-save is silent)
4. Refresh the page
5. **Expected:** Changes persist (loaded from database)

### Test 5: Project List 📚

1. Click **"List"** icon button in header
2. **Expected:** Project list dialog opens showing all projects with:
   - Project name and description
   - Creation date
   - Tech stack tags
   - Delete button (trash icon)
3. Click on a different project
4. **Expected:** Canvas updates to show that project's graph

### Test 6: Regenerate Graph 🔄

1. Open a project with existing graph data
2. Click **"Refresh"** icon in header
3. **Expected:**
   - Toast: "Regenerating..." (loading)
   - Canvas updates with new generated graph
   - Toast: "Graph regenerated!" (success with happy face)

### Test 7: Error Handling ❌

1. Stop the backend server (`Ctrl+C` in backend terminal)
2. Try to create a new project in the frontend
3. **Expected:**
   - Toast notification with crying face SVG and shake animation
   - Error message: "Network error" or similar
4. Restart backend and try again
5. **Expected:** Works normally

### Test 8: Authentication Flow 🔐

**Note:** In development mode, authentication is optional. For production testing:

1. Sign Out (if signed in)
2. **Expected:** "Sign In" button appears in header
3. Click **"Sign In"**
4. **Expected:** Auth dialog opens with:
   - Email and password inputs
   - "Sign In" / "Sign Up" toggle
5. Enter credentials and sign up/in
6. **Expected:**
   - Toast: "Welcome back!" or "Account created!"
   - User email displayed in header
   - "Sign Out" button available

## 3. Database Verification

### Check Supabase Dashboard

1. Go to your Supabase project dashboard
2. Navigate to **Table Editor**
3. Select **`projects`** table
4. **Expected:** See all created projects with:
   - `id`, `title`, `description`, `prompt`
   - `graph_data` (JSONB with nodes and edges)
   - `tech_stack` (array)
   - `status` ("draft" or "ready")
   - `created_at`, `updated_at`

### Check Nodes and Edges Tables

**Note:** In the current implementation, graph data is stored in the `projects.graph_data` JSONB field, not in separate `nodes` and `edges` tables. The tables exist for future expansion.

## 4. Performance Testing

### Test Auto-Save Performance

1. Create a project with 20+ nodes
2. Move multiple nodes rapidly
3. **Expected:**
   - UI remains responsive
   - Auto-save triggers after 30 seconds of last change
   - No multiple simultaneous save requests

### Test Concurrent Users (Optional)

1. Open the app in 2+ browser windows
2. Create projects in each window
3. **Expected:**
   - Each window operates independently
   - Projects list updates independently
   - No conflicts or race conditions

## 5. Integration Test Checklist

- [ ] Backend health check returns 200 OK
- [ ] Can create project via API
- [ ] Can generate project with AI mock
- [ ] Can list all projects
- [ ] Can get specific project by ID
- [ ] Can update project
- [ ] Can delete project
- [ ] Can auto-save graph data
- [ ] Frontend loads without errors
- [ ] Can open "New Project" dialog
- [ ] Can submit prompt and see loading state
- [ ] Canvas updates with generated nodes
- [ ] Can interact with canvas (drag, zoom, pan)
- [ ] Nodes have hover animation
- [ ] Auto-save works after 30 seconds
- [ ] Can open project list dialog
- [ ] Can switch between projects
- [ ] Can delete project from list
- [ ] Can regenerate graph
- [ ] Error handling shows crying face toast
- [ ] Authentication flow works (optional)
- [ ] Data persists in Supabase
- [ ] Browser console has no errors

## 6. Common Issues & Solutions

### "Failed to generate project"
- **Cause:** Backend not running or wrong API URL
- **Solution:** Check backend is running, verify `VITE_API_URL` in frontend `.env`

### "Auto-save not triggering"
- **Cause:** No changes made or < 30 seconds elapsed
- **Solution:** Wait full 30 seconds after making changes, check browser console for logs

### "Nodes not appearing on canvas"
- **Cause:** Mock data returns empty arrays
- **Solution:** Check backend logs, verify AI client returns mock data

### "Authentication not working"
- **Cause:** Incorrect Supabase keys or auth not enabled
- **Solution:** Verify `VITE_SUPABASE_URL` and `VITE_SUPABASE_ANON_KEY`, enable Email auth in Supabase dashboard

## 7. Next Steps

✅ **All tests passed?** You're ready to:
1. Deploy to production (see `SETUP_GUIDE.md` section 9)
2. Integrate real OpenAI API
3. Add Context7 MCP integration
4. Implement additional features

❌ **Tests failing?** Check:
1. All environment variables are set correctly
2. Supabase migration was applied successfully
3. Backend and frontend are both running
4. Browser console and backend logs for errors

## 🎉 Congratulations!

You've successfully tested the complete Aether stack. The agentic project architect is ready for development and deployment!
