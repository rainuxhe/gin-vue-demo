import api from './index'
import type { LoginRequest, RegisterRequest, User } from '@/types'

export const userApi = {
  login(data: LoginRequest): Promise<{ token: string; user: User }> {
    return api.post('/auth/login', data)
  },

  getCurrentUser(): Promise<User> {
    return api.get('/users/me')
  },

  updateCurrentUser(data: Partial<User>): Promise<User> {
    return api.put('/users/me', data)
  },

  changePassword(data: { old_password: string; new_password: string }): Promise<void> {
    return api.put('/users/me/password', data)
  },

  listUsers(params: { page?: number; page_size?: number }): Promise<{ total: number; list: User[] }> {
    return api.get('/admin/users', { params })
  },

  listGroupUsers(params: { page?: number; page_size?: number }): Promise<{ total: number; list: User[] }> {
    return api.get('/group-admin/users', { params })
  },

  getUser(id: number): Promise<User> {
    return api.get(`/admin/users/${id}`)
  },

  getGroupUser(id: number): Promise<User> {
    return api.get(`/group-admin/users/${id}`)
  },

  // 添加管理员创建用户方法
  createUser(data: RegisterRequest): Promise<User> {
    return api.post('/admin/users', data)
  },

  // 添加组管理员创建用户方法
  createGroupUser(data: RegisterRequest): Promise<User> {
    return api.post('/group-admin/users', data)
  },

  updateUser(id: number, data: Partial<User>): Promise<User> {
    return api.put(`/admin/users/${id}`, data)
  },

  updateGroupUser(id: number, data: Partial<User>): Promise<User> {
    return api.put(`/group-admin/users/${id}`, data)
  },

  deleteUser(id: number): Promise<void> {
    return api.delete(`/admin/users/${id}`)
  },

  deleteGroupUser(id: number): Promise<void> {
    return api.delete(`/group-admin/users/${id}`)
  },
}
