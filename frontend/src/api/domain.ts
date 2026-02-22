import api from './index'
import type { Domain, CreateDomainRequest, UpdateDomainRequest } from '@/types'

export const domainApi = {
  list(): Promise<Domain[]> {
    return api.get('/admin/domains').then((res) => res.data)
  },

  create(data: CreateDomainRequest): Promise<Domain> {
    return api.post('/admin/domains', data).then((res) => res.data)
  },

  update(id: number, data: UpdateDomainRequest): Promise<Domain> {
    return api.put(`/admin/domains/${id}`, data).then((res) => res.data)
  },

  delete(id: number): Promise<void> {
    return api.delete(`/admin/domains/${id}`).then((res) => res.data)
  },
}
