import { defineStore } from 'pinia'
import client from '../api/client'

function loadStoredUser() {
  const raw = localStorage.getItem('tanacafe_user')
  return raw ? JSON.parse(raw) : null
}

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: localStorage.getItem('tanacafe_token') || null,
    user: loadStoredUser(),
  }),
  getters: {
    isLoggedIn: (state) => !!state.token,
    isAdmin: (state) => !!state.user?.is_admin,
    isGuest: (state) => state.user?.role === 'guest',
    displayName: (state) => state.user?.display_name || '',
  },
  actions: {
    persist(token, user) {
      this.token = token
      this.user = user
      localStorage.setItem('tanacafe_token', token)
      localStorage.setItem('tanacafe_user', JSON.stringify(user))
    },
    async login(email, password) {
      const { data } = await client.post('/auth/login', { email, password })
      this.persist(data.token, {
        role: data.role,
        display_name: data.display_name,
        is_admin: data.is_admin,
      })
    },
    async loginAsGuest() {
      const { data } = await client.post('/auth/guest')
      this.persist(data.token, {
        role: data.role,
        display_name: data.display_name,
        is_admin: data.is_admin,
      })
    },
    logout() {
      this.token = null
      this.user = null
      localStorage.removeItem('tanacafe_token')
      localStorage.removeItem('tanacafe_user')
    },
  },
})
