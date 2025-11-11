package controllers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"video-system/database"
	"video-system/models"
)

// GetAllAuditLogs 获取所有操作日志（管理员）- 支持搜索和分页
func GetAllAuditLogs(c *gin.Context) {
	// 获取查询参数
	page := c.DefaultQuery("page", "1")
	pageSize := c.DefaultQuery("page_size", "20")
	logType := c.Query("type")           // 日志类型筛选
	targetType := c.Query("target_type") // 目标类型筛选：withdrawal/video
	userID := c.Query("user_id")        // 用户ID筛选
	operatorID := c.Query("operator_id") // 操作者ID筛选
	startDate := c.Query("start_date")   // 开始日期：YYYY-MM-DD
	endDate := c.Query("end_date")       // 结束日期：YYYY-MM-DD

	// 转换分页参数
	pageInt := 1
	pageSizeInt := 20
	if p, err := strconv.Atoi(page); err == nil && p > 0 {
		pageInt = p
	}
	if ps, err := strconv.Atoi(pageSize); err == nil && ps > 0 && ps <= 100 {
		pageSizeInt = ps
	}

	// 构建查询
	query := database.DB.Model(&models.AuditLog{}).Preload("User").Preload("Operator")

	// 日志类型筛选
	if logType != "" {
		query = query.Where("type = ?", logType)
	}

	// 目标类型筛选
	if targetType != "" && (targetType == "withdrawal" || targetType == "video") {
		query = query.Where("target_type = ?", targetType)
	}

	// 用户ID筛选
	if userID != "" {
		if uid, err := strconv.ParseUint(userID, 10, 32); err == nil {
			query = query.Where("user_id = ?", uint(uid))
		}
	}

	// 操作者ID筛选
	if operatorID != "" {
		if oid, err := strconv.ParseUint(operatorID, 10, 32); err == nil {
			query = query.Where("operator_id = ?", uint(oid))
		}
	}

	// 时间段筛选
	if startDate != "" {
		query = query.Where("DATE(created_at) >= ?", startDate)
	}
	if endDate != "" {
		query = query.Where("DATE(created_at) <= ?", endDate)
	}

	// 获取总数
	var total int64
	query.Count(&total)

	// 分页查询
	var logs []models.AuditLog
	offset := (pageInt - 1) * pageSizeInt
	query.Order("created_at DESC").Offset(offset).Limit(pageSizeInt).Find(&logs)

	// 返回分页结果
	c.JSON(http.StatusOK, gin.H{
		"data":      logs,
		"total":     total,
		"page":      pageInt,
		"page_size": pageSizeInt,
	})
}

// GetAuditLogStats 获取操作日志统计（管理员）
func GetAuditLogStats(c *gin.Context) {
	// 获取最近30天的统计数据
	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)

	var stats struct {
		TotalLogs           int64 `json:"total_logs"`
		WithdrawalRequests  int64 `json:"withdrawal_requests"`
		WithdrawalApproves  int64 `json:"withdrawal_approves"`
		WithdrawalRejects   int64 `json:"withdrawal_rejects"`
		VideoApproves       int64 `json:"video_approves"`
		VideoRejects        int64 `json:"video_rejects"`
		RecentLogs          int64 `json:"recent_logs"` // 最近30天
	}

	// 总日志数
	database.DB.Model(&models.AuditLog{}).Count(&stats.TotalLogs)

	// 提现相关日志
	database.DB.Model(&models.AuditLog{}).Where("type = ?", models.AuditLogTypeWithdrawalRequest).Count(&stats.WithdrawalRequests)
	database.DB.Model(&models.AuditLog{}).Where("type = ?", models.AuditLogTypeWithdrawalApprove).Count(&stats.WithdrawalApproves)
	database.DB.Model(&models.AuditLog{}).Where("type = ?", models.AuditLogTypeWithdrawalReject).Count(&stats.WithdrawalRejects)

	// 视频相关日志
	database.DB.Model(&models.AuditLog{}).Where("type = ?", models.AuditLogTypeVideoApprove).Count(&stats.VideoApproves)
	database.DB.Model(&models.AuditLog{}).Where("type = ?", models.AuditLogTypeVideoReject).Count(&stats.VideoRejects)

	// 最近30天日志
	database.DB.Model(&models.AuditLog{}).Where("created_at >= ?", thirtyDaysAgo).Count(&stats.RecentLogs)

	c.JSON(http.StatusOK, stats)
}

