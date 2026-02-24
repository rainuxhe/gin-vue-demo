export interface User {
  id: number
  username: string
  nickname: string
  email: string
  group_id: number
  group?: UserGroup
  is_active: boolean
  is_admin: boolean
  is_group_admin: boolean
  created_at: string
  updated_at: string
}

export interface UserGroup {
  id: number
  name: string
  description: string
  domain: string
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface ShortLink {
  id: number
  code: string
  target_url: string
  title: string
  description: string
  group_id: number
  group?: UserGroup
  domain_id?: number
  domain?: Domain
  created_by: number
  creator?: User
  is_active: boolean
  expires_at?: string
  created_at: string
  updated_at: string
  visit_count: number
}

export interface VisitLog {
  id: number
  short_link_id: number
  ip_address: string
  user_agent: string
  referer: string
  country: string
  city: string
  device_type: string
  browser: string
  os: string
  visited_at: string
}

export interface Domain {
  id: number
  domain: string
  is_active: boolean
  is_default: boolean
  created_at: string
  updated_at: string
}

export interface LoginRequest {
  username: string
  password: string
}

export interface LoginResponse {
  token: string
  user: User
}

export interface RegisterRequest {
  username: string
  password: string
  nickname?: string
  email?: string
}

export interface CreateShortLinkRequest {
  code?: string
  target_url: string
  title?: string
  description?: string
  expires_at?: string
  domain_id?: number
}

export interface UpdateShortLinkRequest {
  target_url?: string
  title?: string
  description?: string
  is_active?: boolean
  expires_at?: string
  domain_id?: number
}

export interface CreateGroupRequest {
  name: string
  description?: string
  domain?: string
}

export interface UpdateGroupRequest {
  name?: string
  description?: string
  domain?: string
  is_active?: boolean
}

export interface CreateDomainRequest {
  domain: string
  is_default?: boolean
}

export interface UpdateDomainRequest {
  domain?: string
  is_active?: boolean
  is_default?: boolean
}

export interface LinkStatsResponse {
  total_visits: number
  today_visits: number
  recent_logs: VisitLog[]
}

export interface GroupStatsResponse {
  total_links: number
  total_visits: number
  today_visits: number
}

export interface OverviewResponse {
  total_links: number
  total_visits: number
  today_visits: number
  total_users: number
  total_groups: number
}

export interface LinkVisitStats {
  id: number
  code: string
  target_url: string
  title: string
  description: string
  group_id: number
  group_name?: string
  domain_id?: number
  domain_name?: string
  visit_count: number
  created_at: string
  updated_at: string
}
