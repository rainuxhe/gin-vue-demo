package handler

import (
	"net/http"
	"strconv"

	"gin-vue-demo/internal/middleware"
	"gin-vue-demo/internal/service"

	"github.com/gin-gonic/gin"
)

type ShortLinkHandler struct {
	shortLinkService *service.ShortLinkService
	defaultDomain    string
}

func NewShortLinkHandler(shortLinkService *service.ShortLinkService, defaultDomain string) *ShortLinkHandler {
	return &ShortLinkHandler{
		shortLinkService: shortLinkService,
		defaultDomain:    defaultDomain,
	}
}

func (h *ShortLinkHandler) Create(c *gin.Context) {
	userID := middleware.GetUserID(c)
	groupID := middleware.GetGroupID(c)

	var req service.CreateShortLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	link, err := h.shortLinkService.Create(userID, groupID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"link":        link,
		"short_url":   h.defaultDomain + "/" + link.Code,
	})
}

func (h *ShortLinkHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	userID := middleware.GetUserID(c)
	groupID := middleware.GetGroupID(c)
	isAdmin := middleware.GetIsAdmin(c)

	resp, err := h.shortLinkService.List(page, pageSize, userID, groupID, isAdmin)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取短链列表失败"})
		return
	}

	c.JSON(http.StatusOK, resp)
}

func (h *ShortLinkHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的短链ID"})
		return
	}

	link, err := h.shortLinkService.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, link)
}

func (h *ShortLinkHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的短链ID"})
		return
	}

	var req service.UpdateShortLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	link, err := h.shortLinkService.Update(uint(id), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, link)
}

func (h *ShortLinkHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的短链ID"})
		return
	}

	if err := h.shortLinkService.Delete(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func (h *ShortLinkHandler) Redirect(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的短链代码"})
		return
	}

	link, err := h.shortLinkService.GetByCode(code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "短链不存在"})
		return
	}

	if !link.IsActive {
		c.JSON(http.StatusGone, gin.H{"error": "短链已失效"})
		return
	}

	h.shortLinkService.RecordVisit(link.ID, c.ClientIP(), c.Request.UserAgent(), c.Request.Referer())

	c.Redirect(http.StatusFound, link.TargetURL)
}
