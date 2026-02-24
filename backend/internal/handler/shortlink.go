package handler

import (
	"net/http"
	"strconv"

	"gin-vue-demo/internal/middleware"
	"gin-vue-demo/internal/response"
	"gin-vue-demo/internal/service"

	"github.com/gin-gonic/gin"
)

type ShortLinkHandler struct {
	shortLinkService *service.ShortLinkService
	visitService     *service.VisitService
	defaultDomain    string
}

func NewShortLinkHandler(shortLinkService *service.ShortLinkService, visitService *service.VisitService, defaultDomain string) *ShortLinkHandler {
	return &ShortLinkHandler{
		shortLinkService: shortLinkService,
		visitService:     visitService,
		defaultDomain:    defaultDomain,
	}
}

func (h *ShortLinkHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	userID := middleware.GetUserID(c)
	groupID := middleware.GetGroupID(c)
	isAdmin := middleware.GetIsAdmin(c)
	isGroupAdmin := middleware.GetIsGroupAdmin(c)

	resp, err := h.shortLinkService.List(page, pageSize, userID, groupID, isAdmin, isGroupAdmin)
	if err != nil {
		response.InternalServerError(c, "获取短链列表失败", err)
		return
	}

	response.Success(c, resp)
}

func (h *ShortLinkHandler) Create(c *gin.Context) {
	var req service.CreateShortLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误", err)
		return
	}

	userID := middleware.GetUserID(c)
	groupID := middleware.GetGroupID(c)
	link, err := h.shortLinkService.Create(userID, groupID, req)
	if err != nil {
		response.BadRequest(c, "创建短链失败", err)
		return
	}

	// 获取短链的完整URL
	shortURL := h.defaultDomain + "/" + link.Code
	if link.DomainID > 0 {
		// 如果短链关联了域名，使用该域名
		domain, err := h.shortLinkService.GetDomainByID(link.DomainID)
		if err == nil && domain.IsActive {
			shortURL = domain.Domain + "/" + link.Code
		}
	} else {
		// 如果没有指定域名，尝试获取系统默认域名
		defaultDomain, err := h.shortLinkService.GetDefaultDomain()
		if err == nil && defaultDomain.IsActive {
			shortURL = defaultDomain.Domain + "/" + link.Code
		}
	}

	response.Success(c, gin.H{
		"link":        link,
		"short_url":   shortURL,
	})
}

func (h *ShortLinkHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "无效的短链ID", err)
		return
	}

	link, err := h.shortLinkService.GetByID(uint(id))
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, link)
}

func (h *ShortLinkHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "无效的短链ID", err)
		return
	}

	var req service.UpdateShortLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误", err)
		return
	}

	userID := middleware.GetUserID(c)
	groupID := middleware.GetGroupID(c)
	isAdmin := middleware.GetIsAdmin(c)
	isGroupAdmin := middleware.GetIsGroupAdmin(c)

	link, err := h.shortLinkService.UpdateWithPermission(uint(id), req, userID, isAdmin, isGroupAdmin, groupID)
	if err != nil {
		response.BadRequest(c, "更新短链失败", err)
		return
	}

	response.Success(c, link)
}

func (h *ShortLinkHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "无效的短链ID", err)
		return
	}

	userID := middleware.GetUserID(c)
	groupID := middleware.GetGroupID(c)
	isAdmin := middleware.GetIsAdmin(c)
	isGroupAdmin := middleware.GetIsGroupAdmin(c)

	err = h.shortLinkService.DeleteWithPermission(uint(id), userID, isAdmin, isGroupAdmin, groupID)
	if err != nil {
		response.BadRequest(c, "删除短链失败", err)
		return
	}

	response.Success(c, nil)
}

func (h *ShortLinkHandler) GetStats(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "无效的短链ID", err)
		return
	}

	stats, err := h.visitService.GetLinkStats(uint(id), 10)
	if err != nil {
		response.InternalServerError(c, "获取统计信息失败", err)
		return
	}

	response.Success(c, stats)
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
