package middleware

import (
	"net/http"
	"strings"

	"gin-vue-demo/internal/config"
	"gin-vue-demo/pkg/jwt"

	"github.com/gin-gonic/gin"
)

func Auth(cfg config.JWTConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "未提供认证信息"})
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "认证格式错误"})
			c.Abort()
			return
		}

		claims, err := jwt.ParseToken(parts[1], cfg.Secret)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "无效的令牌"})
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("is_admin", claims.IsAdmin)
		c.Set("is_group_admin", claims.IsGroupAdmin)
		c.Set("group_id", claims.GroupID)
		c.Next()
	}
}

func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		isAdmin, exists := c.Get("is_admin")
		if !exists || !isAdmin.(bool) {
			c.JSON(http.StatusForbidden, gin.H{"error": "需要管理员权限"})
			c.Abort()
			return
		}
		c.Next()
	}
}

func GroupAdminOrAdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		isAdmin, _ := c.Get("is_admin")
		isGroupAdmin, _ := c.Get("is_group_admin")
		
		if !isAdmin.(bool) && !isGroupAdmin.(bool) {
			c.JSON(http.StatusForbidden, gin.H{"error": "需要组管理员或系统管理员权限"})
			c.Abort()
			return
		}
		c.Next()
	}
}

func GetUserID(c *gin.Context) uint {
	userID, _ := c.Get("user_id")
	return userID.(uint)
}

func GetIsAdmin(c *gin.Context) bool {
	isAdmin, _ := c.Get("is_admin")
	return isAdmin.(bool)
}

func GetGroupID(c *gin.Context) uint {
	groupID, _ := c.Get("group_id")
	return groupID.(uint)
}

func GetIsGroupAdmin(c *gin.Context) bool {
	isGroupAdmin, _ := c.Get("is_group_admin")
	return isGroupAdmin.(bool)
}
