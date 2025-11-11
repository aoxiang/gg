package utils

import (
	"encoding/json"
	"video-system/database"
	"video-system/models"

	"github.com/gin-gonic/gin"
)

// CreateAuditLog 创建操作日志
func CreateAuditLog(
	logType models.AuditLogType,
	userID uint,
	operatorID *uint,
	targetID uint,
	targetType string,
	action string,
	description string,
	details interface{},
	c *gin.Context,
) error {
	// 获取IP地址
	ipAddress := c.ClientIP()
	if ipAddress == "" {
		ipAddress = c.GetHeader("X-Forwarded-For")
		if ipAddress == "" {
			ipAddress = c.GetHeader("X-Real-IP")
		}
	}

	// 序列化详细信息
	var detailsJSON string
	if details != nil {
		if jsonBytes, err := json.Marshal(details); err == nil {
			detailsJSON = string(jsonBytes)
		}
	}

	auditLog := models.AuditLog{
		Type:        logType,
		UserID:      userID,
		OperatorID:  operatorID,
		TargetID:    targetID,
		TargetType:  targetType,
		Action:      action,
		Description: description,
		Details:     detailsJSON,
		IPAddress:   ipAddress,
	}

	return database.DB.Create(&auditLog).Error
}

// GetClientIP 获取客户端IP地址
func GetClientIP(c *gin.Context) string {
	ip := c.ClientIP()
	if ip == "" {
		ip = c.GetHeader("X-Forwarded-For")
		if ip == "" {
			ip = c.GetHeader("X-Real-IP")
		}
	}
	return ip
}

