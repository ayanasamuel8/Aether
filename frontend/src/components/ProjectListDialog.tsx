import { motion, AnimatePresence } from 'framer-motion'
import * as Dialog from '@radix-ui/react-dialog'
import { X, Trash2, FileText, Calendar } from 'lucide-react'
import { Project } from '../lib/api'

interface ProjectListDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  projects: Project[]
  currentProject: Project | null
  onSelect: (project: Project) => void
  onDelete: (projectId: string) => void
}

export default function ProjectListDialog({
  open,
  onOpenChange,
  projects,
  currentProject,
  onSelect,
  onDelete,
}: ProjectListDialogProps) {
  const formatDate = (dateString: string) => {
    const date = new Date(dateString)
    return date.toLocaleDateString('en-US', {
      month: 'short',
      day: 'numeric',
      year: 'numeric',
    })
  }

  return (
    <Dialog.Root open={open} onOpenChange={onOpenChange}>
      <Dialog.Portal>
        <AnimatePresence>
          {open && (
            <>
              <Dialog.Overlay asChild>
                <motion.div
                  className="fixed inset-0 bg-black/60 backdrop-blur-sm z-50"
                  initial={{ opacity: 0 }}
                  animate={{ opacity: 1 }}
                  exit={{ opacity: 0 }}
                />
              </Dialog.Overlay>

              <Dialog.Content asChild>
                <motion.div
                  className="fixed top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 glass rounded-2xl p-6 w-full max-w-2xl max-h-[80vh] overflow-y-auto z-50"
                  initial={{ scale: 0.9, opacity: 0 }}
                  animate={{ scale: 1, opacity: 1 }}
                  exit={{ scale: 0.9, opacity: 0 }}
                  transition={{ type: 'spring', stiffness: 300, damping: 30 }}
                >
                  <div className="flex items-center justify-between mb-6">
                    <Dialog.Title className="text-xl font-bold">
                      My Projects
                    </Dialog.Title>
                    <Dialog.Close asChild>
                      <button className="glass-hover p-2 rounded-lg">
                        <X className="w-4 h-4" />
                      </button>
                    </Dialog.Close>
                  </div>

                  {projects.length === 0 ? (
                    <div className="text-center py-12 text-gray-400">
                      <FileText className="w-12 h-12 mx-auto mb-3 opacity-50" />
                      <p>No projects yet</p>
                      <p className="text-sm mt-2">
                        Click "New Project" to get started
                      </p>
                    </div>
                  ) : (
                    <div className="space-y-3">
                      {projects.map((project) => (
                        <motion.div
                          key={project.id}
                          className={`glass glass-hover p-4 rounded-lg cursor-pointer ${
                            currentProject?.id === project.id
                              ? 'ring-2 ring-purple-500'
                              : ''
                          }`}
                          onClick={() => onSelect(project)}
                          whileHover={{ scale: 1.02 }}
                          whileTap={{ scale: 0.98 }}
                        >
                          <div className="flex items-start justify-between">
                            <div className="flex-1">
                              <h3 className="font-semibold mb-1">
                                {project.name}
                              </h3>
                              {project.description && (
                                <p className="text-sm text-gray-400 mb-2">
                                  {project.description}
                                </p>
                              )}
                              <div className="flex items-center gap-4 text-xs text-gray-500">
                                <div className="flex items-center gap-1">
                                  <Calendar className="w-3 h-3" />
                                  {formatDate(project.created_at)}
                                </div>
                                {project.tech_stack && (
                                  <div className="flex items-center gap-1">
                                    <span>
                                      {project.tech_stack.slice(0, 3).join(', ')}
                                    </span>
                                    {project.tech_stack.length > 3 && (
                                      <span>+{project.tech_stack.length - 3}</span>
                                    )}
                                  </div>
                                )}
                              </div>
                            </div>
                            <button
                              onClick={(e) => {
                                e.stopPropagation()
                                onDelete(project.id)
                              }}
                              className="glass-hover p-2 rounded-lg text-red-400 hover:text-red-300"
                              title="Delete project"
                            >
                              <Trash2 className="w-4 h-4" />
                            </button>
                          </div>
                        </motion.div>
                      ))}
                    </div>
                  )}
                </motion.div>
              </Dialog.Content>
            </>
          )}
        </AnimatePresence>
      </Dialog.Portal>
    </Dialog.Root>
  )
}
