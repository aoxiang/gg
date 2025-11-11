package models

import (
	"time"
)

// PointsChangeType 积分变动类型枚举
type PointsChangeType string

const (
	PointsChangeTypeVideoApprove   PointsChangeType = "video_approve"   // 视频审核通过
	PointsChangeTypeWithdrawal     PointsChangeType = "withdrawal"      // 提现扣除
	PointsChangeTypeWithdrawalBack PointsChangeType = "withdrawal_back" // 提现退回
	PointsChangeTypeManualAdd      PointsChangeType = "manual_add"      // 管理员手动添加
	PointsChangeTypeManualDeduct   PointsChangeType = "manual_deduct"   // 管理员手动扣除
)

// PointsRecord 积分记录表模型
type PointsRecord struct {
	ID            uint             `json:"id" gorm:"primaryKey"`
	UserID        uint             `json:"user_id" gorm:"not null;index;comment:用户ID"`
	ChangeType    PointsChangeType `json:"change_type" gorm:"type:varchar(50);not null;index;comment:变动类型"`
	Points        int              `json:"points" gorm:"not null;comment:积分变动数量（正数为增加，负数为减少）"`
	BalanceBefore int              `json:"balance_before" gorm:"not null;comment:变动前余额"`
	BalanceAfter  int              `json:"balance_after" gorm:"not null;comment:变动后余额"`
	Description   string           `json:"description" gorm:"type:text;comment:变动描述"`
	RelatedID     *uint            `json:"related_id" gorm:"index;comment:关联ID（视频ID或提现ID）"`
	RelatedType   string           `json:"related_type" gorm:"type:varchar(50);comment:关联类型:video/withdrawal"`
	CreatedAt     time.Time        `json:"created_at" gorm:"autoCreateTime;comment:创建时间"`
	
	// 关联关系
	User User `json:"user,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
}

// Validate 验证积分变动类型
func (t PointsChangeType) IsValid() bool {
	return t == PointsChangeTypeVideoApprove ||
		t == PointsChangeTypeWithdrawal ||
		t == PointsChangeTypeWithdrawalBack ||
		t == PointsChangeTypeManualAdd ||
		t == PointsChangeTypeManualDeduct
}

