// Package service 包含用户相关的业务逻辑处理
// 提供用户注册、登录、信息管理等功能
// 处理用户服务层的业务逻辑，与数据访问层和控制器层分离
package service

import (
	"errors"

	"gin-vue-demo/internal/config"
	"gin-vue-demo/internal/model"
	"gin-vue-demo/pkg/jwt"
	"gin-vue-demo/pkg/utils"

	"gorm.io/gorm"
)

// UserService 用户服务结构体，封装用户相关的业务逻辑
// 负责处理所有用户相关的业务规则和流程
type UserService struct {
	db  *gorm.DB         // 数据库连接实例
	jwt config.JWTConfig // JWT配置信息，用于生成和验证令牌
}

// NewUserService 创建新的UserService实例
// 参数:
//   - db: GORM数据库连接实例
//   - jwt: JWT配置信息
// 返回:
//   - *UserService: 新创建的用户服务实例
func NewUserService(db *gorm.DB, jwt config.JWTConfig) *UserService {
	return &UserService{db: db, jwt: jwt}
}

// LoginRequest 登录请求参数结构体
// 用于接收用户登录时提交的表单数据
type LoginRequest struct {
	Username string `json:"username" binding:"required"` // 用户名，必填字段
	Password string `json:"password" binding:"required"` // 密码，必填字段
}

// LoginResponse 登录响应结构体
// 用于返回登录成功后的用户信息和认证令牌
type LoginResponse struct {
	Token string     `json:"token"` // JWT认证令牌
	User  model.User `json:"user"`  // 完整的用户信息
}

// RegisterRequest 注册请求参数结构体
// 用于接收新用户注册时提交的信息
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"` // 用户名，3-50字符，必填
	Password string `json:"password" binding:"required,min=6"`        // 密码，至少6位，必填
	Nickname string `json:"nickname"`                                 // 昵称，可选
	Email    string `json:"email"`                                    // 邮箱，可选
}

// UpdateUserRequest 更新用户信息请求参数结构体
// 用于接收用户更新个人资料的请求
type UpdateUserRequest struct {
	Nickname string `json:"nickname"` // 昵称，可选更新
	Email    string `json:"email"`    // 邮箱，可选更新
}

// ChangePasswordRequest 修改密码请求参数结构体
// 用于接收用户修改密码的请求
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"` // 原密码，必填
	NewPassword string `json:"new_password" binding:"required,min=6"` // 新密码，至少6位，必填
}

// Login 用户登录业务逻辑
// 处理用户身份验证并生成JWT令牌
// 流程:
// 1. 根据用户名查找用户
// 2. 验证账户是否激活
// 3. 验证密码是否正确
// 4. 生成JWT令牌
// 5. 返回用户信息和令牌
// 参数:
//   - req: 登录请求参数
// 返回:
//   - *LoginResponse: 登录成功响应，包含令牌和用户信息
//   - error: 错误信息（如果有的话）
func (s *UserService) Login(req LoginRequest) (*LoginResponse, error) {
	var user model.User
	// 查找用户并预加载用户组信息
	if err := s.db.Preload("Group").Where("username = ?", req.Username).First(&user).Error; err != nil {
		return nil, errors.New("账户信息错误")
	}

	// 检查账户是否激活
	if !user.IsActive {
		return nil, errors.New("账户信息错误")
	}

	// 验证密码
	if !utils.CheckPassword(req.Password, user.Password) {
		return nil, errors.New("账户信息错误")
	}

	// 获取用户组ID
	groupID := uint(0)
	if user.Group != nil {
		groupID = user.Group.ID
	}

	// 生成JWT令牌
	token, err := jwt.GenerateToken(user.ID, user.Username, user.IsAdmin, user.IsGroupAdmin, groupID, s.jwt.Secret, s.jwt.ExpireTime)
	if err != nil {
		return nil, errors.New("生成令牌失败")
	}

	return &LoginResponse{Token: token, User: user}, nil
}

// Register 用户注册业务逻辑
// 系统管理员或初始化时创建新普通用户
// 流程:
// 1. 检查用户名是否已存在
// 2. 获取或创建默认用户组
// 3. 创建新用户（普通用户，非管理员）
// 参数:
//   - req: 注册请求参数
// 返回:
//   - *model.User: 创建成功的用户对象
//   - error: 错误信息（如果有的话）
func (s *UserService) Register(req RegisterRequest) (*model.User, error) {
	var count int64
	// 检查用户名是否已存在
	s.db.Model(&model.User{}).Where("username = ?", req.Username).Count(&count)
	if count > 0 {
		return nil, errors.New("用户名已存在")
	}

	var defaultGroup model.UserGroup
	// 查找默认用户组，如果不存在则创建
	if err := s.db.Where("name = ?", "default").First(&defaultGroup).Error; err != nil {
		defaultGroup = model.UserGroup{
			Name:        "default",
			Description: "默认用户组",
			IsActive:    true,
		}
		s.db.Create(&defaultGroup)
	}

	// 创建用户对象
	user := model.User{
		Username:       req.Username,
		Password:       utils.HashPassword(req.Password),
		Nickname:       req.Nickname,
		Email:          req.Email,
		GroupID:        defaultGroup.ID,
		IsActive:       true,
		IsAdmin:        false,
		IsGroupAdmin:   false,
	}

	// 保存到数据库
	if err := s.db.Create(&user).Error; err != nil {
		return nil, errors.New("创建用户失败")
	}

	return &user, nil
}

// CreateGroupUser 组管理员创建用户（只能创建普通用户）
// CreateGroupUser 组管理员创建本组用户
// 组管理员只能创建本组内的普通用户
// 流程:
// 1. 检查用户名是否已存在
// 2. 创建新用户并分配到指定用户组
// 参数:
//   - req: 注册请求参数
//   - groupID: 目标用户组ID
// 返回:
//   - *model.User: 创建成功的用户对象
//   - error: 错误信息（如果有的话）
func (s *UserService) CreateGroupUser(req RegisterRequest, groupID uint) (*model.User, error) {
	var count int64
	// 检查用户名是否已存在
	s.db.Model(&model.User{}).Where("username = ?", req.Username).Count(&count)
	if count > 0 {
		return nil, errors.New("用户名已存在")
	}

	// 创建用户对象
	user := model.User{
		Username:       req.Username,
		Password:       utils.HashPassword(req.Password),
		Nickname:       req.Nickname,
		Email:          req.Email,
		GroupID:        groupID,
		IsActive:       true,
		IsAdmin:        false,
		IsGroupAdmin:   false,
	}

	// 保存到数据库
	if err := s.db.Create(&user).Error; err != nil {
		return nil, errors.New("创建用户失败")
	}

	return &user, nil
}

// GetByID 根据ID获取用户信息
// 查询用户详情并预加载关联的用户组信息
// 参数:
//   - id: 用户ID
// 返回:
//   - *model.User: 用户对象
//   - error: 错误信息（如果用户不存在）
func (s *UserService) GetByID(id uint) (*model.User, error) {
	var user model.User
	// 查询用户并预加载用户组信息
	if err := s.db.Preload("Group").First(&user, id).Error; err != nil {
		return nil, errors.New("用户不存在")
	}
	return &user, nil
}

// UpdateProfile 更新用户个人资料
// 允许用户更新自己的昵称和邮箱信息
// 参数:
//   - id: 用户ID
//   - req: 更新请求参数
// 返回:
//   - *model.User: 更新后的用户对象
//   - error: 错误信息（如果更新失败）
func (s *UserService) UpdateProfile(id uint, req UpdateUserRequest) (*model.User, error) {
	user, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	// 构建更新字段
	updates := make(map[string]interface{})
	if req.Nickname != "" {
		updates["nickname"] = req.Nickname
	}
	if req.Email != "" {
		updates["email"] = req.Email
	}

	// 如果没有需要更新的字段，直接返回原用户信息
	if len(updates) == 0 {
		return user, nil
	}

	// 执行更新操作
	if err := s.db.Model(user).Updates(updates).Error; err != nil {
		return nil, errors.New("更新用户信息失败")
	}

	// 返回更新后的用户信息
	return s.GetByID(id)
}

// ChangePassword 修改用户密码
// 需要验证原密码正确性
// 流程:
// 1. 验证用户存在
// 2. 验证原密码是否正确
// 3. 更新为新密码
// 参数:
//   - id: 用户ID
//   - req: 修改密码请求参数
// 返回:
//   - error: 错误信息（如果验证失败或更新失败）
func (s *UserService) ChangePassword(id uint, req ChangePasswordRequest) error {
	user, err := s.GetByID(id)
	if err != nil {
		return err
	}

	// 验证原密码
	if !utils.CheckPassword(req.OldPassword, user.Password) {
		return errors.New("原密码错误")
	}

	// 更新密码
	newPasswordHash := utils.HashPassword(req.NewPassword)
	if err := s.db.Model(user).Update("password", newPasswordHash).Error; err != nil {
		return errors.New("修改密码失败")
	}

	return nil
}

// List 分页获取用户列表
// 根据用户权限过滤数据：
// - 系统管理员：查看所有用户
// - 组管理员：查看本组用户
// - 普通用户：查看自己（但此方法通常不被普通用户调用）
// 参数:
//   - page: 页码
//   - pageSize: 每页数量
//   - isAdmin: 是否为系统管理员
//   - isGroupAdmin: 是否为组管理员
//   - groupID: 当前用户组ID
//   - currentUserID: 当前用户ID
// 返回:
//   - []model.User: 用户列表
//   - int64: 总记录数
//   - error: 错误信息
func (s *UserService) List(page, pageSize int, isAdmin bool, isGroupAdmin bool, groupID uint, currentUserID uint) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	// 构建查询
	query := s.db.Model(&model.User{}).Preload("Group")

	// 根据权限设置查询条件
	if !isAdmin && !isGroupAdmin {
		// 普通用户只能看到自己
		query = query.Where("id = ?", currentUserID)
	} else if !isAdmin && isGroupAdmin {
		// 组管理员只能看到本组用户
		query = query.Where("group_id = ?", groupID)
	}
	// 系统管理员可以看到所有用户，无需额外条件

	// 获取总数
	query.Count(&total)

	// 分页查询
	if err := query.
		Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// Update 更新用户信息（管理员专用）
// 直接更新指定字段，不进行权限检查
// 参数:
//   - id: 用户ID
//   - req: 更新字段映射
// 返回:
//   - error: 错误信息
func (s *UserService) Update(id uint, req map[string]interface{}) error {
	if len(req) == 0 {
		return nil
	}
	
	return s.db.Model(&model.User{}).Where("id = ?", id).Updates(req).Error
}

// Delete 删除用户（管理员专用）
// 执行软删除操作
// 参数:
//   - id: 用户ID
// 返回:
//   - error: 错误信息
func (s *UserService) Delete(id uint) error {
	return s.db.Delete(&model.User{}, id).Error
}

// UpdateWithPermission 带权限检查的用户信息更新
// 根据调用者权限决定可更新的字段范围和目标用户
// 参数:
//   - id: 目标用户ID
//   - req: 更新字段映射
//   - isAdmin: 调用者是否为系统管理员
//   - isGroupAdmin: 调用者是否为组管理员
//   - groupID: 调用者所在用户组ID
// 返回:
//   - error: 错误信息
func (s *UserService) UpdateWithPermission(id uint, req map[string]interface{}, isAdmin bool, isGroupAdmin bool, groupID uint) error {
	if len(req) == 0 {
		return nil
	}

	// 检查目标用户是否存在
	var user model.User
	if err := s.db.Select("id", "is_admin", "group_id").Where("id = ?", id).First(&user).Error; err != nil {
		return errors.New("用户不存在")
	}

	// 系统管理员保护：禁止通过API修改系统管理员用户
	if user.IsAdmin {
		return errors.New("系统管理员用户不能通过API修改，请在数据库中手动操作")
	}

	// 权限检查
	if !isAdmin {
		if !isGroupAdmin {
			return errors.New("没有权限")
		}
		// 组管理员只能管理自己组内的用户
		if user.GroupID != groupID {
			return errors.New("只能管理本组用户")
		}
		// 组管理员不能修改敏感字段
		delete(req, "is_admin")
		delete(req, "is_group_admin")
		delete(req, "group_id")
	} else {
		// 系统管理员特殊检查：确保不会移除最后一个系统管理员
		if newIsAdmin, ok := req["is_admin"]; ok {
			if newIsAdmin == false || newIsAdmin == "false" {
				// 检查是否还有其他系统管理员
				var adminCount int64
				s.db.Model(&model.User{}).Where("is_admin = true AND id != ?", id).Count(&adminCount)
				if adminCount == 0 {
					return errors.New("必须至少保留一个系统管理员账户")
				}
			}
		}
	}

	// 执行更新
	return s.db.Model(&model.User{}).Where("id = ?", id).Updates(req).Error
}

// DeleteWithPermission 带权限检查的用户删除
// 根据调用者权限决定是否允许删除目标用户
// 参数:
//   - id: 目标用户ID
//   - isAdmin: 调用者是否为系统管理员
//   - isGroupAdmin: 调用者是否为组管理员
//   - groupID: 调用者所在用户组ID
// 返回:
//   - error: 错误信息
func (s *UserService) DeleteWithPermission(id uint, isAdmin bool, isGroupAdmin bool, groupID uint) error {
	// 检查目标用户是否存在
	var user model.User
	if err := s.db.Select("id", "is_admin", "group_id").Where("id = ?", id).First(&user).Error; err != nil {
		return errors.New("用户不存在")
	}

	// 系统管理员保护：禁止通过API删除系统管理员用户
	if user.IsAdmin {
		return errors.New("系统管理员用户不能通过API删除，请在数据库中手动操作")
	}

	// 权限检查
	if !isAdmin {
		if !isGroupAdmin {
			return errors.New("没有权限")
		}
		// 组管理员只能管理自己组内的用户
		if user.GroupID != groupID {
			return errors.New("只能管理本组用户")
		}
	} else {
		// 系统管理员特殊检查：确保不会删除最后一个系统管理员
		if user.IsAdmin {
			var adminCount int64
			s.db.Model(&model.User{}).Where("is_admin = true").Count(&adminCount)
			if adminCount <= 1 {
				return errors.New("必须至少保留一个系统管理员账户")
			}
		}
	}

	// 执行删除
	return s.db.Where("id = ?", id).Delete(&model.User{}).Error
}

// CreateAdminUser 创建系统管理员用户
// 用于系统初始化时创建第一个管理员账户
// 流程:
// 1. 检查用户名是否已存在
// 2. 创建或获取管理员组
// 3. 创建管理员用户
// 参数:
//   - username: 用户名
//   - password: 密码
//   - nickname: 昵称
//   - email: 邮箱
// 返回:
//   - *model.User: 创建成功的管理员用户对象
//   - error: 错误信息
func (s *UserService) CreateAdminUser(username, password, nickname, email string) (*model.User, error) {
	// 检查用户名是否已存在
	var existingUser model.User
	if err := s.db.Where("username = ?", username).First(&existingUser).Error; err == nil {
		return nil, errors.New("用户名已存在")
	}

	// 创建或获取管理员组
	var adminGroup model.UserGroup
	if err := s.db.Where("name = ?", "admin").First(&adminGroup).Error; err != nil {
		adminGroup = model.UserGroup{
			Name:        "admin",
			Description: "管理员组",
			IsActive:    true,
		}
		if err := s.db.Create(&adminGroup).Error; err != nil {
			return nil, errors.New("创建管理员组失败")
		}
	}

	// 创建管理员用户
	user := model.User{
		Username:       username,
		Password:       utils.HashPassword(password),
		Nickname:       nickname,
		Email:          email,
		GroupID:        adminGroup.ID,
		IsActive:       true,
		IsAdmin:        true,
		IsGroupAdmin:   false,
	}

	if err := s.db.Create(&user).Error; err != nil {
		return nil, errors.New("创建管理员用户失败")
	}

	return &user, nil
}
