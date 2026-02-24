import request from '@/api/index'

export const shortLinkApi = {
  list(params: { page?: number; page_size?: number }) {
    return request.get('/links', { params })
  },

  listGroupLinks(params: { page?: number; page_size?: number }) {
    return request.get('/group-admin/links', { params })
  },

  get(id: number) {
    return request.get(`/links/${id}`)
  },

  getGroupLink(id: number) {
    return request.get(`/group-admin/links/${id}`)
  },

  create(data: any) {
    return request.post('/links', data)
  },

  update(id: number, data: any) {
    return request.put(`/links/${id}`, data)
  },

  updateGroupLink(id: number, data: any) {
    return request.put(`/group-admin/links/${id}`, data)
  },

  delete: (id: number) => {
    return request.delete(`/links/${id}`).then((res) => res.data)
  },

  deleteGroupLink: (id: number) => {
    return request.delete(`/group-admin/links/${id}`).then((res) => res.data)
  }
}