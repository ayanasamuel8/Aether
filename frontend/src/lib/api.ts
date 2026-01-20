// API client for backend communication

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080'

export interface Project {
  id: string
  user_id: string
  name: string
  description?: string
  prompt: string
  graph_data?: {
    nodes: Node[]
    edges: Edge[]
  }
  tech_stack?: string[]
  created_at: string
  updated_at: string
}

export interface Node {
  id: string
  type: string
  position: { x: number; y: number }
  data: {
    label: string
    description?: string
    icon?: string
  }
}

export interface Edge {
  id: string
  source: string
  target: string
  type?: string
}

export interface CreateProjectRequest {
  user_id: string
  name: string
  description?: string
  prompt: string
  tech_stack?: string[]
}

export interface GenerateProjectRequest {
  prompt: string
}

export interface ApiResponse<T> {
  success: boolean
  data?: T
  error?: string
}

class ApiClient {
  private baseURL: string
  private token: string | null = null

  constructor(baseURL: string) {
    this.baseURL = baseURL
  }

  setToken(token: string) {
    this.token = token
  }

  clearToken() {
    this.token = null
  }

  private async request<T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<ApiResponse<T>> {
    const headers: HeadersInit = {
      'Content-Type': 'application/json',
      ...options.headers,
    }

    if (this.token) {
      headers['Authorization'] = `Bearer ${this.token}`
    }

    try {
      const response = await fetch(`${this.baseURL}${endpoint}`, {
        ...options,
        headers,
      })

      const data = await response.json()

      if (!response.ok) {
        return {
          success: false,
          error: data.error || `HTTP ${response.status}: ${response.statusText}`,
        }
      }

      return data
    } catch (error) {
      return {
        success: false,
        error: error instanceof Error ? error.message : 'Network error',
      }
    }
  }

  // Project API methods

  async createProject(project: CreateProjectRequest): Promise<ApiResponse<Project>> {
    return this.request<Project>('/api/projects', {
      method: 'POST',
      body: JSON.stringify(project),
    })
  }

  async generateProject(prompt: string): Promise<ApiResponse<Project>> {
    return this.request<Project>('/api/projects/generate', {
      method: 'POST',
      body: JSON.stringify({ prompt }),
    })
  }

  async getProject(id: string): Promise<ApiResponse<Project>> {
    return this.request<Project>(`/api/projects/${id}`, {
      method: 'GET',
    })
  }

  async listProjects(userId?: string): Promise<ApiResponse<{ projects: Project[] }>> {
    const query = userId ? `?user_id=${userId}` : ''
    return this.request<{ projects: Project[] }>(`/api/projects${query}`, {
      method: 'GET',
    })
  }

  async updateProject(
    id: string,
    updates: Partial<CreateProjectRequest>
  ): Promise<ApiResponse<Project>> {
    return this.request<Project>(`/api/projects/${id}`, {
      method: 'PUT',
      body: JSON.stringify(updates),
    })
  }

  async deleteProject(id: string): Promise<ApiResponse<{ message: string }>> {
    return this.request<{ message: string }>(`/api/projects/${id}`, {
      method: 'DELETE',
    })
  }

  async autoSaveGraph(
    id: string,
    graphData: { nodes: Node[]; edges: Edge[] }
  ): Promise<ApiResponse<{ message: string; saved_at: string }>> {
    return this.request<{ message: string; saved_at: string }>(
      `/api/projects/${id}/autosave`,
      {
        method: 'POST',
        body: JSON.stringify(graphData),
      }
    )
  }

  async regenerateGraph(
    id: string
  ): Promise<ApiResponse<{ nodes: Node[]; edges: Edge[] }>> {
    return this.request<{ nodes: Node[]; edges: Edge[] }>(
      `/api/projects/${id}/generate`,
      {
        method: 'POST',
      }
    )
  }

  // Health check
  async health(): Promise<ApiResponse<{ status: string; service: string }>> {
    return this.request<{ status: string; service: string }>('/health', {
      method: 'GET',
    })
  }
}

export const api = new ApiClient(API_URL)
