import { useState, useEffect } from 'react'
import { Play, Sparkles, List, RefreshCw, LogOut, User as UserIcon } from 'lucide-react'
import ProjectCanvas from './ProjectCanvas'
import NewProjectDialog from './NewProjectDialog'
import ProjectListDialog from './ProjectListDialog'
import { showToast } from '../utils/toast'
import { api, Project } from '../lib/api'
import { supabase } from '../lib/supabase'
import toast from 'react-hot-toast'
import { User } from '@supabase/supabase-js'

interface DashboardProps {
  user: User | null
  onShowAuth: () => void
}

export default function Dashboard({ user, onShowAuth }: DashboardProps) {
  const [isDialogOpen, setIsDialogOpen] = useState(false)
  const [isProjectListOpen, setIsProjectListOpen] = useState(false)
  const [currentProject, setCurrentProject] = useState<Project | null>(null)
  const [projects, setProjects] = useState<Project[]>([])

  // Load projects on mount
  useEffect(() => {
    loadProjects()
  }, [])

  const loadProjects = async () => {
    const response = await api.listProjects()
    if (response.success && response.data) {
      // Backend returns { projects: [...] }
      const projectsList = response.data.projects || []
      setProjects(projectsList)
      // Load most recent project
      if (projectsList.length > 0 && !currentProject) {
        setCurrentProject(projectsList[0])
      }
    }
  }

  const handleCreateProject = async (prompt: string) => {
    const toastId = toast.loading('Generating project architecture...')
    
    try {
      // Generate project
      const response = await api.generateProject(prompt)

      if (!response.success || !response.data) {
        throw new Error(response.error || 'Failed to generate project')
      }

      const project = response.data
      
      // Update state
      setCurrentProject(project)
      setProjects((prev) => [project, ...prev])
      
      toast.dismiss(toastId)
      showToast.success('Project generated successfully!')
      setIsDialogOpen(false)

      // Poll for graph data (since generation is async)
      pollForGraphData(project.id)
    } catch (error) {
      toast.dismiss(toastId)
      showToast.error(error instanceof Error ? error.message : 'Failed to generate project')
      console.error(error)
    }
  }

  const pollForGraphData = async (projectId: string) => {
    let attempts = 0
    const maxAttempts = 20
    const interval = 2000 // 2 seconds

    const poll = setInterval(async () => {
      attempts++
      
      const response = await api.getProject(projectId)
      if (response.success && response.data?.graph_data) {
        clearInterval(poll)
        setCurrentProject(response.data)
        showToast.success('Project architecture ready!')
      }

      if (attempts >= maxAttempts) {
        clearInterval(poll)
      }
    }, interval)
  }

  const handleSelectProject = (project: Project) => {
    setCurrentProject(project)
    setIsProjectListOpen(false)
  }

  const handleDeleteProject = async (projectId: string) => {
    try {
      const response = await api.deleteProject(projectId)
      if (response.success) {
        setProjects((prev) => prev.filter((p) => p.id !== projectId))
        if (currentProject?.id === projectId) {
          setCurrentProject(projects.length > 1 ? projects[0] : null)
        }
        showToast.success('Project deleted')
      }
    } catch (error) {
      showToast.error('Failed to delete project')
    }
  }

  const handleRefresh = async () => {
    if (currentProject) {
      const toastId = toast.loading('Regenerating...')
      try {
        const response = await api.regenerateGraph(currentProject.id)
        if (response.success && response.data) {
          setCurrentProject({
            ...currentProject,
            graph_data: response.data,
          })
          toast.dismiss(toastId)
          showToast.success('Graph regenerated!')
        }
      } catch (error) {
        toast.dismiss(toastId)
        showToast.error('Failed to regenerate')
      }
    }
  }

  const handleSignOut = async () => {
    await supabase.auth.signOut()
    showToast.success('Signed out successfully')
  }

  return (
    <div className="relative z-10 w-full h-full flex flex-col">
      {/* Header */}
      <header className="glass border-b border-glass-border px-6 py-4">
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-3">
            <Sparkles className="w-6 h-6 text-purple-400" />
            <h1 className="text-2xl font-bold bg-gradient-to-r from-purple-400 to-pink-400 bg-clip-text text-transparent">
              Aether
            </h1>
            {currentProject && (
              <span className="text-sm text-gray-400 ml-4">
                {currentProject.name}
              </span>
            )}
          </div>

          <div className="flex items-center gap-3">
            {user ? (
              <>
                <div className="flex items-center gap-2 glass px-3 py-2 rounded-lg">
                  <UserIcon className="w-4 h-4" />
                  <span className="text-sm">{user.email}</span>
                </div>
                <button
                  onClick={handleSignOut}
                  className="glass glass-hover px-3 py-2 rounded-lg"
                  title="Sign out"
                >
                  <LogOut className="w-4 h-4" />
                </button>
              </>
            ) : (
              <button
                onClick={onShowAuth}
                className="glass glass-hover px-4 py-2 rounded-lg"
              >
                Sign In
              </button>
            )}
            {currentProject && (
              <button
                onClick={handleRefresh}
                className="glass glass-hover px-3 py-2 rounded-lg"
                title="Regenerate graph"
              >
                <RefreshCw className="w-4 h-4" />
              </button>
            )}
            <button
              onClick={() => setIsProjectListOpen(true)}
              className="glass glass-hover px-3 py-2 rounded-lg"
              title="My projects"
            >
              <List className="w-4 h-4" />
            </button>
            <button
              onClick={() => setIsDialogOpen(true)}
              className="glass glass-hover px-4 py-2 rounded-lg flex items-center gap-2 font-medium"
            >
              <Play className="w-4 h-4" />
              New Project
            </button>
          </div>
        </div>
      </header>

      {/* Canvas */}
      <div className="flex-1">
        <ProjectCanvas
          project={currentProject}
          onGraphUpdate={(graphData) => {
            if (currentProject) {
              setCurrentProject({ ...currentProject, graph_data: graphData })
            }
          }}
        />
      </div>

      {/* New Project Dialog */}
      <NewProjectDialog
        open={isDialogOpen}
        onOpenChange={setIsDialogOpen}
        onSubmit={handleCreateProject}
      />

      {/* Project List Dialog */}
      <ProjectListDialog
        open={isProjectListOpen}
        onOpenChange={setIsProjectListOpen}
        projects={projects}
        currentProject={currentProject}
        onSelect={handleSelectProject}
        onDelete={handleDeleteProject}
      />
    </div>
  )
}
