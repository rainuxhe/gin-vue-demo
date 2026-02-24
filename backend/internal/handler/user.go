package handler

import (
	"net/http"
	"strconv"

	"gin-vue-demo/internal/response"
	"gin-vue-demo/internal/service"
	"github.com/gin-gonic/gin"
)

// UserHandler 用户处理器
type UserHandler struct {
	userService *service.UserService
}

// NewUserHandler 创建用户处理器实例
func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// Login 登录接口
//
//	@Summary 用户登录
//	@Description 用户登录获取JWT令牌
//	@Tags auth
//	@Accept json
//	@Produce json
//	@Param request body service.LoginRequest true "登录请求"
//	@Success 200 {object} service.LoginResponse "成功响应"
//	@Failure 400 {object} map[string]interface{} "请求参数错误"
//	@Failure 401 {object} map[string]interface{} "认证失败"
//	@Router /auth/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var req service.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误", err)
		return
	}

	resp, err := h.userService.Login(req)
	if err != nil {
		response.Unauthorized(c, "账户信息错误")
		return
	}

	response.Success(c, resp)
}

// GetCurrent 获取当前用户信息
//
//	@Summary 获取当前用户信息
//	@Description 获取当前登录用户的信息
//	@Tags user
//	@Accept json
//	@Produce json
//	@Security ApiKeyAuth
//	@Success 200 {object} model.User "用户信息"
//	@Failure 401 {object} map[string]interface{} "未授权"
//	@Router /user [get]
func (h *UserHandler) GetCurrent(c *gin.Context) {
	userID, _ := c.Get("user_id")
	user, err := h.userService.GetByID(userID.(uint))
	if err != nil {
		response.Unauthorized(c, "用户不存在")
		return
	}

	response.Success(c, user)
}

// Register 注册用户（管理员专用）
//
//	@Summary 管理员注册用户
//	@Description 管理员创建新用户
//	@Tags admin
//	@Accept json
//	@Produce json
//	@Security ApiKeyAuth
//	@Param request body service.RegisterRequest true "注册请求"
//	@Success 200 {object} model.User "创建的用户"
//	@Failure 400 {object} map[string]interface{} "请求参数错误"
//	@Failure 401 {object} map[string]interface{} "未授权"
//	@Failure 403 {object} map[string]interface{} "权限不足"
//	@Router /admin/users [post]
func (h *UserHandler) Register(c *gin.Context) {
	var req service.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误", err)
		return
	}

	user, err := h.userService.Register(req)
	if err != nil {
		response.InternalServerError(c, "注册失败", err)
		return
	}

	response.Success(c, user)
}

// ListUsers 获取用户列表（管理员专用）
//
//	@Summary 获取用户列表
//	@Description 管理员获取所有用户列表
//	@Tags admin
//	@Accept json
//	@Produce json
//	@Security ApiKeyAuth
//	@Param page query int false "页码" default(1)
//	@Param page_size query int false "每页数量" default(10)
//	@Success 200 {object} service.UserListResponse "用户列表"
//	@Failure 401 {object} map[string]interface{} "未授权"
//	@Failure 403 {object} map[string]interface{} "权限不足"
//	@Router /admin/users [get]
func (h *UserHandler) ListUsers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	users, total, err := h.userService.List(page, pageSize, true, false, 0, 0)
	if err != nil {
		response.InternalServerError(c, "获取用户列表失败", err)
		return
	}

	response.Success(c, gin.H{"total": total, "list": users, "hasMore": total > int64(page*pageSize)})
}

// UpdateUser 更新用户信息
//
//	@Summary 更新用户信息
//	@Description 更新指定用户的信息
//	@Tags admin
//	@Accept json
//	@Produce json
//	@Security ApiKeyAuth
//	@Param id path int true "用户ID"
//	@Param request body service.UpdateUserRequest true "更新请求"
//	@Success 200 {object} model.User "更新后的用户"
//	@Failure 400 {object} map[string]interface{} "请求参数错误"
//	@Failure 401 {object} map[string]interface{} "未授权"
//	@Failure 403 {object} map[string]interface{} "权限不足"
//	@Failure 404 {object} map[string]interface{} "用户不存在"
//	@Router /admin/users/{id} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
	var req service.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 转换为map[string]interface{}
	updateMap := make(map[string]interface{})
	if req.Nickname != "" {
		updateMap["nickname"] = req.Nickname
	}
	if req.Email != "" {
		updateMap["email"] = req.Email
	}

	err := h.userService.Update(uint(id), updateMap)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 返回更新后的用户
	user, _ := h.userService.GetByID(uint(id))
	c.JSON(http.StatusOK, user)
}

// DeleteUser 删除用户
//
//	@Summary 删除用户
//	@Description 删除指定用户
//	@Tags admin
//	@Accept json
//	@Produce json
//	@Security ApiKeyAuth
//	@Param id path int true "用户ID"
//	@Success 200 {object} map[string]interface{} "删除成功"
//	@Failure 401 {object} map[string]interface{} "未授权"
//	@Failure 403 {object} map[string]interface{} "权限不足"
//	@Failure 404 {object} map[string]interface{} "用户不存在"
//	@Router /admin/users/{id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	err := h.userService.Delete(uint(id))
	if err != nil {
		response.InternalServerError(c, "删除用户失败", err)
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}

// ChangePassword 修改密码
//
//	@Summary 修改密码
//	@Description 修改当前用户的密码
//	@Tags user
//	@Accept json
//	@Produce json
//	@Security ApiKeyAuth
//	@Param request body service.ChangePasswordRequest true "修改密码请求"
//	@Success 200 {object} map[string]interface{} "修改成功"
//	@Failure 400 {object} map[string]interface{} "请求参数错误"
//	@Failure 401 {object} map[string]interface{} "未授权"
//	@Failure 403 {object} map[string]interface{} "旧密码错误"
//	@Router /user/change-password [post]
func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var req service.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误", err)
		return
	}

	err := h.userService.ChangePassword(userID.(uint), req)
	if err != nil {
		response.Forbidden(c, "旧密码错误")
		return
	}

	response.SuccessWithMessage(c, "密码修改成功", nil)
}

// RegisterGroupUser 组管理员注册用户
//
//	@Summary 组管理员注册用户
//	@Description 组管理员创建本组普通用户
//	@Tags group-admin
//	@Accept json
//	@Produce json
//	@Security ApiKeyAuth
//	@Param request body service.RegisterRequest true "注册请求"
//	@Success 200 {object} model.User "创建的用户"
//	@Failure 400 {object} map[string]interface{} "请求参数错误"
//	@Failure 401 {object} map[string]interface{} "未授权"
//	@Failure 403 {object} map[string]interface{} "权限不足"
//	@Router /group-admin/users [post]
func (h *UserHandler) RegisterGroupUser(c *gin.Context) {
	groupID, _ := c.Get("group_id")

	var req service.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误", err)
		return
	}

	user, err := h.userService.CreateGroupUser(req, groupID.(uint))
	if err != nil {
		response.InternalServerError(c, "创建用户失败", err)
		return
	}

	response.Success(c, user)
}

// ListGroupUsers 获取组内用户列表
//
//	@Summary 获取组内用户列表
//	@Description 组管理员获取本组用户列表
//	@Tags group-admin
//	@Accept json
//	@Produce json
//	@Security ApiKeyAuth
//	@Param page query int false "页码" default(1)
//	@Param page_size query int false "每页数量" default(10)
//	@Success 200 {object} service.UserListResponse "用户列表"
//	@Failure 401 {object} map[string]interface{} "未授权"
//	@Failure 403 {object} map[string]interface{} "权限不足"
//	@Router /group-admin/users [get]
func (h *UserHandler) ListGroupUsers(c *gin.Context) {
	groupID, _ := c.Get("group_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	users, total, err := h.userService.List(page, pageSize, false, true, groupID.(uint), 0)
	if err != nil {
		response.InternalServerError(c, "获取用户列表失败", err)
		return
	}

	response.Success(c, gin.H{"total": total, "list": users, "hasMore": total > int64(page*pageSize)})
}

// UpdateGroupUser 更新组内用户信息
//
//	@Summary 更新组内用户信息
//	@Description 组管理员更新本组用户信息
//	@Tags group-admin
//	@Accept json
//	@Produce json
//	@Security ApiKeyAuth
//	@Param id path int true "用户ID"
//	@Param request body service.UpdateUserRequest true "更新请求"
//	@Success 200 {object} model.User "更新后的用户"
//	@Failure 400 {object} map[string]interface{} "请求参数错误"
//	@Failure 401 {object} map[string]interface{} "未授权"
//	@Failure 403 {object} map[string]interface{} "权限不足"
//	@Failure 404 {object} map[string]interface{} "用户不存在"
//	@Router /group-admin/users/{id} [put]
func (h *UserHandler) UpdateGroupUser(c *gin.Context) {
	groupID, _ := c.Get("group_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	var req service.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求参数错误", err)
		return
	}

	updateMap := make(map[string]interface{})
	if req.Nickname != "" {
		updateMap["nickname"] = req.Nickname
	}
	if req.Email != "" {
		updateMap["email"] = req.Email
	}

	err := h.userService.UpdateWithPermission(uint(id), updateMap, false, true, groupID.(uint))
	if err != nil {
		response.InternalServerError(c, "更新用户失败", err)
		return
	}

	user, _ := h.userService.GetByID(uint(id))
	response.Success(c, user)
}

// DeleteGroupUser 删除组内用户
//
//	@Summary 删除组内用户
//	@Description 组管理员删除本组用户
//	@Tags group-admin
//	@Accept json
//	@Produce json
//	@Security ApiKeyAuth
//	@Param id path int true "用户ID"
//	@Success 200 {object} map[string]interface{} "删除成功"
//	@Failure 401 {object} map[string]interface{} "未授权"
//	@Failure 403 {object} map[string]interface{} "权限不足"
//	@Failure 404 {object} map[string]interface{} "用户不存在"
//	@Router /group-admin/users/{id} [delete]
func (h *UserHandler) DeleteGroupUser(c *gin.Context) {
	groupID, _ := c.Get("group_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 64)

	err := h.userService.DeleteWithPermission(uint(id), false, true, groupID.(uint))
	if err != nil {
		response.InternalServerError(c, "删除用户失败", err)
		return
	}

	response.SuccessWithMessage(c, "删除成功", nil)
}