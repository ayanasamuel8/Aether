import { motion, useMotionValue, useSpring } from 'framer-motion'
import { useEffect } from 'react'

export default function ParallaxBackground() {
  const mouseX = useMotionValue(0)
  const mouseY = useMotionValue(0)

  const springConfig = { damping: 25, stiffness: 150 }
  const x = useSpring(mouseX, springConfig)
  const y = useSpring(mouseY, springConfig)

  useEffect(() => {
    const handleMouseMove = (e: MouseEvent) => {
      const { clientX, clientY } = e
      const { innerWidth, innerHeight } = window

      // Normalize to -1 to 1 range
      const xPercent = (clientX / innerWidth - 0.5) * 2
      const yPercent = (clientY / innerHeight - 0.5) * 2

      // Apply subtle parallax effect (max 20px movement)
      mouseX.set(xPercent * 20)
      mouseY.set(yPercent * 20)
    }

    window.addEventListener('mousemove', handleMouseMove)
    return () => window.removeEventListener('mousemove', handleMouseMove)
  }, [mouseX, mouseY])

  return (
    <motion.div
      className="absolute inset-0 grid-bg"
      style={{
        x,
        y,
      }}
    >
      {/* Gradient overlays for depth */}
      <div className="absolute inset-0 bg-gradient-to-br from-blue-900/20 via-purple-900/10 to-pink-900/20" />
      <div className="absolute inset-0 bg-gradient-to-tl from-indigo-900/10 via-transparent to-transparent" />
    </motion.div>
  )
}
