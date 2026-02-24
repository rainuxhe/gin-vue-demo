package router

import (
	"log/slog"

	"gin-vue-demo/internal/config"
	"gin-vue-demo/internal/database"
	"gin-vue-demo/internal/handler"
	"gin-vue-demo/internal/middleware"
	"gin-vue-demo/internal/service"

	"github.com/gin-gonic/gin"
)

func New(cfg *config.Config, log *slog.Logger) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.Logger(log))
	r.Use(middleware.CORS())

	db, err := database.New(cfg.Database, log)
	if err != nil {
		panic(err)
	}

	var cacheService service.CacheService
	if cfg.Redis.Enabled {
		cacheService = service.NewRedisCache(cfg.Redis)
	} else {
		cacheService = service.NewDBCache(db)
	}

	userService := service.NewUserService(db, cfg.JWT)
	shortLinkService := service.NewShortLinkService(db, cacheService)
	visitService := service.NewVisitService(db, cacheService)
	domainService := service.NewDomainService(db)
	groupService := service.NewGroupService(db)

	userHandler := handler.NewUserHandler(userService)
	shortLinkHandler := handler.NewShortLinkHandler(shortLinkService, visitService, cfg.App.DefaultDomain)
	visitHandler := handler.NewVisitHandler(visitService)
	domainHandler := handler.NewDomainHandler(domainService)
	groupHandler := handler.NewGroupHandler(groupService)

	authMiddleware := middleware.Auth(cfg.JWT)

	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/login", userHandler.Login)
		}

		users := api.Group("/users")
		users.Use(authMiddleware)
		{
			users.GET("/me", userHandler.GetCurrent)
			users.PUT("/me/password", userHandler.ChangePassword)
		}

		// 公共认证路由（所有登录用户可访问）
		common := api.Group("")
		common.Use(authMiddleware)
		{
			// 短链管理
			common.GET("/links", shortLinkHandler.List)
			common.POST("/links", shortLinkHandler.Create)
			common.GET("/links/:id", shortLinkHandler.Get)
			common.PUT("/links/:id", shortLinkHandler.Update)
			common.DELETE("/links/:id", shortLinkHandler.Delete)

			// 访问统计
			common.GET("/stats/overview", visitHandler.GetOverview)
			common.GET("/stats/links", visitHandler.GetAllLinksStats)
			common.GET("/links/:id/stats", visitHandler.GetLinkStats)

			// 域名管理（只读）
			common.GET("/domains", domainHandler.List)
		}

		// 管理员路由
		admin := api.Group("/admin")
		admin.Use(authMiddleware, middleware.AdminOnly())
		{
			admin.GET("/stats/overview", visitHandler.GetOverview)
			
			adminUsers := admin.Group("/users")
			{
				adminUsers.GET("", userHandler.ListUsers)
				adminUsers.POST("", userHandler.Register)
				adminUsers.PUT("/:id", userHandler.UpdateUser)
				adminUsers.DELETE("/:id", userHandler.DeleteUser)
			}

			adminGroups := admin.Group("/groups")
			{
				adminGroups.GET("", groupHandler.ListGroups)
				adminGroups.POST("", groupHandler.CreateGroup)
				adminGroups.PUT("/:id", groupHandler.UpdateGroup)
				adminGroups.DELETE("/:id", groupHandler.DeleteGroup)
			}

			adminDomains := admin.Group("/domains")
			{
				adminDomains.POST("", domainHandler.CreateDomain)
				adminDomains.PUT("/:id", domainHandler.UpdateDomain)
				adminDomains.DELETE("/:id", domainHandler.DeleteDomain)
			}
		}

		// 组管理员路由
		groupAdmin := api.Group("/group-admin")
		groupAdmin.Use(authMiddleware, middleware.GroupAdminOrAdminOnly())
		{
			groupAdminUsers := groupAdmin.Group("/users")
			{
				groupAdminUsers.GET("", userHandler.ListGroupUsers)
				groupAdminUsers.POST("", userHandler.RegisterGroupUser)
				groupAdminUsers.PUT("/:id", userHandler.UpdateGroupUser)
				groupAdminUsers.DELETE("/:id", userHandler.DeleteGroupUser)
			}

			groupAdminLinks := groupAdmin.Group("/links")
			{
				groupAdminLinks.GET("", shortLinkHandler.List)
				groupAdminLinks.GET("/:id", shortLinkHandler.Get)
				groupAdminLinks.PUT("/:id", shortLinkHandler.Update)
				groupAdminLinks.DELETE("/:id", shortLinkHandler.Delete)
			}
		}

		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})
	}

	r.GET("/:code", shortLinkHandler.Redirect)

	// r.GET("/health", func(c *gin.Context) {
	// 	c.JSON(200, gin.H{"status": "ok"})
	// })

	return r
}
