import { defineStore } from 'pinia'

const TOKEN_KEY = 'ai_demo_token'
const USER_KEY = 'ai_demo_user'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: localStorage.getItem(TOKEN_KEY) || '',
    user: (() => {
      const raw = localStorage.getItem(USER_KEY)
      if (!raw) return null
      try {
        return JSON.parse(raw)
      } catch {
        return null
      }
    })(),
    loading: false,
    error: null,
  }),
  getters: {
    isAuthenticated(state) {
      return !!state.token
    },
  },
  actions: {
    setAuth(token, user) {
      this.token = token
      this.user = user
      localStorage.setItem(TOKEN_KEY, token)
      localStorage.setItem(USER_KEY, JSON.stringify(user))
    },
    logout() {
      this.token = ''
      this.user = null
      localStorage.removeItem(TOKEN_KEY)
      localStorage.removeItem(USER_KEY)
    },
    async register(username, password) {
      this.loading = true
      this.error = null
      try {
        const res = await fetch('/api/auth/register', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ username, password }),
        })
        const data = await res.json()
        if (!res.ok || data.code !== 0) {
          throw new Error(data.message || '注册失败')
        }
        this.setAuth(data.data.token, data.data.user)
      } catch (e) {
        this.error = e.message || String(e)
        throw e
      } finally {
        this.loading = false
      }
    },
    async login(username, password) {
      this.loading = true
      this.error = null
      try {
        const res = await fetch('/api/auth/login', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ username, password }),
        })
        const data = await res.json()
        if (!res.ok || data.code !== 0) {
          throw new Error(data.message || '登录失败')
        }
        this.setAuth(data.data.token, data.data.user)
      } catch (e) {
        this.error = e.message || String(e)
        throw e
      } finally {
        this.loading = false
      }
    },
  },
})

