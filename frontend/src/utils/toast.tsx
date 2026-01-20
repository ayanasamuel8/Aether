import toast from 'react-hot-toast'
import { motion } from 'framer-motion'

// Happy Face SVG Component
const HappyFace = () => (
  <motion.svg
    width="24"
    height="24"
    viewBox="0 0 24 24"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
    initial={{ scale: 0 }}
    animate={{ scale: 1 }}
    transition={{ type: 'spring', stiffness: 300, damping: 15 }}
  >
    <circle cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="2" fill="none" className="text-green-400" />
    <circle cx="8" cy="10" r="1.5" fill="currentColor" className="text-green-400" />
    <circle cx="16" cy="10" r="1.5" fill="currentColor" className="text-green-400" />
    <path
      d="M7 14C7 14 9 16 12 16C15 16 17 14 17 14"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      className="text-green-400"
    />
  </motion.svg>
)

// Crying Face SVG Component with Shake Animation
const CryingFace = () => (
  <motion.svg
    width="24"
    height="24"
    viewBox="0 0 24 24"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
    className="text-red-400"
    animate={{
      rotate: [0, -15, 15, -15, 15, 0],
    }}
    transition={{
      duration: 0.5,
      ease: 'easeInOut',
    }}
  >
    <circle cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="2" fill="none" />
    <circle cx="8" cy="10" r="1.5" fill="currentColor" />
    <circle cx="16" cy="10" r="1.5" fill="currentColor" />
    <path
      d="M7 16C7 16 9 14 12 14C15 14 17 16 17 16"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
    />
    <path d="M7 9L6 7" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
    <path d="M17 9L18 7" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
  </motion.svg>
)

// Loading Spinner
const LoadingSpinner = () => (
  <motion.svg
    width="24"
    height="24"
    viewBox="0 0 24 24"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
    animate={{ rotate: 360 }}
    transition={{ duration: 1, repeat: Infinity, ease: 'linear' }}
  >
    <circle
      cx="12"
      cy="12"
      r="10"
      stroke="currentColor"
      strokeWidth="3"
      strokeLinecap="round"
      strokeDasharray="31.4 31.4"
      className="text-purple-400"
    />
  </motion.svg>
)

export const showToast = {
  success: (message: string) => {
    toast.custom((t) => (
      <motion.div
        className={`flex items-center gap-3 glass px-4 py-3 rounded-lg shadow-lg ${
          t.visible ? 'animate-scale-in' : 'opacity-0'
        }`}
        initial={{ opacity: 0, y: -20 }}
        animate={{ opacity: 1, y: 0 }}
        exit={{ opacity: 0, y: -20 }}
      >
        <HappyFace />
        <span className="font-medium">{message}</span>
      </motion.div>
    ))
  },

  error: (message: string) => {
    toast.custom((t) => (
      <motion.div
        className={`flex items-center gap-3 glass px-4 py-3 rounded-lg shadow-lg ${
          t.visible ? 'animate-scale-in' : 'opacity-0'
        }`}
        initial={{ opacity: 0, y: -20 }}
        animate={{ opacity: 1, y: 0 }}
        exit={{ opacity: 0, y: -20 }}
      >
        <CryingFace />
        <span className="font-medium">{message}</span>
      </motion.div>
    ))
  },

  loading: (message: string) => {
    return toast.custom((t) => (
      <motion.div
        className={`flex items-center gap-3 glass px-4 py-3 rounded-lg shadow-lg ${
          t.visible ? 'animate-scale-in' : 'opacity-0'
        }`}
        initial={{ opacity: 0, y: -20 }}
        animate={{ opacity: 1, y: 0 }}
        exit={{ opacity: 0, y: -20 }}
      >
        <LoadingSpinner />
        <span className="font-medium">{message}</span>
      </motion.div>
    ))
  },
}
