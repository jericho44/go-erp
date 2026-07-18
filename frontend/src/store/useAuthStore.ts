import { create } from 'zustand'
import { persist, createJSONStorage } from 'zustand/middleware'

// Synchronize 'auth-token' on application load (prevents empty headers on reload)
try {
  const stored = localStorage.getItem('auth-storage')
  if (stored) {
    const parsed = JSON.parse(stored)
    const token = parsed.state?.token
    if (token) {
      localStorage.setItem('auth-token', token)
    }
  }
} catch (e) {}

interface User {
  id: string
  name: string
  email: string
  avatar?: string
}

interface AuthState {
  user: User | null
  token: string | null
  isAuthenticated: boolean
  setAuth: (user: User, token: string) => void
  logout: () => void
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      user: null,
      token: null,
      isAuthenticated: false,
      setAuth: (user, token) => {
        localStorage.setItem('auth-token', token)
        set({ user, token, isAuthenticated: true })
      },
      logout: () => {
        localStorage.removeItem('auth-token')
        set({ user: null, token: null, isAuthenticated: false })
      },
    }),
    {
      name: 'auth-storage',
      storage: createJSONStorage(() => localStorage),
    }
  )
)
