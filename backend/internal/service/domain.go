package service

import (
	"gin-vue-demo/internal/model"

	"gorm.io/gorm"
)

type DomainService struct {
	db *gorm.DB
}

func NewDomainService(db *gorm.DB) *DomainService {
	return &DomainService{db: db}
}

type CreateDomainRequest struct {
	Domain    string `json:"domain" binding:"required"`
	IsDefault bool   `json:"is_default"`
}

type UpdateDomainRequest struct {
	Domain    string `json:"domain" binding:"omitempty,required"`
	IsActive  *bool  `json:"is_active"`
	IsDefault *bool  `json:"is_default"`
}

func (s *DomainService) List() ([]model.Domain, error) {
	var domains []model.Domain
	if err := s.db.Find(&domains).Error; err != nil {
		return nil, err
	}
	return domains, nil
}

func (s *DomainService) Create(req CreateDomainRequest) (*model.Domain, error) {
	if req.IsDefault {
		s.db.Model(&model.Domain{}).Where("is_default = ?", true).Update("is_default", false)
	}

	domain := model.Domain{
		Domain:    req.Domain,
		IsActive:  true,
		IsDefault: req.IsDefault,
	}

	if err := s.db.Create(&domain).Error; err != nil {
		return nil, err
	}

	return &domain, nil
}

func (s *DomainService) Update(id uint, req UpdateDomainRequest) (*model.Domain, error) {
	var domain model.Domain
	if err := s.db.First(&domain, id).Error; err != nil {
		return nil, err
	}

	updates := map[string]interface{}{}
	if req.Domain != "" {
		updates["domain"] = req.Domain
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}
	if req.IsDefault != nil {
		if *req.IsDefault {
			s.db.Model(&model.Domain{}).Where("is_default = ? AND id != ?", true, id).Update("is_default", false)
		}
		updates["is_default"] = *req.IsDefault
	}

	if err := s.db.Model(&domain).Updates(updates).Error; err != nil {
		return nil, err
	}

	return s.GetByID(id)
}

func (s *DomainService) GetByID(id uint) (*model.Domain, error) {
	var domain model.Domain
	if err := s.db.First(&domain, id).Error; err != nil {
		return nil, err
	}
	return &domain, nil
}

func (s *DomainService) Delete(id uint) error {
	return s.db.Unscoped().Delete(&model.Domain{}, id).Error
}

func (s *DomainService) GetDefault() (*model.Domain, error) {
	var domain model.Domain
	if err := s.db.Where("is_default = ? AND is_active = ?", true, true).First(&domain).Error; err != nil {
		return nil, err
	}
	return &domain, nil
}
