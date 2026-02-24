package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Username    string         `gorm:"uniqueIndex;size:50;not null" json:"username"`
	Password    string         `gorm:"size:255;not null" json:"-"`
	Nickname    string         `gorm:"size:100" json:"nickname"`
	Email       string         `gorm:"size:100" json:"email"`
	GroupID     uint           `gorm:"index" json:"group_id"`
	Group       *UserGroup     `gorm:"foreignKey:GroupID" json:"group,omitempty"`
	IsActive    bool           `gorm:"default:true" json:"is_active"`
	IsAdmin     bool           `gorm:"default:false" json:"is_admin"`
	IsGroupAdmin bool          `gorm:"default:false" json:"is_group_admin"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (User) TableName() string {
	return "users"
}

type UserGroup struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"uniqueIndex;size:100;not null" json:"name"`
	Description string         `gorm:"size:255" json:"description"`
	Domain      string         `gorm:"size:255" json:"domain"`
	IsActive    bool           `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	Users       []User         `gorm:"foreignKey:GroupID" json:"users,omitempty"`
	ShortLinks  []ShortLink    `gorm:"foreignKey:GroupID" json:"short_links,omitempty"`
}

func (UserGroup) TableName() string {
	return "user_groups"
}

type ShortLink struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Code        string         `gorm:"uniqueIndex;size:20;not null" json:"code"`
	TargetURL   string         `gorm:"size:2048;not null;uniqueIndex:idx_target_url_group,composite:GroupID" json:"target_url"`
	Title       string         `gorm:"size:255" json:"title"`
	Description string         `gorm:"size:500" json:"description"`
	GroupID     uint           `gorm:"index;not null;uniqueIndex:idx_target_url_group,composite:TargetURL" json:"group_id"`
	Group       *UserGroup     `gorm:"foreignKey:GroupID" json:"group,omitempty"`
	DomainID    uint           `gorm:"index" json:"domain_id"`
	Domain      *Domain        `gorm:"foreignKey:DomainID" json:"domain,omitempty"`
	CreatedBy   uint           `gorm:"index" json:"created_by"`
	Creator     *User          `gorm:"foreignKey:CreatedBy" json:"creator,omitempty"`
	IsActive    bool           `gorm:"default:true" json:"is_active"`
	ExpiresAt   *time.Time     `json:"expires_at"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	VisitCount  int64          `gorm:"default:0" json:"visit_count"`
}

func (ShortLink) TableName() string {
	return "short_links"
}

// 添加复合唯一索引
func (ShortLink) UniqueConstraints() map[string]struct{} {
	return map[string]struct{}{
		"idx_unique_target_url_group": {},
	}
}

type VisitLog struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	ShortLinkID    uint           `gorm:"index;not null" json:"short_link_id"`
	ShortLink      *ShortLink     `gorm:"foreignKey:ShortLinkID" json:"short_link,omitempty"`
	IPAddress      string         `gorm:"size:45" json:"ip_address"`
	UserAgent      string         `gorm:"size:500" json:"user_agent"`
	Referer        string         `gorm:"size:500" json:"referer"`
	Country        string         `gorm:"size:100" json:"country"`
	City           string         `gorm:"size:100" json:"city"`
	DeviceType     string         `gorm:"size:50" json:"device_type"`
	Browser        string         `gorm:"size:50" json:"browser"`
	OS             string         `gorm:"size:50" json:"os"`
	VisitedAt      time.Time      `gorm:"index" json:"visited_at"`
	CreatedAt      time.Time      `json:"created_at"`
}

func (VisitLog) TableName() string {
	return "visit_logs"
}

type Domain struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Domain    string         `gorm:"uniqueIndex;size:255;not null" json:"domain"`
	IsActive  bool           `gorm:"default:true" json:"is_active"`
	IsDefault bool           `gorm:"default:false" json:"is_default"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Domain) TableName() string {
	return "domains"
}

type DBCache struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	CachedKey   string    `gorm:"uniqueIndex;size:255;not null" json:"cached_key"`
	CachedValue string    `gorm:"size:1000;not null" json:"cached_value"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	ExpiredAt   time.Time `json:"expired_at"`
}

func (DBCache) TableName() string {
	return "db_cache"
}

type VisitCache struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	ShortLinkID uint      `gorm:"uniqueIndex;not null" json:"short_link_id"`
	VisitCount  int64     `gorm:"default:0" json:"visit_count"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (VisitCache) TableName() string {
	return "visit_cache"
}
