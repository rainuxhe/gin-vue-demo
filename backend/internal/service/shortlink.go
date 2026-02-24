package service

import (
	"errors"
	"time"

	"gin-vue-demo/internal/model"
	"gin-vue-demo/pkg/utils"

	"gorm.io/gorm"
)

type ShortLinkService struct {
	db    *gorm.DB
	cache CacheService
}

func NewShortLinkService(db *gorm.DB, cache CacheService) *ShortLinkService {
	return &ShortLinkService{db: db, cache: cache}
}

type CreateShortLinkRequest struct {
	Code        string     `json:"code"`
	TargetURL   string     `json:"target_url" binding:"required,url"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	ExpiresAt   *time.Time `json:"expires_at"`
	DomainID    uint       `json:"domain_id"`
}

type UpdateShortLinkRequest struct {
	TargetURL   string     `json:"target_url" binding:"omitempty,url"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	IsActive    *bool      `json:"is_active"`
	ExpiresAt   *time.Time `json:"expires_at"`
	DomainID    *uint      `json:"domain_id"`
}

type ShortLinkListResponse struct {
	Total int64            `json:"total"`
	List  []model.ShortLink `json:"list"`
}

func (s *ShortLinkService) Create(userID, groupID uint, req CreateShortLinkRequest) (*model.ShortLink, error) {
	code := req.Code
	if code == "" {
		code = utils.GenerateShortCode(6)
	}

	var count int64
	s.db.Model(&model.ShortLink{}).Where("code = ?", code).Count(&count)
	if count > 0 {
		return nil, errors.New("短链代码已存在")
	}

	// 检查同一组内是否已存在相同的target_url
	var targetCount int64
	s.db.Model(&model.ShortLink{}).Where("target_url = ? AND group_id = ?", req.TargetURL, groupID).Count(&targetCount)
	if targetCount > 0 {
		return nil, errors.New("该目标URL在当前组中已存在")
	}

	link := model.ShortLink{
		Code:        code,
		TargetURL:   req.TargetURL,
		Title:       req.Title,
		Description: req.Description,
		GroupID:     groupID,
		DomainID:    req.DomainID,
		CreatedBy:   userID,
		IsActive:    true,
		ExpiresAt:   req.ExpiresAt,
	}

	if err := s.db.Create(&link).Error; err != nil {
		return nil, errors.New("创建短链失败")
	}

	return &link, nil
}

func (s *ShortLinkService) GetByID(id uint) (*model.ShortLink, error) {
	var link model.ShortLink
	if err := s.db.Preload("Group").Preload("Creator").First(&link, id).Error; err != nil {
		return nil, errors.New("短链不存在")
	}
	return &link, nil
}

func (s *ShortLinkService) GetByCode(code string) (*model.ShortLink, error) {
	var link model.ShortLink
	if err := s.db.Where("code = ?", code).First(&link).Error; err != nil {
		return nil, errors.New("短链不存在")
	}
	return &link, nil
}

func (s *ShortLinkService) List(page, pageSize int, userID, groupID uint, isAdmin bool, isGroupAdmin bool) (*ShortLinkListResponse, error) {
	var links []model.ShortLink
	var total int64

	query := s.db.Model(&model.ShortLink{}).Preload("Group").Preload("Creator")
	if !isAdmin && !isGroupAdmin {
		// 普通用户只能看到自己创建的短链
		query = query.Where("created_by = ?", userID)
	} else if !isAdmin && isGroupAdmin {
		// 组管理员可以看到自己组内的所有短链
		query = query.Where("group_id = ?", groupID)
	}
	// 系统管理员可以看到所有短链

	query.Count(&total)
	if err := query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&links).Error; err != nil {
		return nil, err
	}

	for i := range links {
		links[i].VisitCount = s.cache.GetVisitCount(links[i].ID)
	}

	return &ShortLinkListResponse{Total: total, List: links}, nil
}

func (s *ShortLinkService) Update(id uint, req UpdateShortLinkRequest) (*model.ShortLink, error) {
	link, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	updates := map[string]interface{}{}
	if req.TargetURL != "" {
		updates["target_url"] = req.TargetURL
	}
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if req.ExpiresAt != nil {
		updates["expires_at"] = req.ExpiresAt
	}
	if req.DomainID != nil {
		updates["domain_id"] = *req.DomainID
	}

	if err := s.db.Model(link).Updates(updates).Error; err != nil {
		return nil, errors.New("更新短链失败")
	}

	return s.GetByID(id)
}

func (s *ShortLinkService) Delete(id uint) error {
	return s.db.Delete(&model.ShortLink{}, id).Error
}

func (s *ShortLinkService) UpdateWithPermission(id uint, req UpdateShortLinkRequest, userID uint, isAdmin bool, isGroupAdmin bool, groupID uint) (*model.ShortLink, error) {
	link, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	// 权限检查
	if !isAdmin {
		if !isGroupAdmin {
			// 普通用户只能修改自己创建的短链
			if link.CreatedBy != userID {
				return nil, errors.New("没有权限")
			}
		} else {
			// 组管理员只能修改自己组内的短链
			if link.GroupID != groupID {
				return nil, errors.New("只能管理本组短链")
			}
		}
	}

	updates := map[string]interface{}{}
	if req.TargetURL != "" {
		updates["target_url"] = req.TargetURL
	}
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if req.ExpiresAt != nil {
		updates["expires_at"] = req.ExpiresAt
	}
	if req.DomainID != nil {
		updates["domain_id"] = *req.DomainID
	}

	if err := s.db.Model(link).Updates(updates).Error; err != nil {
		return nil, errors.New("更新短链失败")
	}

	return s.GetByID(id)
}

func (s *ShortLinkService) DeleteWithPermission(id uint, userID uint, isAdmin bool, isGroupAdmin bool, groupID uint) error {
	link, err := s.GetByID(id)
	if err != nil {
		return err
	}

	// 权限检查
	if !isAdmin {
		if !isGroupAdmin {
			// 普通用户只能删除自己创建的短链
			if link.CreatedBy != userID {
				return errors.New("没有权限")
			}
		} else {
			// 组管理员只能删除自己组内的短链
			if link.GroupID != groupID {
				return errors.New("只能删除本组短链")
			}
		}
	}

	// 先删除关联的访问日志
	s.db.Where("short_link_id = ?", id).Delete(&model.VisitLog{})

	// 硬删除短链记录
	return s.db.Unscoped().Delete(&model.ShortLink{}, id).Error
}

func (s *ShortLinkService) RecordVisit(linkID uint, ip, userAgent, referer string) {
	s.cache.IncrementVisitCount(linkID)

	visitLog := model.VisitLog{
		ShortLinkID: linkID,
		IPAddress:   ip,
		UserAgent:   userAgent,
		Referer:     referer,
		VisitedAt:   time.Now(),
	}
	s.db.Create(&visitLog)
}

func (s *ShortLinkService) GetDomainByID(id uint) (*model.Domain, error) {
	var domain model.Domain
	if err := s.db.Where("id = ? AND is_active = ?", id, true).First(&domain).Error; err != nil {
		return nil, errors.New("域名不存在或已禁用")
	}
	return &domain, nil
}

func (s *ShortLinkService) GetDefaultDomain() (*model.Domain, error) {
	var domain model.Domain
	if err := s.db.Where("is_default = ? AND is_active = ?", true, true).First(&domain).Error; err != nil {
		return nil, errors.New("未设置默认域名")
	}
	return &domain, nil
}
