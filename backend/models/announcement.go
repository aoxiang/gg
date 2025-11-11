package models

import (
	"time"
)

// AnnouncementStatus 公告状态枚举
type AnnouncementStatus string

const (
	AnnouncementStatusDraft   AnnouncementStatus = "draft"   // 草稿
	AnnouncementStatusPublished AnnouncementStatus = "published" // 已发布
	AnnouncementStatusArchived AnnouncementStatus = "archived" // 已归档
)

// Announcement 公告表模型
type Announcement struct {
	ID          uint                `json:"id" gorm:"primaryKey"`
	Title       string              `json:"title" gorm:"not null;size:200;comment:公告标题"`
	Content     string              `json:"content" gorm:"type:text;not null;comment:公告内容"`
	Status      AnnouncementStatus  `json:"status" gorm:"type:enum('draft','published','archived');default:'draft';comment:公告状态"`
	Priority    int                 `json:"priority" gorm:"default:0;comment:优先级(数字越大优先级越高)"`
	CreatedBy   uint                `json:"created_by" gorm:"not null;index;comment:创建者ID"`
	PublishedAt *time.Time          `json:"published_at" gorm:"comment:发布时间"`
	CreatedAt   time.Time           `json:"created_at" gorm:"autoCreateTime;comment:创建时间"`
	UpdatedAt   time.Time           `json:"updated_at" gorm:"autoUpdateTime;comment:更新时间"`
	
	// 多对一关系
	Creator User `json:"creator,omitempty" gorm:"foreignKey:CreatedBy;constraint:OnDelete:RESTRICT"`
}

// Validate 验证公告状态
func (s AnnouncementStatus) IsValid() bool {
	return s == AnnouncementStatusDraft || s == AnnouncementStatusPublished || s == AnnouncementStatusArchived
}

// AnnouncementRequest 公告请求结构
type AnnouncementRequest struct {
	Title    string              `json:"title" binding:"required,min=1,max=200"`
	Content  string              `json:"content" binding:"required,min=1"`
	Status   AnnouncementStatus  `json:"status" binding:"required,oneof=draft published archived"`
	Priority int                 `json:"priority"`
}

