package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"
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
	// 创建unlogged表以提高性能
	if err := db.Exec("CREATE UNLOGGED TABLE IF NOT EXISTS db_cache (id BIGSERIAL PRIMARY KEY, cached_key VARCHAR(255) NOT NULL UNIQUE, cached_value VARCHAR(1000) NOT NULL, created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(), updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(), expired_at TIMESTAMP WITH TIME ZONE)").Error; err != nil {
		// 如果创建失败，尝试普通表
		db.Exec("CREATE TABLE IF NOT EXISTS db_cache (id BIGSERIAL PRIMARY KEY, cached_key VARCHAR(255) NOT NULL UNIQUE, cached_value VARCHAR(1000) NOT NULL, created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(), updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(), expired_at TIMESTAMP WITH TIME ZONE)")
	}
	return &DBCache{db: db}
}

func (c *DBCache) GetVisitCount(linkID uint) int64 {
	key := fmt.Sprintf("visit:%d", linkID)
	var cache model.DBCache
	if err := c.db.Where("cached_key = ? AND expired_at > NOW()", key).First(&cache).Error; err != nil {
		return 0
	}
	val, _ := strconv.ParseInt(cache.CachedValue, 10, 64)
	return val
}

func (c *DBCache) IncrementVisitCount(linkID uint) {
	key := fmt.Sprintf("visit:%d", linkID)
	var cache model.DBCache
	result := c.db.Where("cached_key = ?", key).First(&cache)
	if result.Error != nil {
		cache = model.DBCache{
			CachedKey:   key,
			CachedValue: "1",
			ExpiredAt:   time.Now().Add(24 * time.Hour), // 24小时过期
		}
		c.db.Create(&cache)
		return
	}
	currentVal, _ := strconv.ParseInt(cache.CachedValue, 10, 64)
	cache.CachedValue = strconv.FormatInt(currentVal+1, 10)
	cache.UpdatedAt = time.Now()
	cache.ExpiredAt = time.Now().Add(24 * time.Hour)
	c.db.Save(&cache)
}

func (c *DBCache) SyncToDB() error {
	// 同步缓存到数据库的短链访问量
	var caches []model.DBCache
	if err := c.db.Where("cached_key LIKE 'visit:%' AND expired_at > NOW()").Find(&caches).Error; err != nil {
		return err
	}
	
	for _, cache := range caches {
		linkIDStr := strings.TrimPrefix(cache.CachedKey, "visit:")
		linkID, err := strconv.ParseUint(linkIDStr, 10, 32)
		if err != nil {
			continue
		}
		
		visitCount, _ := strconv.ParseInt(cache.CachedValue, 10, 64)
		c.db.Model(&model.ShortLink{}).Where("id = ?", linkID).Update("visit_count", visitCount)
	}
	return nil
}
