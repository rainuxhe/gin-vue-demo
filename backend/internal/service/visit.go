package service

import (
	"time"

	"gin-vue-demo/internal/model"

	"gorm.io/gorm"
)

type VisitService struct {
	db    *gorm.DB
	cache CacheService
}

func NewVisitService(db *gorm.DB, cache CacheService) *VisitService {
	return &VisitService{db: db, cache: cache}
}

type LinkStatsResponse struct {
	TotalVisits int64            `json:"total_visits"`
	TodayVisits int64            `json:"today_visits"`
	RecentLogs  []model.VisitLog `json:"recent_logs"`
}

type GroupStatsResponse struct {
	TotalLinks  int64 `json:"total_links"`
	TotalVisits int64 `json:"total_visits"`
	TodayVisits int64 `json:"today_visits"`
}

type OverviewResponse struct {
	TotalLinks    int64 `json:"total_links"`
	TotalVisits   int64 `json:"total_visits"`
	TodayVisits   int64 `json:"today_visits"`
	TotalUsers    int64 `json:"total_users"`
	TotalGroups   int64 `json:"total_groups"`
}

func (s *VisitService) GetLinkStats(linkID uint, limit int) (*LinkStatsResponse, error) {
	var totalVisits int64
	s.db.Model(&model.VisitLog{}).Where("short_link_id = ?", linkID).Count(&totalVisits)

	today := time.Now().Format("2006-01-02")
	var todayVisits int64
	s.db.Model(&model.VisitLog{}).Where("short_link_id = ? AND DATE(visited_at) = ?", linkID, today).Count(&todayVisits)

	var recentLogs []model.VisitLog
	s.db.Where("short_link_id = ?", linkID).Order("visited_at DESC").Limit(limit).Find(&recentLogs)

	return &LinkStatsResponse{
		TotalVisits: totalVisits,
		TodayVisits: todayVisits,
		RecentLogs:  recentLogs,
	}, nil
}

func (s *VisitService) GetGroupStats(groupID uint) (*GroupStatsResponse, error) {
	var totalLinks int64
	s.db.Model(&model.ShortLink{}).Where("group_id = ?", groupID).Count(&totalLinks)

	var linkIDs []uint
	s.db.Model(&model.ShortLink{}).Where("group_id = ?", groupID).Pluck("id", &linkIDs)

	var totalVisits int64
	if len(linkIDs) > 0 {
		s.db.Model(&model.VisitLog{}).Where("short_link_id IN ?", linkIDs).Count(&totalVisits)
	}

	today := time.Now().Format("2006-01-02")
	var todayVisits int64
	if len(linkIDs) > 0 {
		s.db.Model(&model.VisitLog{}).Where("short_link_id IN ? AND DATE(visited_at) = ?", linkIDs, today).Count(&todayVisits)
	}

	return &GroupStatsResponse{
		TotalLinks:  totalLinks,
		TotalVisits: totalVisits,
		TodayVisits: todayVisits,
	}, nil
}

func (s *VisitService) GetOverview(isAdmin bool, groupID uint) (*OverviewResponse, error) {
	var totalLinks, totalUsers, totalGroups int64

	if isAdmin {
		s.db.Model(&model.ShortLink{}).Count(&totalLinks)
		s.db.Model(&model.User{}).Count(&totalUsers)
		s.db.Model(&model.UserGroup{}).Count(&totalGroups)
	} else {
		s.db.Model(&model.ShortLink{}).Where("group_id = ?", groupID).Count(&totalLinks)
		s.db.Model(&model.User{}).Where("group_id = ?", groupID).Count(&totalUsers)
		totalGroups = 1
	}

	var totalVisits int64
	var linkIDs []uint
	if isAdmin {
		s.db.Model(&model.ShortLink{}).Pluck("id", &linkIDs)
	} else {
		s.db.Model(&model.ShortLink{}).Where("group_id = ?", groupID).Pluck("id", &linkIDs)
	}
	if len(linkIDs) > 0 {
		s.db.Model(&model.VisitLog{}).Where("short_link_id IN ?", linkIDs).Count(&totalVisits)
	}

	today := time.Now().Format("2006-01-02")
	var todayVisits int64
	if len(linkIDs) > 0 {
		s.db.Model(&model.VisitLog{}).Where("short_link_id IN ? AND DATE(visited_at) = ?", linkIDs, today).Count(&todayVisits)
	}

	return &OverviewResponse{
		TotalLinks:  totalLinks,
		TotalVisits: totalVisits,
		TodayVisits: todayVisits,
		TotalUsers:  totalUsers,
		TotalGroups: totalGroups,
	}, nil
}
