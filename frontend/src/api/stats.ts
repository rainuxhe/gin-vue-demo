import api from './index'
import type { LinkStatsResponse, GroupStatsResponse, OverviewResponse } from '@/types'

export const statsApi = {
  getLinkStats(id: number, limit = 20): Promise<LinkStatsResponse> {
    return api.get(`/links/${id}/stats`, { params: { limit } }).then((res) => res.data)
  },

  getGroupStats(groupId: number): Promise<GroupStatsResponse> {
    return api.get(`/stats/group/${groupId}`).then((res) => res.data)
  },

  getOverview(): Promise<OverviewResponse> {
    return api.get('/stats/overview').then((res) => res.data)
  },
}
