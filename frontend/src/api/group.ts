import api from './index'
import type { UserGroup, CreateGroupRequest, UpdateGroupRequest } from '@/types'

export const groupApi = {
  list(): Promise<UserGroup[]> {
    return api.get('/admin/groups').then((res) => res.data)
  },

  create(data: CreateGroupRequest): Promise<UserGroup> {
    return api.post('/admin/groups', data).then((res) => res.data)
  },

  update(id: number, data: UpdateGroupRequest): Promise<UserGroup> {
    return api.put(`/admin/groups/${id}`, data).then((res) => res.data)
  },

  delete(id: number): Promise<void> {
    return api.delete(`/admin/groups/${id}`).then((res) => res.data)
  },
}
