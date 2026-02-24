import axios, { AxiosResponse } from 'axios'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/stores/user'

// 创建axios实例
const api = axios.create({
  baseURL: '/api',
  timeout: 10000,
})

// 请求拦截器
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

// 响应拦截器
api.interceptors.response.use(
  (response: AxiosResponse<{ code: number; message: string; data: any }>) => {
    // 统一处理响应数据
    const { code, message, data } = response.data
    
    if (code === 200) {
      return data
    } else {
      // 抛出错误信息
      const error = new Error(message || '请求失败')
      ;(error as any).code = code
      throw error
    }
  },
  (error) => {
    // 处理网络错误或HTTP状态码错误
    if (error.response) {
      const { status, data } = error.response
      if (status === 401) {
        // 未授权，跳转到登录页
        const userStore = useUserStore()
        userStore.logout()
        ElMessage.error('登录已过期，请重新登录')
        window.location.href = '/login'
      } else if (data && data.message) {
        // 使用后端返回的错误消息
        const err = new Error(data.message)
        ;(err as any).code = status
        throw err
      }
    }
    return Promise.reject(error)
  }
)

export default api