package models

import (
	"time"
)

// VideoStatus 视频状态枚举
type VideoStatus string

const (
	VideoStatusPending   VideoStatus = "pending"   // 待处理
	VideoStatusProcessing VideoStatus = "processing" // 审核中
	VideoStatusApproved  VideoStatus = "approved"  // 审核成功
	VideoStatusRejected  VideoStatus = "rejected"  // 审核失败
)

// Video 视频表模型
type Video struct {
	ID          uint        `json:"id" gorm:"primaryKey"`
	UserID      uint        `json:"user_id" gorm:"not null;index;comment:用户ID"`
	Title       string      `json:"title" gorm:"not null;size:200;comment:视频标题"`
	Description string      `json:"description" gorm:"type:text;comment:视频描述"`
	ProductID   string      `json:"product_id" gorm:"not null;size:100;index;comment:商品ID"`
	FilePath    string      `json:"file_path" gorm:"not null;size:500;comment:文件路径"`
	FileSize    int64       `json:"file_size" gorm:"not null;default:0;comment:文件大小(字节)"`
	MD5         *string     `json:"md5" gorm:"size:32;uniqueIndex;comment:文件MD5值"`
	Status      VideoStatus `json:"status" gorm:"type:enum('pending','processing','approved','rejected');default:'pending';comment:审核状态"`
	ProcessingToolID string `json:"processing_tool_id" gorm:"size:100;index;comment:正在处理的工具ID"`
	ProcessingToolName string `json:"processing_tool_name" gorm:"size:200;comment:正在处理的工具名称"`
	ProcessingStartedAt *time.Time `json:"processing_started_at" gorm:"comment:开始处理时间"`
	ContentID *string `json:"content_id" gorm:"size:200;index;comment:第三方工具返回的内容ID"`
	TaobaoAccountID *uint        `json:"taobao_account_id" gorm:"index;comment:淘宝账号ID"`
	CreatedAt   time.Time   `json:"created_at" gorm:"autoCreateTime;comment:创建时间"`
	
	// 多对一关系
	User User `json:"user,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	TaobaoAccount *TaobaoAccount `json:"taobao_account,omitempty" gorm:"foreignKey:TaobaoAccountID;constraint:OnDelete:SET NULL"`
}

// Validate 验证视频状态
func (s VideoStatus) IsValid() bool {
	return s == VideoStatusPending || s == VideoStatusProcessing || s == VideoStatusApproved || s == VideoStatusRejected
}

type VideoUploadRequest struct {
	Title          string `form:"title" binding:"required"`
	ProductID      string `form:"product_id" binding:"required"`
	TaobaoAccountID *uint  `form:"taobao_account_id"`
}

