import { useEffect, useState } from 'react'
import { Toaster } from 'react-hot-toast'
import Dashboard from './components/Dashboard'
import ParallaxBackground from './components/ParallaxBackground'
import AuthDialog from './components/AuthDialog'
import { supabase } from './lib/supabase'
import { api } from './lib/api'
import type { User } from '@supabase/supabase-js'

function App() {
  const [user, setUser] = useState<User | null>(null)
  const [loading, setLoading] = useState(true)
  const [showAuth, setShowAuth] = useState(false)

  // Ensure dark mode is always applied
  useEffect(() => {
    document.documentElement.classList.add('dark')
  }, [])

  // Check for existing session
  useEffect(() => {
    supabase.auth.getSession().then(({ data: { session } }) => {
      setUser(session?.user ?? null)
      if (session?.access_token) {
        api.setToken(session.access_token)
      }
      setLoading(false)
      
      // Show auth dialog if no session (development: can skip)
      if (!session && import.meta.env.PROD) {
        setShowAuth(true)
      }
    })

    const {
      data: { subscription },
    } = supabase.auth.onAuthStateChange((_event, session) => {
      setUser(session?.user ?? null)
      if (session?.access_token) {
        api.setToken(session.access_token)
      } else {
        api.clearToken()
      }
    })

    return () => subscription.unsubscribe()
  }, [])

  if (loading) {
    return (
      <div className="w-full h-screen flex items-center justify-center bg-background">
        <div className="text-center">
          <div className="w-16 h-16 border-4 border-purple-500 border-t-transparent rounded-full animate-spin mx-auto mb-4" />
          <p className="text-gray-400">Loading Aether...</p>
        </div>
      </div>
    )
  }

  return (
    <div className="relative w-full h-screen overflow-hidden bg-background text-foreground">
      {/* Parallax Background */}
      <ParallaxBackground />

      {/* Main Dashboard */}
      <Dashboard user={user} onShowAuth={() => setShowAuth(true)} />

      {/* Auth Dialog */}
      <AuthDialog
        open={showAuth}
        onOpenChange={setShowAuth}
        onSuccess={() => setShowAuth(false)}
      />

      {/* Toast Notifications */}
      <Toaster
        position="top-right"
        toastOptions={{
          duration: 4000,
          style: {
            background: 'rgba(17, 25, 40, 0.95)',
            color: '#fff',
            border: '1px solid rgba(255, 255, 255, 0.125)',
            backdropFilter: 'blur(20px)',
            zIndex: 9999,
          },
        }}
        containerStyle={{
          zIndex: 9999,
        }}
      />
    </div>
  )
}

export default App
