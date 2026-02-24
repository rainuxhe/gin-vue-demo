import api from './index'

export const domainApi = {
  list() {
    return api.get('/domains')
  },

  create(data: any) {
    return api.post('/admin/domains', data)
  },

  update(id: number, data: any) {
    return api.put(`/admin/domains/${id}`, data)
  },

  delete(id: number) {
    return api.delete(`/admin/domains/${id}`)
  },
}