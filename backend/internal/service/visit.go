package service

import (
	"sort"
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

type LinkVisitStats struct {
	ID          uint   `json:"id"`
	Code        string `json:"code"`
	TargetURL   string `json:"target_url"`
	Title       string `json:"title"`
	Description string `json:"description"`
	GroupID     uint   `json:"group_id"`
	GroupName   string `json:"group_name,omitempty"`
	DomainID    uint   `json:"domain_id,omitempty"`
	DomainName  string `json:"domain_name,omitempty"`
	VisitCount  int64  `json:"visit_count"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

func (s *VisitService) GetAllLinksStats(page, pageSize int, isAdmin bool, groupID uint) ([]LinkVisitStats, int64, error) {
	var stats []LinkVisitStats
	var total int64

	query := s.db.Model(&model.ShortLink{}).Preload("Group").Preload("Domain")
	if !isAdmin {
		query = query.Where("group_id = ?", groupID)
	}

	// 获取总数
	query.Count(&total)

	// 按创建时间降序排列（因为访问量需要从缓存获取），分页
	var shortLinks []model.ShortLink
	if err := query.Order("created_at DESC").
		Limit(pageSize).
		Offset((page - 1) * pageSize).
		Find(&shortLinks).Error; err != nil {
		return nil, 0, err
	}

	// 转换为LinkVisitStats并从缓存获取访问量
	for _, link := range shortLinks {
		groupName := ""
		if link.Group != nil {
			groupName = link.Group.Name
		}
		domainName := ""
		if link.Domain != nil {
			domainName = link.Domain.Domain
		}
		stats = append(stats, LinkVisitStats{
			ID:          link.ID,
			Code:        link.Code,
			TargetURL:   link.TargetURL,
			Title:       link.Title,
			Description: link.Description,
			GroupID:     link.GroupID,
			GroupName:   groupName,
			DomainID:    link.DomainID,
			DomainName:  domainName,
			VisitCount:  s.cache.GetVisitCount(link.ID),
			CreatedAt:   link.CreatedAt.Format(time.RFC3339),
			UpdatedAt:   link.UpdatedAt.Format(time.RFC3339),
		})
	}

	// 按访问量降序排序
	sort.Slice(stats, func(i, j int) bool {
		return stats[i].VisitCount > stats[j].VisitCount
	})

	return stats, total, nil
}
