# Aether Frontend

High-end React + Vite frontend for the Aether project architect platform.

## Features

- **Dark Mode Glassmorphism** - Beautiful glass-morphic UI components
- **React Flow** - Interactive node-based project visualization
- **Framer Motion** - Smooth animations and parallax effects
- **Custom Toaster** - Animated success/error notifications with SVG faces
- **Radix UI** - Accessible dialog and dropdown components
- **Tailwind CSS** - Utility-first styling with custom theme

## Tech Stack

- React 18
- TypeScript
- Vite
- Tailwind CSS
- Framer Motion
- React Flow
- Radix UI
- React Hot Toast
- Lucide React (icons)

## Setup

### 1. Install Dependencies

```bash
cd frontend
npm install
```

### 2. Configure Environment

Create a `.env` file:

```env
VITE_SUPABASE_URL=https://your-project.supabase.co
VITE_SUPABASE_ANON_KEY=your-anon-key-here
VITE_API_URL=http://localhost:8080
```

### 3. Run Development Server

```bash
npm run dev
```

The app will be available at `http://localhost:5173`

## Project Structure

```
src/
├── components/
│   ├── Dashboard.tsx           # Main dashboard component
│   ├── ProjectCanvas.tsx       # React Flow canvas
│   ├── ParallaxBackground.tsx  # Animated grid background
│   ├── NewProjectDialog.tsx    # Radix UI modal
│   └── nodes/
│       └── GlassNode.tsx       # Custom glass node component
├── lib/
│   └── supabase.ts            # Supabase client
├── utils/
│   └── toast.tsx              # Custom toast with SVG faces
├── App.tsx
├── main.tsx
└── index.css
```

## Key Components

### ParallaxBackground
Animated grid background with subtle mouse-follow parallax effect.

### GlassNode
Custom React Flow node with:
- Glassmorphism styling
- Floating hover animation (Framer Motion)
- Icon support (Lucide React)

### NewProjectDialog
Radix UI Dialog with:
- Scale-in spring animation
- Backdrop blur
- Form validation

### Custom Toaster
Three states:
- **Success**: Happy face SVG with scale-up animation
- **Error**: Crying face SVG with 15° shake keyframe
- **Loading**: Spinning circle

## Styling

Tailwind configuration includes:
- Custom glass colors (`glass-bg`, `glass-border`, `glass-hover`)
- Grid pattern background
- Float, shake, and scale-in animations
- Dark mode by default

## API Integration

The frontend proxies API requests to the Go backend:

```typescript
// Vite proxy configuration
'/api': {
  target: 'http://localhost:8080',
  changeOrigin: true,
}
```

Example API call:

```typescript
const response = await fetch('/api/projects/generate', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ prompt }),
})
```

## Development

### Build for Production

```bash
npm run build
```

### Preview Production Build

```bash
npm run preview
```

### Linting

```bash
npm run lint
```

## Animation Specifications

### Modal (NewProjectDialog)
- **Entrance**: Scale from 0.9 to 1.0 with spring physics
- **Backdrop**: Fade in with blur effect
- **Exit**: Reverse scale animation

### Nodes (GlassNode)
- **Hover**: Float up 5px with scale to 1.05
- **Idle**: Continuous float animation (3s loop)

### Toaster
- **Success**: Happy face scales in
- **Error**: Crying face shakes ±15° for 0.5s
- **Toast container**: Slide in from top with fade

### Background (ParallaxBackground)
- **Mouse move**: Subtle parallax (max 20px movement)
- **Spring physics**: Damping 25, Stiffness 150

## No window.alert()

All user notifications use the custom toaster or Radix UI modals. Native `alert()` is never used.

## Next Steps

- [ ] Implement authentication UI
- [ ] Add auto-save indicator
- [ ] Build project settings panel
- [ ] Add drag-and-drop file upload
- [ ] Implement real-time collaboration
