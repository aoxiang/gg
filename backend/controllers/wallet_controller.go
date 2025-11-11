package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"video-system/database"
	"video-system/models"
	"video-system/utils"
)

func GetWallet(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var wallet models.Wallet
	if err := database.DB.Where("user_id = ?", userID).First(&wallet).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Wallet not found"})
		return
	}

	c.JSON(http.StatusOK, wallet)
}

func RequestWithdrawal(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req models.WithdrawalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var wallet models.Wallet
	if err := database.DB.Where("user_id = ?", userID).First(&wallet).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Wallet not found"})
		return
	}

	if wallet.Balance < req.Points {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient points"})
		return
	}

	// Calculate amount (10 points = 0.1 yuan, 100 points = 1 yuan)
	amount := float64(req.Points) * 0.01

	// 检查最低提现金额（30元 = 3000积分）
	if amount < 30 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "最低提现金额为¥30（3000积分），请至少提现3000积分"})
		return
	}

	// Create withdrawal request
	withdrawal := models.Withdrawal{
		UserID:         userID.(uint),
		RealName:       req.RealName,
		PaymentMethod:  req.PaymentMethod,
		PaymentAccount: req.PaymentAccount,
		PaymentQRCode:  req.PaymentQRCode,
		Points:         req.Points,
		Amount:         amount,
		Status:         models.WithdrawalStatusPending,
	}

	if err := database.DB.Create(&withdrawal).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create withdrawal request"})
		return
	}

	// Deduct points
	balanceBefore := wallet.Balance
	wallet.Balance -= req.Points
	if err := database.DB.Save(&wallet).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update wallet"})
		return
	}
	
	// 记录积分变动
	withdrawalID := withdrawal.ID
	utils.CreatePointsRecord(
		userID.(uint),
		models.PointsChangeTypeWithdrawal,
		-req.Points, // 负数表示扣除
		balanceBefore,
		wallet.Balance,
		"申请提现扣除积分",
		&withdrawalID,
		"withdrawal",
	)

	// 记录操作日志
	details := map[string]interface{}{
		"points":         withdrawal.Points,
		"amount":         withdrawal.Amount,
		"payment_method": withdrawal.PaymentMethod,
		"payment_account": withdrawal.PaymentAccount,
	}
	utils.CreateAuditLog(
		models.AuditLogTypeWithdrawalRequest,
		userID.(uint),
		nil, // 用户自己操作，没有操作者
		withdrawal.ID,
		"withdrawal",
		"request",
		"用户申请提现",
		details,
		c,
	)

	c.JSON(http.StatusOK, withdrawal)
}

func GetMyWithdrawals(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var withdrawals []models.Withdrawal
	database.DB.Where("user_id = ?", userID).Order("created_at DESC").Find(&withdrawals)

	c.JSON(http.StatusOK, withdrawals)
}

// UpdatePaymentInfo 更新支付信息
func UpdatePaymentInfo(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req models.UpdatePaymentInfoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var wallet models.Wallet
	if err := database.DB.Where("user_id = ?", userID).First(&wallet).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Wallet not found"})
		return
	}

	wallet.RealName = req.RealName
	wallet.AlipayAccount = req.AlipayAccount
	wallet.AlipayQRCode = req.AlipayQRCode
	wallet.WechatAccount = req.WechatAccount
	wallet.WechatQRCode = req.WechatQRCode

	if err := database.DB.Save(&wallet).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, wallet)
}

// GetPointsRecords 获取积分明细（用户）
func GetPointsRecords(c *gin.Context) {
	userID, _ := c.Get("user_id")

	// 获取查询参数
	page := c.DefaultQuery("page", "1")
	pageSize := c.DefaultQuery("page_size", "20")
	changeType := c.Query("change_type") // 变动类型筛选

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
	query := database.DB.Model(&models.PointsRecord{}).Where("user_id = ?", userID)

	// 变动类型筛选
	if changeType != "" && (changeType == "video_approve" || changeType == "withdrawal" || changeType == "withdrawal_back" || changeType == "manual_add" || changeType == "manual_deduct") {
		query = query.Where("change_type = ?", changeType)
	}

	// 获取总数
	var total int64
	query.Count(&total)

	// 分页查询
	var records []models.PointsRecord
	offset := (pageInt - 1) * pageSizeInt
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSizeInt).Find(&records).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch points records"})
		return
	}

	// 返回分页结果
	c.JSON(http.StatusOK, gin.H{
		"data":      records,
		"total":     total,
		"page":      pageInt,
		"page_size": pageSizeInt,
	})
}

