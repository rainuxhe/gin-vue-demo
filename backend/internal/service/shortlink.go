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
}

type UpdateShortLinkRequest struct {
	TargetURL   string     `json:"target_url" binding:"omitempty,url"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	IsActive    *bool      `json:"is_active"`
	ExpiresAt   *time.Time `json:"expires_at"`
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

	link := model.ShortLink{
		Code:        code,
		TargetURL:   req.TargetURL,
		Title:       req.Title,
		Description: req.Description,
		GroupID:     groupID,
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

func (s *ShortLinkService) List(page, pageSize int, userID, groupID uint, isAdmin bool) (*ShortLinkListResponse, error) {
	var links []model.ShortLink
	var total int64

	query := s.db.Model(&model.ShortLink{}).Preload("Group").Preload("Creator")
	if !isAdmin {
		query = query.Where("group_id = ?", groupID)
	}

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

	if err := s.db.Model(link).Updates(updates).Error; err != nil {
		return nil, errors.New("更新短链失败")
	}

	return s.GetByID(id)
}

func (s *ShortLinkService) Delete(id uint) error {
	return s.db.Delete(&model.ShortLink{}, id).Error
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
