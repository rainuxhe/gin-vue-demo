package database

import (
	"embed"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"gin-vue-demo/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

//go:embed migrations/*.sql
var migrations embed.FS

func New(cfg config.DatabaseConfig, log *slog.Logger) (*gorm.DB, error) {
	return NewWithOptions(cfg, log, false)
}

func NewWithMigration(cfg config.DatabaseConfig, log *slog.Logger) (*gorm.DB, error) {
	return NewWithOptions(cfg, log, true)
}

func NewWithOptions(cfg config.DatabaseConfig, log *slog.Logger, migrate bool) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
	)

	gormLogger := logger.Default.LogMode(logger.Silent)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	// 配置数据库连接池
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database connection pool: %w", err)
	}
	
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)

	if migrate {
		if err = executeMigrations(db, log); err != nil {
			return nil, fmt.Errorf("failed to migrate database: %w", err)
		}
		log.Info("database migrated successfully")
	}

	log.Info("database connected successfully", 
		"max_open_conns", cfg.MaxOpenConns,
		"max_idle_conns", cfg.MaxIdleConns,
		"conn_max_lifetime", cfg.ConnMaxLifetime)

	return db, nil
}

func executeMigrations(db *gorm.DB, log *slog.Logger) error {
	// 读取schema.sql文件
	sqlContent, err := migrations.ReadFile("migrations/schema.sql")
	if err != nil {
		log.Error("failed to read schema.sql")
		return fmt.Errorf("failed to read schema.sql: %w", err)
	}

	// 分割SQL语句并执行
	statements := strings.Split(string(sqlContent), ";")
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if err := db.Exec(stmt).Error; err != nil {
			return fmt.Errorf("failed to execute SQL statement: %w", err)
		}
	}

	return nil
}
