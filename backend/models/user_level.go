package models

import (
	"time"
)

// UserLevel 用户层级配置表
type UserLevel struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	Name            string    `json:"name" gorm:"not null;size:50;comment:层级名称"`
	Level           int       `json:"level" gorm:"not null;uniqueIndex;comment:层级等级（数字越大等级越高）"`
	UploadPoints    int       `json:"upload_points" gorm:"not null;default:1;comment:上传视频获得积分"`
	ApprovalPoints  int       `json:"approval_points" gorm:"not null;default:1;comment:视频审核通过获得积分"`
	Description     string    `json:"description" gorm:"type:text;comment:层级描述"`
	CreatedAt       time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt       time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}

// UserLevelRequest 创建/更新层级请求
type UserLevelRequest struct {
	Name           string `json:"name" binding:"required,min=2,max=50"`
	Level          int    `json:"level" binding:"required,min=1"`
	UploadPoints   int    `json:"upload_points" binding:"required,min=0"`
	ApprovalPoints int    `json:"approval_points" binding:"required,min=0"`
	Description    string `json:"description"`
}

// UpdateUserRoleRequest 更新用户角色和层级请求
type UpdateUserRoleRequest struct {
	UserID      uint     `json:"user_id" binding:"required"`
	Role        UserRole `json:"role" binding:"required,oneof=super_admin admin user"`
	LevelID     uint     `json:"level_id" binding:"required"`
	AdminUserID *uint    `json:"admin_user_id"` // 管理员用户ID（可选，用于设置用户的管理员）
}

