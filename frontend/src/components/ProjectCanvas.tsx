import { useCallback, useEffect, useRef } from 'react'
import ReactFlow, {
  Background,
  Controls,
  MiniMap,
  Node,
  Edge,
  useNodesState,
  useEdgesState,
  addEdge,
  Connection,
  BackgroundVariant,
} from 'reactflow'
import 'reactflow/dist/style.css'
import GlassNode from './nodes/GlassNode'
import { Project, api } from '../lib/api'

const nodeTypes = {
  glass: GlassNode,
  glassNode: GlassNode,
}

interface ProjectCanvasProps {
  project: Project | null
  onGraphUpdate?: (graphData: { nodes: any[]; edges: any[] }) => void
}

export default function ProjectCanvas({ project, onGraphUpdate }: ProjectCanvasProps) {
  const [nodes, setNodes, onNodesChange] = useNodesState<Node>([])
  const [edges, setEdges, onEdgesChange] = useEdgesState<Edge>([])
  const autoSaveTimerRef = useRef<NodeJS.Timeout | null>(null)
  const lastSavedRef = useRef<string>('')

  // Load project graph data when project changes
  useEffect(() => {
    if (project?.graph_data) {
      const { nodes: projectNodes, edges: projectEdges } = project.graph_data

      // Convert to ReactFlow format
      const reactFlowNodes: Node[] = projectNodes.map((node) => ({
        id: node.id,
        type: node.type === 'default' ? 'glassNode' : node.type,
        position: node.position,
        data: node.data,
      }))

      const reactFlowEdges: Edge[] = projectEdges.map((edge) => ({
        id: edge.id,
        source: edge.source,
        target: edge.target,
        type: edge.type || 'default',
      }))

      setNodes(reactFlowNodes)
      setEdges(reactFlowEdges)
      lastSavedRef.current = JSON.stringify({ nodes: reactFlowNodes, edges: reactFlowEdges })
    } else {
      // Clear canvas if no project
      setNodes([])
      setEdges([])
      lastSavedRef.current = ''
    }
  }, [project?.id]) // Only re-run when project ID changes

  // Auto-save mechanism (30 seconds)
  useEffect(() => {
    if (!project || nodes.length === 0) return

    // Clear existing timer
    if (autoSaveTimerRef.current) {
      clearTimeout(autoSaveTimerRef.current)
    }

    // Create graph data snapshot
    const graphData = {
      nodes: nodes.map((node) => ({
        id: node.id,
        type: node.type,
        position: node.position,
        data: node.data,
      })),
      edges: edges.map((edge) => ({
        id: edge.id,
        source: edge.source,
        target: edge.target,
        type: edge.type,
      })),
    }

    const currentSnapshot = JSON.stringify(graphData)

    // Only save if data has changed
    if (currentSnapshot !== lastSavedRef.current) {
      autoSaveTimerRef.current = setTimeout(async () => {
        try {
          await api.autoSaveGraph(project.id, graphData)
          lastSavedRef.current = currentSnapshot
          console.log('✅ Auto-saved graph at', new Date().toLocaleTimeString())
          
          // Notify parent component
          onGraphUpdate?.(graphData)
        } catch (error) {
          console.error('❌ Auto-save failed:', error)
        }
      }, 30000) // 30 seconds
    }

    return () => {
      if (autoSaveTimerRef.current) {
        clearTimeout(autoSaveTimerRef.current)
      }
    }
  }, [nodes, edges, project])

  const onConnect = useCallback(
    (params: Connection) => setEdges((eds) => addEdge(params, eds)),
    [setEdges]
  )

  return (
    <div className="w-full h-full">
      <ReactFlow
        nodes={nodes}
        edges={edges}
        onNodesChange={onNodesChange}
        onEdgesChange={onEdgesChange}
        onConnect={onConnect}
        nodeTypes={nodeTypes}
        fitView
        className="bg-transparent"
      >
        <Background
          variant={BackgroundVariant.Dots}
          gap={40}
          size={1}
          color="rgba(255, 255, 255, 0.1)"
        />
        <Controls className="glass border border-glass-border" />
        <MiniMap
          className="glass border border-glass-border"
          nodeColor={(node) => {
            switch (node.type) {
              case 'start':
                return '#10b981'
              case 'feature':
                return '#8b5cf6'
              case 'database':
                return '#3b82f6'
              case 'deployment':
                return '#f59e0b'
              default:
                return '#6b7280'
            }
          }}
        />
      </ReactFlow>
    </div>
  )
}
