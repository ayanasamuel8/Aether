import { motion } from 'framer-motion'
import { Handle, Position } from 'reactflow'
import { Server, Layout, Database, Cloud, Play } from 'lucide-react'

interface GlassNodeProps {
  data: {
    label: string
    description?: string
    icon?: string
  }
}

const iconMap: Record<string, React.ReactNode> = {
  server: <Server className="w-5 h-5" />,
  layout: <Layout className="w-5 h-5" />,
  database: <Database className="w-5 h-5" />,
  cloud: <Cloud className="w-5 h-5" />,
  play: <Play className="w-5 h-5" />,
}

export default function GlassNode({ data }: GlassNodeProps) {
  return (
    <motion.div
      className="glass px-4 py-3 rounded-xl min-w-[200px] cursor-pointer"
      whileHover={{
        y: -5,
        scale: 1.05,
        transition: { type: 'spring', stiffness: 300, damping: 20 },
      }}
      animate={{
        y: [0, -5, 0],
      }}
      transition={{
        duration: 3,
        repeat: Infinity,
        ease: 'easeInOut',
      }}
    >
      <Handle type="target" position={Position.Top} className="w-3 h-3 !bg-purple-500" />

      <div className="flex items-center gap-3">
        {data.icon && (
          <div className="text-purple-400">
            {iconMap[data.icon] || <Play className="w-5 h-5" />}
          </div>
        )}
        <div>
          <div className="font-semibold text-sm">{data.label}</div>
          {data.description && (
            <div className="text-xs text-gray-400 mt-1">{data.description}</div>
          )}
        </div>
      </div>

      <Handle type="source" position={Position.Bottom} className="w-3 h-3 !bg-purple-500" />
    </motion.div>
  )
}
