package service

import (
	"context"
	"fmt"
	"time"

	"gin-vue-demo/internal/config"
	"gin-vue-demo/internal/model"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type CacheService interface {
	GetVisitCount(linkID uint) int64
	IncrementVisitCount(linkID uint)
	SyncToDB() error
}

type RedisCache struct {
	client *redis.Client
}

func NewRedisCache(cfg config.RedisConfig) *RedisCache {
	client := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		DB:   cfg.DB,
	})
	return &RedisCache{client: client}
}

func (c *RedisCache) GetVisitCount(linkID uint) int64 {
	ctx := context.Background()
	key := fmt.Sprintf("visit:%d", linkID)
	val, _ := c.client.Get(ctx, key).Int64()
	return val
}

func (c *RedisCache) IncrementVisitCount(linkID uint) {
	ctx := context.Background()
	key := fmt.Sprintf("visit:%d", linkID)
	c.client.Incr(ctx, key)
}

func (c *RedisCache) SyncToDB() error {
	return nil
}

type DBCache struct {
	db *gorm.DB
}

func NewDBCache(db *gorm.DB) *DBCache {
	return &DBCache{db: db}
}

func (c *DBCache) GetVisitCount(linkID uint) int64 {
	var cache model.VisitCache
	if err := c.db.Where("short_link_id = ?", linkID).First(&cache).Error; err != nil {
		return 0
	}
	return cache.VisitCount
}

func (c *DBCache) IncrementVisitCount(linkID uint) {
	var cache model.VisitCache
	result := c.db.Where("short_link_id = ?", linkID).First(&cache)
	if result.Error != nil {
		cache = model.VisitCache{
			ShortLinkID: linkID,
			VisitCount:  1,
			UpdatedAt:   time.Now(),
		}
		c.db.Create(&cache)
		return
	}
	c.db.Model(&cache).Updates(map[string]interface{}{
		"visit_count": gorm.Expr("visit_count + 1"),
		"updated_at":  time.Now(),
	})
}

func (c *DBCache) SyncToDB() error {
	return nil
}
