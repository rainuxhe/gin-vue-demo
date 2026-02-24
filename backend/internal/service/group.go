package service

import (
	"gin-vue-demo/internal/model"

	"gorm.io/gorm"
)

type GroupService struct {
	db *gorm.DB
}

func NewGroupService(db *gorm.DB) *GroupService {
	return &GroupService{db: db}
}

type CreateGroupRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Domain      string `json:"domain"`
}

type UpdateGroupRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Domain      string `json:"domain"`
	IsActive    *bool  `json:"is_active"`
}

func (s *GroupService) List() ([]model.UserGroup, error) {
	var groups []model.UserGroup
	if err := s.db.Find(&groups).Error; err != nil {
		return nil, err
	}
	return groups, nil
}

func (s *GroupService) Create(req CreateGroupRequest) (*model.UserGroup, error) {
	group := model.UserGroup{
		Name:        req.Name,
		Description: req.Description,
		Domain:      req.Domain,
		IsActive:    true,
	}

	if err := s.db.Create(&group).Error; err != nil {
		return nil, err
	}

	return &group, nil
}

func (s *GroupService) Update(id uint, req UpdateGroupRequest) (*model.UserGroup, error) {
	var group model.UserGroup
	if err := s.db.First(&group, id).Error; err != nil {
		return nil, err
	}

	updates := map[string]interface{}{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.Domain != "" {
		updates["domain"] = req.Domain
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}

	if err := s.db.Model(&group).Updates(updates).Error; err != nil {
		return nil, err
	}

	return s.GetByID(id)
}

func (s *GroupService) GetByID(id uint) (*model.UserGroup, error) {
	var group model.UserGroup
	if err := s.db.First(&group, id).Error; err != nil {
		return nil, err
	}
	return &group, nil
}

func (s *GroupService) Delete(id uint) error {
	// 先删除关联的用户
	s.db.Where("group_id = ?", id).Delete(&model.User{})
	
	// 先删除关联的短链
	s.db.Where("group_id = ?", id).Delete(&model.ShortLink{})
	
	// 硬删除用户组记录
	return s.db.Unscoped().Delete(&model.UserGroup{}, id).Error
}
