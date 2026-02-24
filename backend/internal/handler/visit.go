package handler

import (
	"net/http"
	"strconv"

	"gin-vue-demo/internal/middleware"
	"gin-vue-demo/internal/service"

	"github.com/gin-gonic/gin"
)

type VisitHandler struct {
	visitService *service.VisitService
}

func NewVisitHandler(visitService *service.VisitService) *VisitHandler {
	return &VisitHandler{visitService: visitService}
}

func (h *VisitHandler) GetLinkStats(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的短链ID"})
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	stats, err := h.visitService.GetLinkStats(uint(id), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取统计数据失败"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (h *VisitHandler) GetGroupStats(c *gin.Context) {
	groupID, err := strconv.ParseUint(c.Param("group_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的用户组ID"})
		return
	}

	stats, err := h.visitService.GetGroupStats(uint(groupID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取统计数据失败"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (h *VisitHandler) GetOverview(c *gin.Context) {
	isAdmin := middleware.GetIsAdmin(c)
	groupID := middleware.GetGroupID(c)

	stats, err := h.visitService.GetOverview(isAdmin, groupID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取统计数据失败"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetAllLinksStats 获取所有短链的访问统计（分页）
func (h *VisitHandler) GetAllLinksStats(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	isAdmin := middleware.GetIsAdmin(c)
	groupID := middleware.GetGroupID(c)

	stats, total, err := h.visitService.GetAllLinksStats(page, pageSize, isAdmin, groupID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取统计数据失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"list": stats, "total": total})
}
