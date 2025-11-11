package models

import (
	"time"

	"gorm.io/gorm"
)

// UserRole 用户角色枚举
type UserRole string

const (
	RoleSuperAdmin UserRole = "super_admin" // 超级管理员
	RoleAdmin      UserRole = "admin"       // 管理员
	RoleUser       UserRole = "user"        // 普通用户
)

type User struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Username  string         `json:"username" gorm:"uniqueIndex;not null;size:50;comment:用户名"`
	Password  string         `json:"-" gorm:"not null;size:255;comment:密码"`
	Avatar    string         `json:"avatar" gorm:"size:500;comment:头像URL"`
	Role      UserRole       `json:"role" gorm:"type:enum('super_admin','admin','user');default:'user';comment:用户角色"`
	LevelID   uint           `json:"level_id" gorm:"default:1;comment:用户层级ID"`
	AdminUserID *uint        `json:"admin_user_id" gorm:"index;comment:管理员用户ID（多对一关系）"`
	WechatPushToken string   `json:"wechat_push_token" gorm:"size:100;comment:微信推送Token（PushPlus）"`
	CreatedAt time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
	
	// 一对多关系
	Videos      []Video      `json:"videos,omitempty" gorm:"foreignKey:UserID"`
	Wallet      *Wallet      `json:"wallet,omitempty" gorm:"foreignKey:UserID"`
	Withdrawals []Withdrawal `json:"withdrawals,omitempty" gorm:"foreignKey:UserID"`
	Level       *UserLevel   `json:"level,omitempty" gorm:"foreignKey:LevelID"`
	
	// 多对一关系：管理员
	AdminUser *User `json:"admin_user,omitempty" gorm:"foreignKey:AdminUserID;constraint:OnDelete:SET NULL"`
	// 一对多关系：管理的用户（仅管理员有）
	ManagedUsers []User `json:"managed_users,omitempty" gorm:"foreignKey:AdminUserID"`
}

// IsAdmin 检查用户是否是管理员
func (u *User) IsAdmin() bool {
	return u.Role == RoleSuperAdmin || u.Role == RoleAdmin
}

// IsSuperAdmin 检查用户是否是超级管理员
func (u *User) IsSuperAdmin() bool {
	return u.Role == RoleSuperAdmin
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=20"`
	Password string `json:"password" binding:"required,min=6"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

