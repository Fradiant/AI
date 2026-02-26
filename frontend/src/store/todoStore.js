import { defineStore } from 'pinia'
import { useAuthStore } from './authStore'

const API_BASE = '/api/todos'

function buildAuthHeaders() {
  const auth = useAuthStore()
  const headers = { 'Content-Type': 'application/json' }
  if (auth.token) {
    headers.Authorization = `Bearer ${auth.token}`
  }
  return headers
}

export const useTodoStore = defineStore('todo', {
  state: () => ({
    items: [],
    loading: false,
    error: null,
  }),
  getters: {
    completedCount(state) {
      return state.items.filter((t) => t.completed).length
    },
    pendingCount(state) {
      return state.items.filter((t) => !t.completed).length
    },
  },
  actions: {
    async fetchTodos() {
      this.loading = true
      this.error = null
      try {
        const res = await fetch(API_BASE, {
          headers: buildAuthHeaders(),
        })
        const data = await res.json()
        if (!res.ok || data.code !== 0) {
          if (res.status === 401 || data.code === 401) {
            throw new Error(data.message || '请先登录')
          }
          throw new Error(data.message || 'Failed to load todos')
        }
        this.items = data.data || []
      } catch (e) {
        this.error = e.message || String(e)
      } finally {
        this.loading = false
      }
    },
    async addTodo(title, plannedEndAt) {
      if (!title.trim()) return
      this.error = null
      try {
        const body = { title }
        if (plannedEndAt) {
          // plannedEndAt 为 ISO 字符串
          body.planned_end_at = plannedEndAt
        }
        const res = await fetch(API_BASE, {
          method: 'POST',
          headers: buildAuthHeaders(),
          body: JSON.stringify(body),
        })
        const data = await res.json().catch(() => ({}))
        if (!res.ok || data.code !== 0) {
          if (res.status === 401 || data.code === 401) {
            throw new Error(data.message || '请先登录')
          }
          throw new Error(data.message || 'Failed to create todo')
        }
        const created = data.data
        this.items.push(created)
      } catch (e) {
        this.error = e.message || String(e)
        throw e
      }
    },
    async toggleCompleted(todo) {
      this.error = null
      try {
        const body = {
          title: todo.title,
          completed: !todo.completed,
        }
        if (todo.planned_end_at) {
          body.planned_end_at = todo.planned_end_at
        }
        const res = await fetch(`${API_BASE}/${todo.id}`, {
          method: 'PUT',
          headers: buildAuthHeaders(),
          body: JSON.stringify(body),
        })
        const data = await res.json().catch(() => ({}))
        if (!res.ok || data.code !== 0) {
          if (res.status === 401 || data.code === 401) {
            throw new Error(data.message || '请先登录')
          }
          throw new Error(data.message || 'Failed to update todo')
        }
        const updated = data.data
        const idx = this.items.findIndex((t) => t.id === updated.id)
        if (idx !== -1) this.items[idx] = updated
      } catch (e) {
        this.error = e.message || String(e)
        throw e
      }
    },
    async removeTodo(id) {
      this.error = null
      try {
        const res = await fetch(`${API_BASE}/${id}`, {
          method: 'DELETE',
          headers: buildAuthHeaders(),
        })
        const data = await res.json().catch(() => ({}))
        if (!res.ok || data.code !== 0) {
          if (res.status === 401 || data.code === 401) {
            throw new Error(data.message || '请先登录')
          }
          throw new Error(data.message || 'Failed to delete todo')
        }
        this.items = this.items.filter((t) => t.id !== id)
      } catch (e) {
        this.error = e.message || String(e)
        throw e
      }
    },
  },
})

