import { useState } from 'react'
import { motion, AnimatePresence } from 'framer-motion'
import * as Dialog from '@radix-ui/react-dialog'
import { X, Sparkles } from 'lucide-react'

interface NewProjectDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  onSubmit: (prompt: string) => void
}

export default function NewProjectDialog({ open, onOpenChange, onSubmit }: NewProjectDialogProps) {
  const [prompt, setPrompt] = useState('')

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    if (prompt.trim()) {
      onSubmit(prompt)
      setPrompt('')
    }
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
                  className="fixed top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 glass rounded-2xl p-6 w-full max-w-lg z-50"
                  initial={{ scale: 0.9, opacity: 0 }}
                  animate={{ scale: 1, opacity: 1 }}
                  exit={{ scale: 0.9, opacity: 0 }}
                  transition={{ type: 'spring', stiffness: 300, damping: 30 }}
                >
                  <div className="flex items-center justify-between mb-4">
                    <Dialog.Title className="text-xl font-bold flex items-center gap-2">
                      <Sparkles className="w-5 h-5 text-purple-400" />
                      Create New Project
                    </Dialog.Title>
                    <Dialog.Close asChild>
                      <button className="glass-hover p-2 rounded-lg">
                        <X className="w-4 h-4" />
                      </button>
                    </Dialog.Close>
                  </div>

                  <Dialog.Description className="text-gray-400 text-sm mb-6">
                    Describe your project and let Aether generate the architecture for you.
                  </Dialog.Description>

                  <form onSubmit={handleSubmit} className="space-y-4">
                    <div>
                      <label htmlFor="prompt" className="block text-sm font-medium mb-2">
                        Project Description
                      </label>
                      <textarea
                        id="prompt"
                        value={prompt}
                        onChange={(e) => setPrompt(e.target.value)}
                        placeholder="e.g., Build a real-time chat application with React and Go..."
                        className="w-full h-32 glass px-4 py-3 rounded-lg resize-none focus:outline-none focus:ring-2 focus:ring-purple-500"
                        autoFocus
                      />
                    </div>

                    <div className="flex justify-end gap-3">
                      <Dialog.Close asChild>
                        <button
                          type="button"
                          className="glass glass-hover px-4 py-2 rounded-lg font-medium"
                        >
                          Cancel
                        </button>
                      </Dialog.Close>
                      <button
                        type="submit"
                        disabled={!prompt.trim()}
                        className="bg-purple-600 hover:bg-purple-700 disabled:opacity-50 disabled:cursor-not-allowed px-4 py-2 rounded-lg font-medium transition-colors"
                      >
                        Generate
                      </button>
                    </div>
                  </form>
                </motion.div>
              </Dialog.Content>
            </>
          )}
        </AnimatePresence>
      </Dialog.Portal>
    </Dialog.Root>
  )
}
