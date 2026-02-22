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
	shortLinkHandler := handler.NewShortLinkHandler(shortLinkService, cfg.App.DefaultDomain)
	visitHandler := handler.NewVisitHandler(visitService)
	domainHandler := handler.NewDomainHandler(domainService)
	groupHandler := handler.NewGroupHandler(groupService)

	authMiddleware := middleware.Auth(cfg.JWT)

	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/login", userHandler.Login)
			auth.POST("/register", userHandler.Register)
		}

		users := api.Group("/users")
		users.Use(authMiddleware)
		{
			users.GET("/me", userHandler.GetCurrentUser)
			users.PUT("/me", userHandler.UpdateCurrentUser)
			users.PUT("/me/password", userHandler.ChangePassword)
		}

		admin := api.Group("/admin")
		admin.Use(authMiddleware, middleware.AdminOnly())
		{
			admin.GET("/users", userHandler.ListUsers)
			admin.GET("/users/:id", userHandler.GetUser)
			admin.PUT("/users/:id", userHandler.UpdateUser)
			admin.DELETE("/users/:id", userHandler.DeleteUser)
			admin.GET("/groups", groupHandler.ListGroups)
			admin.POST("/groups", groupHandler.CreateGroup)
			admin.PUT("/groups/:id", groupHandler.UpdateGroup)
			admin.DELETE("/groups/:id", groupHandler.DeleteGroup)
			admin.GET("/domains", domainHandler.List)
			admin.POST("/domains", domainHandler.CreateDomain)
			admin.PUT("/domains/:id", domainHandler.UpdateDomain)
			admin.DELETE("/domains/:id", domainHandler.DeleteDomain)
		}

		links := api.Group("/links")
		links.Use(authMiddleware)
		{
			links.GET("", shortLinkHandler.List)
			links.POST("", shortLinkHandler.Create)
			links.GET("/:id", shortLinkHandler.Get)
			links.PUT("/:id", shortLinkHandler.Update)
			links.DELETE("/:id", shortLinkHandler.Delete)
			links.GET("/:id/stats", visitHandler.GetLinkStats)
		}

		stats := api.Group("/stats")
		stats.Use(authMiddleware)
		{
			stats.GET("/group/:group_id", visitHandler.GetGroupStats)
			stats.GET("/overview", visitHandler.GetOverview)
		}
	}

	r.GET("/:code", shortLinkHandler.Redirect)

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	return r
}
