package models

import (
	"time"
)

// Wallet 钱包表模型
type Wallet struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	UserID        uint      `json:"user_id" gorm:"uniqueIndex;not null;comment:用户ID"`
	Balance       int       `json:"balance" gorm:"not null;default:0;comment:积分余额"`
	TotalEarn     float64   `json:"total_earn" gorm:"not null;default:0;comment:累计收益(元)"`
	RealName      string    `json:"real_name" gorm:"size:50;comment:真实姓名"`
	AlipayAccount string    `json:"alipay_account" gorm:"size:100;comment:支付宝账号"`
	AlipayQRCode  string    `json:"alipay_qr_code" gorm:"size:500;comment:支付宝收款码URL"`
	WechatAccount string    `json:"wechat_account" gorm:"size:100;comment:微信账号"`
	WechatQRCode  string    `json:"wechat_qr_code" gorm:"size:500;comment:微信收款码URL"`
	CreatedAt     time.Time `json:"created_at" gorm:"autoCreateTime;comment:创建时间"`
	UpdatedAt     time.Time `json:"updated_at" gorm:"autoUpdateTime;comment:更新时间"`
	
	// 多对一关系
	User User `json:"user,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
}

// UpdatePaymentInfoRequest 更新支付信息请求
type UpdatePaymentInfoRequest struct {
	RealName      string `json:"real_name" binding:"required,min=2,max=50"`
	AlipayAccount string `json:"alipay_account"`
	AlipayQRCode  string `json:"alipay_qr_code"`
	WechatAccount string `json:"wechat_account"`
	WechatQRCode  string `json:"wechat_qr_code"`
}

// GetBalanceInYuan 获取余额对应的金额（10积分=0.1元，100积分=1元）
func (w *Wallet) GetBalanceInYuan() float64 {
	return float64(w.Balance) * 0.01
}

// WithdrawalStatus 提现状态枚举
type WithdrawalStatus string

const (
	WithdrawalStatusPending      WithdrawalStatus = "pending"       // 待处理（管理员审核）
	WithdrawalStatusWaitingPayment WithdrawalStatus = "waiting_payment" // 待打款（管理员审核通过，等待超级管理员打款）
	WithdrawalStatusCompleted    WithdrawalStatus = "completed"     // 打款完成（超级管理员已打款）
	WithdrawalStatusRejected    WithdrawalStatus = "rejected"      // 已拒绝
)

// PaymentMethod 支付方式枚举
type PaymentMethod string

const (
	PaymentAlipay PaymentMethod = "alipay" // 支付宝
	PaymentWechat PaymentMethod = "wechat" // 微信
)

// Withdrawal 提现表模型
type Withdrawal struct {
	ID             uint             `json:"id" gorm:"primaryKey"`
	UserID         uint             `json:"user_id" gorm:"not null;index;comment:用户ID"`
	Amount         float64          `json:"amount" gorm:"not null;default:0;comment:提现金额(元)"`
	Points         int              `json:"points" gorm:"not null;default:0;comment:消耗积分"`
	RealName       string           `json:"real_name" gorm:"size:50;comment:真实姓名"`
	PaymentMethod  string           `json:"payment_method" gorm:"size:20;comment:支付方式:alipay/wechat"`
	PaymentAccount string           `json:"payment_account" gorm:"size:100;comment:支付账号"`
	PaymentQRCode  string           `json:"payment_qr_code" gorm:"size:500;comment:收款码URL"`
	Status         WithdrawalStatus `json:"status" gorm:"type:enum('pending','waiting_payment','completed','rejected');default:'pending';comment:提现状态"`
	RejectReason   string           `json:"reject_reason" gorm:"type:text;comment:拒绝原因"`
	CreatedAt      time.Time        `json:"created_at" gorm:"autoCreateTime;comment:创建时间"`
	UpdatedAt      time.Time        `json:"updated_at" gorm:"autoUpdateTime;comment:更新时间"`
	
	// 多对一关系
	User User `json:"user,omitempty" gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE"`
}

// Validate 验证提现状态
func (s WithdrawalStatus) IsValid() bool {
	return s == WithdrawalStatusPending || 
		s == WithdrawalStatusWaitingPayment || 
		s == WithdrawalStatusCompleted || 
		s == WithdrawalStatusRejected
}

// WithdrawalRequest 提现请求结构
type WithdrawalRequest struct {
	Points         int    `json:"points" binding:"required,min=1"`
	RealName       string `json:"real_name" binding:"required,min=2,max=50"`
	PaymentMethod  string `json:"payment_method" binding:"required,oneof=alipay wechat"`
	PaymentAccount string `json:"payment_account" binding:"required"`
	PaymentQRCode  string `json:"payment_qr_code"`
}

// WithdrawalApprovalRequest 提现审批请求
type WithdrawalApprovalRequest struct {
	Status       WithdrawalStatus `json:"status" binding:"required,oneof=waiting_payment rejected"`
	RejectReason string           `json:"reject_reason"`
}

