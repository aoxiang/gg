package models

import (
	"time"
)

// TaobaoAccount 淘宝账号表
type TaobaoAccount struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	AccountName     string    `json:"account_name" gorm:"not null;size:100;uniqueIndex;comment:淘宝账号名称"`
	Category        string    `json:"category" gorm:"not null;size:100;comment:类目"`
	Status          string    `json:"status" gorm:"type:enum('active','inactive');default:'active';comment:状态(active:启用,inactive:禁用)"`
	Description     string    `json:"description" gorm:"type:text;comment:描述"`
	DailyUploadLimit int     `json:"daily_upload_limit" gorm:"not null;default:5;comment:每日上传限制（每个用户每天最多上传的视频数量）"`
	AdminUserID     *uint     `json:"admin_user_id" gorm:"index;comment:管理员用户ID（多对一关系）"`
	CreatedAt       time.Time `json:"created_at" gorm:"autoCreateTime;comment:创建时间"`
	UpdatedAt       time.Time `json:"updated_at" gorm:"autoUpdateTime;comment:更新时间"`

	// 多对一关系：管理员
	AdminUser *User `json:"admin_user,omitempty" gorm:"foreignKey:AdminUserID;constraint:OnDelete:SET NULL"`
	// 多对多关系：一个淘宝账号可以被多个用户使用
	Users []User `json:"users,omitempty" gorm:"many2many:user_taobao_accounts;"`
}

// UserTaobaoAccount 用户-淘宝账号关联表
type UserTaobaoAccount struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	UserID          uint      `json:"user_id" gorm:"not null;index;comment:用户ID"`
	TaobaoAccountID uint      `json:"taobao_account_id" gorm:"not null;index;comment:淘宝账号ID"`
	CreatedAt       time.Time `json:"created_at" gorm:"autoCreateTime;comment:创建时间"`

	// 关联关系
	User          User          `json:"user,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	TaobaoAccount TaobaoAccount `json:"taobao_account,omitempty" gorm:"foreignKey:TaobaoAccountID;constraint:OnDelete:CASCADE"`

	// 唯一约束：一个用户不能重复分配同一个淘宝账号
	// 使用复合唯一索引确保同一用户不能重复分配同一账号
}

// TaobaoAccountRequest 淘宝账号请求结构
type TaobaoAccountRequest struct {
	AccountName     string `json:"account_name" binding:"required,min=1,max=100"`
	Category        string `json:"category" binding:"required,min=1,max=100"`
	Status          string `json:"status" binding:"required,oneof=active inactive"`
	Description     string `json:"description"`
	DailyUploadLimit *int  `json:"daily_upload_limit" binding:"omitempty,min=1,max=100"`
}

// UserTaobaoAccountRequest 用户-淘宝账号分配请求结构
type UserTaobaoAccountRequest struct {
	UserID           uint   `json:"user_id" binding:"required"`
	TaobaoAccountIDs []uint `json:"taobao_account_ids" binding:"required,min=1"`
}
