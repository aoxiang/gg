package models

import (
	"time"
)

// AuditLogType 操作类型枚举
type AuditLogType string

const (
	AuditLogTypeWithdrawalRequest AuditLogType = "withdrawal_request" // 用户提现申请
	AuditLogTypeWithdrawalApprove AuditLogType = "withdrawal_approve" // 管理员审核通过提现
	AuditLogTypeWithdrawalReject  AuditLogType = "withdrawal_reject"  // 管理员拒绝提现
	AuditLogTypeVideoApprove      AuditLogType = "video_approve"      // 管理员审核通过视频
	AuditLogTypeVideoReject       AuditLogType = "video_reject"       // 管理员拒绝视频
)

// AuditLog 操作日志表模型
type AuditLog struct {
	ID          uint         `json:"id" gorm:"primaryKey"`
	Type        AuditLogType `json:"type" gorm:"type:varchar(50);not null;index;comment:操作类型"`
	UserID      uint         `json:"user_id" gorm:"not null;index;comment:用户ID（操作对象）"`
	OperatorID  *uint        `json:"operator_id" gorm:"index;comment:操作者ID（管理员）"`
	TargetID    uint         `json:"target_id" gorm:"not null;index;comment:目标ID（提现ID或视频ID）"`
	TargetType  string       `json:"target_type" gorm:"type:varchar(50);not null;comment:目标类型:withdrawal/video"`
	Action      string       `json:"action" gorm:"type:varchar(50);not null;comment:操作动作:request/approve/reject"`
	Description string       `json:"description" gorm:"type:text;comment:操作描述"`
	Details     string       `json:"details" gorm:"type:json;comment:详细信息(JSON格式)"`
	IPAddress   string       `json:"ip_address" gorm:"size:50;comment:IP地址"`
	CreatedAt   time.Time    `json:"created_at" gorm:"autoCreateTime;comment:创建时间"`
	
	// 关联关系
	User     User  `json:"user,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
	Operator *User `json:"operator,omitempty" gorm:"foreignKey:OperatorID;constraint:OnDelete:SET NULL"`
}

// Validate 验证操作类型
func (t AuditLogType) IsValid() bool {
	return t == AuditLogTypeWithdrawalRequest ||
		t == AuditLogTypeWithdrawalApprove ||
		t == AuditLogTypeWithdrawalReject ||
		t == AuditLogTypeVideoApprove ||
		t == AuditLogTypeVideoReject
}

