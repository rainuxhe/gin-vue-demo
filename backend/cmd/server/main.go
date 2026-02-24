// Package main 短链管理系统后端服务
//
// @title 短链管理系统 API
// @version 1.0
// @description 这是一个基于Gin框架的短链管理系统，提供用户管理、短链生成、访问统计等功能。
// @contact.name API Support
// @contact.email support@example.com
// @license.name MIT
// @license.url https://opensource.org/licenses/MIT
// @host localhost:8080
// @BasePath /api
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gin-vue-demo/internal/config"
	"gin-vue-demo/internal/database"
	"gin-vue-demo/internal/router"
	"gin-vue-demo/internal/service"
	"gin-vue-demo/pkg/logger"
)

var (
	initDB    = flag.Bool("init-db", false, "初始化数据库")
	runServer = flag.Bool("server", false, "启动服务器模式")
)

func main() {
	flag.Parse()

	if !*initDB && !*runServer {
		fmt.Println("Usage: shortlink-backend [flags]")
		fmt.Println("\nFlags:")
		fmt.Println("  -init-db          初始化数据库")
		fmt.Println("  -server           启动服务器")
		fmt.Println("\nExamples:")
		fmt.Println("  ./shortlink-backend -init-db    # 初始化数据库")
		fmt.Println("  ./shortlink-backend -server     # 启动服务器")
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("failed to load config: %v\n", err)
		os.Exit(1)
	}

	log := logger.New(cfg.Log)

	if *initDB {
		initDatabase(cfg, log)
		return
	}

	if *runServer {
		runServerMode(cfg, log)
		return
	}
}

func initDatabase(cfg *config.Config, log *slog.Logger) {
	log.Info("initializing database...")

	// 创建数据库表
	db, err := database.NewWithMigration(cfg.Database, log)
	if err != nil {
		log.Error("failed to initialize database", "error", err)
		os.Exit(1)
	}

	log.Info("database tables created successfully")

	// 从环境变量获取管理员凭据，使用默认值
	adminUsername := getEnv("ADMIN_USERNAME", "admin")
	adminPassword := getEnv("ADMIN_PASSWORD", "admin123")
	adminNickname := getEnv("ADMIN_NICKNAME", "系统管理员")
	adminEmail := getEnv("ADMIN_EMAIL", "admin@example.com")

	// 创建管理员用户
	userService := service.NewUserService(db, cfg.JWT)
	adminUser, err := userService.CreateAdminUser(
		adminUsername,
		adminPassword,
		adminNickname,
		adminEmail,
	)
	if err != nil {
		// 如果管理员已存在，只是记录警告
		if err.Error() == "用户名已存在" {
			log.Warn("admin user already exists", "username", adminUsername)
		} else {
			log.Error("failed to create admin user", "error", err)
			os.Exit(1)
		}
	} else {
		log.Info("admin user created successfully", 
			"username", adminUser.Username,
			"id", adminUser.ID,
		)
	}

	log.Info("database initialization completed")
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func runServerMode(cfg *config.Config, log *slog.Logger) {
	log.Info("starting short link service", "version", "1.0.0")

	r := router.New(cfg, log)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}

	go func() {
		log.Info("server starting", "port", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("server forced to shutdown", "error", err)
	}

	log.Info("server exited")
}
