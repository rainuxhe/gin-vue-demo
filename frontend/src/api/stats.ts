import request from '@/api/index'

export const statsApi = {
  getLinkStats(linkId: number) {
    return request.get(`/links/${linkId}/stats`)
  },

  getGroupStats(groupId: number) {
    return request.get(`/stats/group/${groupId}`)
  },

  getOverview() {
    return request.get('/stats/overview')
  },

  getAllLinksStats: (params: { page: number; page_size: number }) => {
    return request.get('/stats/links', { params }).then((res) => res.data)
  }
}