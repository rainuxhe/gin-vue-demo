import api from './index'
import type { ShortLink, CreateShortLinkRequest, UpdateShortLinkRequest } from '@/types'

export const shortLinkApi = {
  list(params: { page?: number; page_size?: number }): Promise<{ total: number; list: ShortLink[] }> {
    return api.get('/links', { params }).then((res) => res.data)
  },

  get(id: number): Promise<ShortLink> {
    return api.get(`/links/${id}`).then((res) => res.data)
  },

  create(data: CreateShortLinkRequest): Promise<{ link: ShortLink; short_url: string }> {
    return api.post('/links', data).then((res) => res.data)
  },

  update(id: number, data: UpdateShortLinkRequest): Promise<ShortLink> {
    return api.put(`/links/${id}`, data).then((res) => res.data)
  },

  delete(id: number): Promise<void> {
    return api.delete(`/links/${id}`).then((res) => res.data)
  },
}
