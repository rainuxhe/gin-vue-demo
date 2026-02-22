import api from './index'
import type { LoginRequest, LoginResponse, RegisterRequest, User } from '@/types'

export const userApi = {
  login(data: LoginRequest): Promise<LoginResponse> {
    return api.post('/auth/login', data).then((res) => res.data)
  },

  register(data: RegisterRequest): Promise<User> {
    return api.post('/auth/register', data).then((res) => res.data)
  },

  getCurrentUser(): Promise<User> {
    return api.get('/users/me').then((res) => res.data)
  },

  updateCurrentUser(data: Partial<User>): Promise<User> {
    return api.put('/users/me', data).then((res) => res.data)
  },

  changePassword(data: { old_password: string; new_password: string }): Promise<void> {
    return api.put('/users/me/password', data).then((res) => res.data)
  },

  listUsers(params: { page?: number; page_size?: number }): Promise<{ total: number; list: User[] }> {
    return api.get('/admin/users', { params }).then((res) => res.data)
  },

  getUser(id: number): Promise<User> {
    return api.get(`/admin/users/${id}`).then((res) => res.data)
  },

  updateUser(id: number, data: Partial<User>): Promise<void> {
    return api.put(`/admin/users/${id}`, data).then((res) => res.data)
  },

  deleteUser(id: number): Promise<void> {
    return api.delete(`/admin/users/${id}`).then((res) => res.data)
  },
}
