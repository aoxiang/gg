import axios from 'axios'
import { ElMessage } from 'element-plus'
import router from '../router'

const api = axios.create({
  baseURL: '/api',
  timeout: 10000,
})

// Request interceptor
api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// Response interceptor
api.interceptors.response.use(
  (response) => {
    // 如果是blob响应，直接返回，不进行JSON处理
    if (response.config.responseType === 'blob') {
      // 确保响应头可访问（某些浏览器可能需要特殊处理）
      return response
    }
    return response
  },
  (error) => {
    if (error.response?.status === 401) {
      // 检查当前路径，如果已经在登录页就不显示错误提示
      const currentPath = router.currentRoute.value.path
      const isAuthPage = currentPath === '/login' || currentPath === '/register' || currentPath === '/admin/login'
      
      localStorage.removeItem('token')
      
      if (!isAuthPage) {
        ElMessage.error('登录已过期，请重新登录')
        // 管理员路由跳转到管理员登录页
        if (currentPath.startsWith('/admin')) {
          router.push('/admin/login')
        } else {
          router.push('/login')
        }
      }
    } else if (error.response?.status === 403) {
      ElMessage.error('访问被拒绝，请检查CORS配置')
      console.error('CORS Error:', error.response)
    } else if (error.response?.data?.error) {
      // 显示服务器返回的具体错误信息
      ElMessage.error(error.response.data.error)
    } else {
      ElMessage.error(error.message || '请求失败')
    }
    return Promise.reject(error)
  }
)

export default api

