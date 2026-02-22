package service

import (
	"errors"

	"gin-vue-demo/internal/config"
	"gin-vue-demo/internal/model"
	"gin-vue-demo/pkg/jwt"
	"gin-vue-demo/pkg/utils"

	"gorm.io/gorm"
)

type UserService struct {
	db  *gorm.DB
	jwt config.JWTConfig
}

func NewUserService(db *gorm.DB, jwt config.JWTConfig) *UserService {
	return &UserService{db: db, jwt: jwt}
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token string      `json:"token"`
	User  model.User  `json:"user"`
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Password string `json:"password" binding:"required,min=6"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
}

type UpdateUserRequest struct {
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

func (s *UserService) Login(req LoginRequest) (*LoginResponse, error) {
	var user model.User
	if err := s.db.Preload("Group").Where("username = ?", req.Username).First(&user).Error; err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	if !user.IsActive {
		return nil, errors.New("用户已被禁用")
	}

	if !utils.CheckPassword(req.Password, user.Password) {
		return nil, errors.New("用户名或密码错误")
	}

	groupID := uint(0)
	if user.Group != nil {
		groupID = user.Group.ID
	}

	token, err := jwt.GenerateToken(user.ID, user.Username, user.IsAdmin, groupID, s.jwt.Secret, s.jwt.ExpireTime)
	if err != nil {
		return nil, errors.New("生成令牌失败")
	}

	return &LoginResponse{Token: token, User: user}, nil
}

func (s *UserService) Register(req RegisterRequest) (*model.User, error) {
	var count int64
	s.db.Model(&model.User{}).Where("username = ?", req.Username).Count(&count)
	if count > 0 {
		return nil, errors.New("用户名已存在")
	}

	var defaultGroup model.UserGroup
	if err := s.db.Where("name = ?", "default").First(&defaultGroup).Error; err != nil {
		defaultGroup = model.UserGroup{
			Name:        "default",
			Description: "默认用户组",
			IsActive:    true,
		}
		s.db.Create(&defaultGroup)
	}

	user := model.User{
		Username: req.Username,
		Password: utils.HashPassword(req.Password),
		Nickname: req.Nickname,
		Email:    req.Email,
		GroupID:  defaultGroup.ID,
		IsActive: true,
		IsAdmin:  false,
	}

	if err := s.db.Create(&user).Error; err != nil {
		return nil, errors.New("创建用户失败")
	}

	return &user, nil
}

func (s *UserService) GetByID(id uint) (*model.User, error) {
	var user model.User
	if err := s.db.Preload("Group").First(&user, id).Error; err != nil {
		return nil, errors.New("用户不存在")
	}
	return &user, nil
}

func (s *UserService) UpdateProfile(id uint, req UpdateUserRequest) (*model.User, error) {
	user, err := s.GetByID(id)
	if err != nil {
		return nil, err
	}

	updates := map[string]interface{}{}
	if req.Nickname != "" {
		updates["nickname"] = req.Nickname
	}
	if req.Email != "" {
		updates["email"] = req.Email
	}

	if err := s.db.Model(user).Updates(updates).Error; err != nil {
		return nil, errors.New("更新用户信息失败")
	}

	return s.GetByID(id)
}

func (s *UserService) ChangePassword(id uint, req ChangePasswordRequest) error {
	user, err := s.GetByID(id)
	if err != nil {
		return err
	}

	if !utils.CheckPassword(req.OldPassword, user.Password) {
		return errors.New("原密码错误")
	}

	if err := s.db.Model(user).Update("password", utils.HashPassword(req.NewPassword)).Error; err != nil {
		return errors.New("修改密码失败")
	}

	return nil
}

func (s *UserService) List(page, pageSize int, isAdmin bool, groupID uint) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	query := s.db.Model(&model.User{}).Preload("Group")
	if !isAdmin {
		query = query.Where("group_id = ?", groupID)
	}

	query.Count(&total)
	if err := query.Offset((page - 1) * pageSize).Limit(pageSize).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (s *UserService) Update(id uint, req map[string]interface{}) error {
	return s.db.Model(&model.User{}).Where("id = ?", id).Updates(req).Error
}

func (s *UserService) Delete(id uint) error {
	return s.db.Delete(&model.User{}, id).Error
}
