import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import api from '../api'

export interface User {
  id: number
  username: string
  role: string
  level_id: number
  avatar?: string
  created_at: string
  level?: {
    id: number
    name: string
    level: number
    upload_points: number
    approval_points: number
  }
}

export const useUserStore = defineStore('user', () => {
  const user = ref<User | null>(null)
  const token = ref<string | null>(localStorage.getItem('token'))

  const isAuthenticated = computed(() => !!token.value)
  const isAdmin = computed(() => user.value?.role === 'admin' || user.value?.role === 'super_admin')
  const isSuperAdmin = computed(() => user.value?.role === 'super_admin')

  async function login(username: string, password: string) {
    const response = await api.post('/login', { username, password })
    token.value = response.data.token
    user.value = response.data.user
    localStorage.setItem('token', token.value)
    return response.data
  }

  async function register(username: string, password: string) {
    const response = await api.post('/register', { username, password })
    token.value = response.data.token
    user.value = response.data.user
    localStorage.setItem('token', token.value)
    return response.data
  }

  async function fetchProfile() {
    try {
      const response = await api.get('/profile')
      user.value = response.data
      return response.data
    } catch (error) {
      console.error('Failed to fetch profile:', error)
      // 如果获取失败，清除本地token（不调用logout避免重复清理）
      user.value = null
      token.value = null
      localStorage.removeItem('token')
      throw error
    }
  }

  function logout() {
    user.value = null
    token.value = null
    localStorage.removeItem('token')
  }

  return {
    user,
    token,
    isAuthenticated,
    isAdmin,
    isSuperAdmin,
    login,
    register,
    fetchProfile,
    logout,
  }
})

