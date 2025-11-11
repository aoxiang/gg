package controllers

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"video-system/database"
	"video-system/models"
	"video-system/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetAllUsers 获取所有用户列表（管理员）- 支持搜索和分页
func GetAllUsers(c *gin.Context) {
	// 获取查询参数
	keyword := strings.TrimSpace(c.Query("keyword"))
	page := c.DefaultQuery("page", "1")
	pageSize := c.DefaultQuery("page_size", "10")

	// 转换为整数
	var pageNum, pageSizeNum int
	if _, err := fmt.Sscanf(page, "%d", &pageNum); err != nil || pageNum < 1 {
		pageNum = 1
	}
	if _, err := fmt.Sscanf(pageSize, "%d", &pageSizeNum); err != nil || pageSizeNum < 1 {
		pageSizeNum = 10
	}
	if pageSizeNum > 100 {
		pageSizeNum = 100 // 限制最大每页数量
	}

	// 获取当前管理员ID
	adminID, _ := c.Get("user_id")
	adminIDUint := adminID.(uint)

	// 获取管理员管理的用户ID列表
	managedUserIDs, err := utils.GetManagedUserIDs(adminIDUint)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	// 构建查询
	query := database.DB.Model(&models.User{}).Preload("Level").Preload("Wallet").Preload("AdminUser")

	// 获取当前用户角色（从中间件设置）
	currentUserRole, exists := c.Get("user_role")
	if !exists {
		// 如果中间件没有设置，从user_id获取用户信息
		var currentUser models.User
		if err := database.DB.First(&currentUser, adminIDUint).Error; err == nil {
			currentUserRole = currentUser.Role
			exists = true
		}
	}

	if exists {
		userRole := currentUserRole.(models.UserRole)
		// 普通管理员只能查看分配给自己的普通用户
		if userRole == models.RoleAdmin {
			query = query.Where("role = ?", "user")
			// 限制为只显示分配给该管理员的用户
			if managedUserIDs != nil {
				query = query.Where("id IN ?", managedUserIDs)
			}
		} else {
			// 超级管理员可以根据参数筛选
			role := c.Query("role")
			if role == "admin" {
				// 显示管理员和超级管理员
				query = query.Where("role IN ?", []string{"admin", "super_admin"})
			} else if role == "user" {
				// 只显示普通用户
				query = query.Where("role = ?", "user")
			}
			// role == "all" 或不传参数时，显示所有用户
		}
	}

	// 搜索条件：按用户名搜索
	if keyword != "" {
		searchPattern := "%" + keyword + "%"
		query = query.Where("username LIKE ?", searchPattern)
	}

	// 获取总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to count users: " + err.Error()})
		return
	}

	// 分页查询
	var users []models.User
	offset := (pageNum - 1) * pageSizeNum
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSizeNum).Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch users: " + err.Error()})
		return
	}

	// 返回分页结果
	c.JSON(http.StatusOK, gin.H{
		"total":     total,
		"page":      pageNum,
		"page_size": pageSizeNum,
		"data":      users,
	})
}

// UpdateUserRoleAndLevel 更新用户角色和层级（超级管理员）
func UpdateUserRoleAndLevel(c *gin.Context) {
	var req models.UpdateUserRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查用户是否存在
	var user models.User
	if err := database.DB.First(&user, req.UserID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// 检查层级是否存在
	var level models.UserLevel
	if err := database.DB.First(&level, req.LevelID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Level not found"})
		return
	}

	// 记录旧角色，用于判断是否需要创建钱包
	oldRole := user.Role

	// 更新用户角色和层级
	user.Role = req.Role
	user.LevelID = req.LevelID

	// 如果提供了AdminUserID，更新管理员关联
	// 只有普通用户才能被分配给管理员，管理员和超级管理员不能有AdminUserID
	if req.AdminUserID != nil {
		if req.Role == models.RoleUser {
			// 验证管理员是否存在且是管理员角色
			var adminUser models.User
			if err := database.DB.First(&adminUser, *req.AdminUserID).Error; err != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": "指定的管理员不存在"})
				return
			}
			if adminUser.Role != models.RoleAdmin && adminUser.Role != models.RoleSuperAdmin {
				c.JSON(http.StatusBadRequest, gin.H{"error": "指定的用户不是管理员"})
				return
			}
			user.AdminUserID = req.AdminUserID
		} else {
			// 如果不是普通用户，清除AdminUserID
			user.AdminUserID = nil
		}
	} else if req.Role != models.RoleUser {
		// 如果角色不是普通用户，清除AdminUserID
		user.AdminUserID = nil
	}

	if err := database.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 如果用户角色变为管理员或超级管理员，确保有钱包
	if (req.Role == models.RoleAdmin || req.Role == models.RoleSuperAdmin) &&
		(oldRole != models.RoleAdmin && oldRole != models.RoleSuperAdmin) {
		// 检查是否已有钱包
		var existingWallet models.Wallet
		if err := database.DB.Where("user_id = ?", user.ID).First(&existingWallet).Error; err != nil {
			// 如果没有钱包，创建一个
			wallet := models.Wallet{
				UserID:    user.ID,
				Balance:   0,
				TotalEarn: 0,
			}
			database.DB.Create(&wallet)
		}
	}

	// 重新加载用户信息
	database.DB.Preload("Level").First(&user, user.ID)

	c.JSON(http.StatusOK, user)
}

// AssignUsersToAdminRequest 分配用户给管理员请求
type AssignUsersToAdminRequest struct {
	UserIDs     []uint `json:"user_ids" binding:"required,min=1"` // 要分配的用户ID列表
	AdminUserID uint   `json:"admin_user_id" binding:"required"`  // 管理员用户ID
}

// AssignUsersToAdmin 分配用户给管理员（超级管理员）
func AssignUsersToAdmin(c *gin.Context) {
	var req AssignUsersToAdminRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证管理员是否存在且是管理员角色
	var adminUser models.User
	if err := database.DB.First(&adminUser, req.AdminUserID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "指定的管理员不存在"})
		return
	}
	if adminUser.Role != models.RoleAdmin && adminUser.Role != models.RoleSuperAdmin {
		c.JSON(http.StatusBadRequest, gin.H{"error": "指定的用户不是管理员"})
		return
	}

	// 验证所有用户是否存在且是普通用户
	var users []models.User
	if err := database.DB.Where("id IN ?", req.UserIDs).Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询用户失败"})
		return
	}

	if len(users) != len(req.UserIDs) {
		c.JSON(http.StatusNotFound, gin.H{"error": "部分用户不存在"})
		return
	}

	// 检查所有用户都是普通用户
	for _, user := range users {
		if user.Role != models.RoleUser {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("用户 %s 不是普通用户，无法分配给管理员", user.Username)})
			return
		}
	}

	// 批量更新用户的AdminUserID
	operatorID, _ := c.Get("user_id")
	operatorIDUint := operatorID.(uint)

	successCount := 0
	failedUsers := []string{}
	failedDetails := []map[string]interface{}{}

	for _, user := range users {
		oldAdminID := user.AdminUserID
		user.AdminUserID = &req.AdminUserID

		// 使用 Select 只更新 AdminUserID 字段，避免更新其他字段导致的问题
		if err := database.DB.Model(&user).Select("admin_user_id").Updates(map[string]interface{}{
			"admin_user_id": req.AdminUserID,
		}).Error; err != nil {
			failedUsers = append(failedUsers, user.Username)
			failedDetails = append(failedDetails, map[string]interface{}{
				"username": user.Username,
				"user_id":  user.ID,
				"error":    err.Error(),
			})
			// 恢复原来的 AdminUserID，避免影响后续处理
			user.AdminUserID = oldAdminID
			continue
		}

		successCount++

		// 记录操作日志
		details := map[string]interface{}{
			"target_user_id":  user.ID,
			"target_username": user.Username,
			"admin_user_id":   req.AdminUserID,
			"admin_username":  adminUser.Username,
			"old_admin_id":    oldAdminID,
		}
		utils.CreateAuditLog(
			models.AuditLogTypeVideoApprove, // 复用现有类型
			user.ID,
			&operatorIDUint,
			user.ID,
			"user",
			"assign_to_admin",
			fmt.Sprintf("超级管理员将用户 %s 分配给管理员 %s", user.Username, adminUser.Username),
			details,
			c,
		)
	}

	response := gin.H{
		"message":       fmt.Sprintf("成功分配 %d 个用户给管理员 %s", successCount, adminUser.Username),
		"success_count": successCount,
		"total_count":   len(req.UserIDs),
	}

	if len(failedUsers) > 0 {
		response["failed_users"] = failedUsers
		response["failed_details"] = failedDetails
		response["error"] = fmt.Sprintf("部分用户分配失败: %v", failedUsers)
	}

	c.JSON(http.StatusOK, response)
}

// UnassignUsersFromAdminRequest 取消用户的管理员分配请求
type UnassignUsersFromAdminRequest struct {
	UserIDs []uint `json:"user_ids" binding:"required,min=1"` // 要取消分配的用户ID列表
}

// UnassignUsersFromAdmin 取消用户的管理员分配（超级管理员）
func UnassignUsersFromAdmin(c *gin.Context) {
	var req UnassignUsersFromAdminRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证所有用户是否存在
	var users []models.User
	if err := database.DB.Where("id IN ?", req.UserIDs).Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询用户失败"})
		return
	}

	if len(users) != len(req.UserIDs) {
		c.JSON(http.StatusNotFound, gin.H{"error": "部分用户不存在"})
		return
	}

	operatorID, _ := c.Get("user_id")
	operatorIDUint := operatorID.(uint)

	successCount := 0
	failedUsers := []string{}

	for _, user := range users {
		oldAdminID := user.AdminUserID
		user.AdminUserID = nil

		if err := database.DB.Save(&user).Error; err != nil {
			failedUsers = append(failedUsers, user.Username)
			continue
		}

		successCount++

		// 记录操作日志
		details := map[string]interface{}{
			"target_user_id":  user.ID,
			"target_username": user.Username,
			"old_admin_id":    oldAdminID,
		}
		utils.CreateAuditLog(
			models.AuditLogTypeVideoApprove, // 复用现有类型
			user.ID,
			&operatorIDUint,
			user.ID,
			"user",
			"unassign_from_admin",
			fmt.Sprintf("超级管理员取消用户 %s 的管理员分配", user.Username),
			details,
			c,
		)
	}

	response := gin.H{
		"message":       fmt.Sprintf("成功取消 %d 个用户的管理员分配", successCount),
		"success_count": successCount,
		"total_count":   len(req.UserIDs),
	}

	if len(failedUsers) > 0 {
		response["failed_users"] = failedUsers
		response["error"] = fmt.Sprintf("部分用户取消分配失败: %v", failedUsers)
	}

	c.JSON(http.StatusOK, response)
}

// GetAllUserLevels 获取所有用户层级
func GetAllUserLevels(c *gin.Context) {
	var levels []models.UserLevel
	if err := database.DB.Order("level asc").Find(&levels).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, levels)
}

// CreateUserLevel 创建用户层级（超级管理员）
func CreateUserLevel(c *gin.Context) {
	var req models.UserLevelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查层级是否已存在
	var existingLevel models.UserLevel
	if err := database.DB.Where("level = ?", req.Level).First(&existingLevel).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Level already exists"})
		return
	}

	level := models.UserLevel{
		Name:           req.Name,
		Level:          req.Level,
		UploadPoints:   req.UploadPoints,
		ApprovalPoints: req.ApprovalPoints,
		Description:    req.Description,
	}

	if err := database.DB.Create(&level).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, level)
}

// UpdateUserLevel 更新用户层级（超级管理员）
func UpdateUserLevel(c *gin.Context) {
	id := c.Param("id")

	var level models.UserLevel
	if err := database.DB.First(&level, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Level not found"})
		return
	}

	var req models.UserLevelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	level.Name = req.Name
	level.Level = req.Level
	level.UploadPoints = req.UploadPoints
	level.ApprovalPoints = req.ApprovalPoints
	level.Description = req.Description

	if err := database.DB.Save(&level).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, level)
}

// DeleteUserLevel 删除用户层级（超级管理员）
func DeleteUserLevel(c *gin.Context) {
	id := c.Param("id")

	var level models.UserLevel
	if err := database.DB.First(&level, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Level not found"})
		return
	}

	// 检查是否有用户使用此层级
	var count int64
	database.DB.Model(&models.User{}).Where("level_id = ?", id).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot delete level that is in use"})
		return
	}

	if err := database.DB.Delete(&level).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Level deleted successfully"})
}

// GetAllWithdrawals 获取所有提现申请（管理员）- 支持搜索、筛选和分页
func GetAllWithdrawals(c *gin.Context) {
	adminID, _ := c.Get("user_id")
	adminIDUint := adminID.(uint)

	// 获取管理员管理的用户ID列表
	managedUserIDs, err := utils.GetManagedUserIDs(adminIDUint)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	// 获取查询参数
	keyword := strings.TrimSpace(c.Query("keyword")) // 用户账号（用户名或邮箱）
	status := c.Query("status")                      // 审核状态：pending, approved, rejected
	startDate := c.Query("start_date")               // 开始日期：YYYY-MM-DD
	endDate := c.Query("end_date")                   // 结束日期：YYYY-MM-DD
	page := c.DefaultQuery("page", "1")
	pageSize := c.DefaultQuery("page_size", "20")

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
	query := database.DB.Model(&models.Withdrawal{}).Preload("User")

	// 如果是普通管理员，只查询管理的用户的提现
	if managedUserIDs != nil {
		query = query.Where("user_id IN ?", managedUserIDs)
	}

	// 用户账号搜索（用户名或邮箱）
	if keyword != "" {
		searchPattern := "%" + keyword + "%"
		query = query.Joins("JOIN users ON withdrawals.user_id = users.id").
			Where("users.username LIKE ?", searchPattern)
	}

	// 状态筛选
	if status != "" && (status == "pending" || status == "waiting_payment" || status == "completed" || status == "rejected") {
		query = query.Where("status = ?", status)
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
	var withdrawals []models.Withdrawal
	offset := (pageInt - 1) * pageSizeInt
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSizeInt).Find(&withdrawals).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 返回分页结果
	c.JSON(http.StatusOK, gin.H{
		"data":      withdrawals,
		"total":     total,
		"page":      pageInt,
		"page_size": pageSizeInt,
	})
}

// ApproveWithdrawal 审批提现申请（管理员）
func ApproveWithdrawal(c *gin.Context) {
	id := c.Param("id")
	adminID, _ := c.Get("user_id")
	adminIDUint := adminID.(uint)

	var withdrawal models.Withdrawal
	if err := database.DB.First(&withdrawal, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Withdrawal not found"})
		return
	}

	// 检查管理员是否有权限管理该用户的提现
	if err := utils.CheckAdminCanManageUser(adminIDUint, withdrawal.UserID); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	if withdrawal.Status != models.WithdrawalStatusPending {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Withdrawal already processed"})
		return
	}

	var req models.WithdrawalApprovalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 如果拒绝，必须提供拒绝理由
	if req.Status == models.WithdrawalStatusRejected {
		if strings.TrimSpace(req.RejectReason) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "拒绝提现必须填写拒绝原因"})
			return
		}
	}

	operatorID, _ := c.Get("user_id")
	operatorIDUint := operatorID.(uint)

	if req.Status == models.WithdrawalStatusRejected {
		// 如果拒绝，使用事务确保数据一致性
		err := database.DB.Transaction(func(tx *gorm.DB) error {
			// 重新加载提现记录以确保数据一致性
			var withdrawalTx models.Withdrawal
			if err := tx.First(&withdrawalTx, id).Error; err != nil {
				return fmt.Errorf("提现记录不存在: %v", err)
			}

			// 检查状态是否仍然是待处理
			if withdrawalTx.Status != models.WithdrawalStatusPending {
				return fmt.Errorf("提现状态已变更，无法处理")
			}

			// 更新状态和拒绝原因（使用 Update 方法直接更新字段，避免 ENUM 类型问题）
			updateData := map[string]interface{}{
				"status":        string(models.WithdrawalStatusRejected),
				"reject_reason": strings.TrimSpace(req.RejectReason),
			}
			if err := tx.Model(&withdrawalTx).Updates(updateData).Error; err != nil {
				return fmt.Errorf("更新提现状态失败: %v", err)
			}

			// 更新本地对象以便后续使用
			withdrawalTx.Status = models.WithdrawalStatusRejected
			withdrawalTx.RejectReason = strings.TrimSpace(req.RejectReason)

			// 如果拒绝，返还积分
			var wallet models.Wallet
			if err := tx.Where("user_id = ?", withdrawalTx.UserID).First(&wallet).Error; err == nil {
				balanceBefore := wallet.Balance
				wallet.Balance += withdrawalTx.Points
				if err := tx.Save(&wallet).Error; err != nil {
					return fmt.Errorf("返还积分失败: %v", err)
				}

				// 记录积分退回
				withdrawalID := withdrawalTx.ID
				utils.CreatePointsRecord(
					withdrawalTx.UserID,
					models.PointsChangeTypeWithdrawalBack,
					withdrawalTx.Points,
					balanceBefore,
					wallet.Balance,
					"提现被拒绝，积分退回",
					&withdrawalID,
					"withdrawal",
				)
			}

			// 更新外部 withdrawal 对象以便后续使用
			withdrawal = withdrawalTx
			return nil
		})

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// 记录拒绝日志
		details := map[string]interface{}{
			"withdrawal_id": withdrawal.ID,
			"points":        withdrawal.Points,
			"amount":        withdrawal.Amount,
			"reject_reason": withdrawal.RejectReason,
		}
		utils.CreateAuditLog(
			models.AuditLogTypeWithdrawalReject,
			withdrawal.UserID,
			&operatorIDUint,
			withdrawal.ID,
			"withdrawal",
			"reject",
			fmt.Sprintf("管理员拒绝提现申请，原因：%s", withdrawal.RejectReason),
			details,
			c,
		)
	} else {
		// 批准提现：从管理员的积分中扣除（因为用户已经扣除了积分，管理员需要支付现金）
		// 使用事务确保数据一致性
		err := database.DB.Transaction(func(tx *gorm.DB) error {
			// 重新加载提现记录以确保数据一致性
			var withdrawalTx models.Withdrawal
			if err := tx.First(&withdrawalTx, id).Error; err != nil {
				return fmt.Errorf("提现记录不存在: %v", err)
			}

			// 检查状态是否仍然是待处理
			if withdrawalTx.Status != models.WithdrawalStatusPending {
				return fmt.Errorf("提现状态已变更，无法处理")
			}

			// 1. 从管理员的积分中扣除（提现金额对应的积分）
			var adminWallet models.Wallet
			if err := tx.Where("user_id = ?", adminIDUint).First(&adminWallet).Error; err != nil {
				// 如果管理员没有钱包，创建一个
				adminWallet = models.Wallet{
					UserID:    adminIDUint,
					Balance:   0,
					TotalEarn: 0,
				}
				if err := tx.Create(&adminWallet).Error; err != nil {
					return fmt.Errorf("创建管理员钱包失败: %v", err)
				}
			}

			// 检查管理员积分是否足够（提现金额对应的积分）
			if adminWallet.Balance < withdrawalTx.Points {
				return fmt.Errorf("管理员积分不足，当前余额：%d，需要：%d", adminWallet.Balance, withdrawalTx.Points)
			}

			// 扣除管理员积分
			adminBalanceBefore := adminWallet.Balance
			adminWallet.Balance -= withdrawalTx.Points
			if err := tx.Save(&adminWallet).Error; err != nil {
				return fmt.Errorf("扣除管理员积分失败: %v", err)
			}

			// 记录管理员积分变动
			withdrawalID := withdrawalTx.ID
			utils.CreatePointsRecord(
				adminIDUint,
				models.PointsChangeTypeManualDeduct,
				-withdrawalTx.Points, // 负数表示扣除
				adminBalanceBefore,
				adminWallet.Balance,
				fmt.Sprintf("批准用户提现，扣除积分（金额：¥%.2f）", withdrawalTx.Amount),
				&withdrawalID,
				"withdrawal",
			)

			// 2. 更新提现状态为待打款（管理员审核通过后，等待超级管理员打款）
			// 使用 Update 方法直接更新字段，避免 ENUM 类型问题
			updateData := map[string]interface{}{
				"status": string(models.WithdrawalStatusWaitingPayment),
			}
			if err := tx.Model(&withdrawalTx).Updates(updateData).Error; err != nil {
				return fmt.Errorf("更新提现状态失败: %v", err)
			}

			// 更新本地对象以便后续使用
			withdrawalTx.Status = models.WithdrawalStatusWaitingPayment

			// 更新外部 withdrawal 对象以便后续使用
			withdrawal = withdrawalTx
			return nil
		})

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// 记录通过日志
		details := map[string]interface{}{
			"withdrawal_id": withdrawal.ID,
			"points":        withdrawal.Points,
			"amount":        withdrawal.Amount,
			"status":        "waiting_payment",
		}
		utils.CreateAuditLog(
			models.AuditLogTypeWithdrawalApprove,
			withdrawal.UserID,
			&operatorIDUint,
			withdrawal.ID,
			"withdrawal",
			"approve",
			"管理员审核通过提现申请，已提交到待打款任务",
			details,
			c,
		)
	}

	c.JSON(http.StatusOK, withdrawal)
}

// GetAllVideosForReview 获取所有待审核视频（管理员）
func GetAllVideosForReview(c *gin.Context) {
	adminID, _ := c.Get("user_id")
	adminIDUint := adminID.(uint)

	// 获取管理员管理的用户ID列表
	managedUserIDs, err := utils.GetManagedUserIDs(adminIDUint)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	// 构建查询
	query := database.DB.Model(&models.Video{}).Preload("User").Preload("TaobaoAccount")

	// 如果是普通管理员，只查询管理的用户的视频
	if managedUserIDs != nil {
		query = query.Where("user_id IN ?", managedUserIDs)
	}

	// 查询视频
	var videos []models.Video
	if err := query.Order("created_at desc").Find(&videos).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, videos)
}

// AddPointsRequest 手动添加积分请求
type AddPointsRequest struct {
	UserID      uint   `json:"user_id" binding:"required"`
	Points      int    `json:"points" binding:"required,min=1"`
	Description string `json:"description" binding:"required,min=1,max=500"`
}

// AddPointsToUser 超级管理员手动给用户添加积分
func AddPointsToUser(c *gin.Context) {
	var req AddPointsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证用户是否存在
	var targetUser models.User
	if err := database.DB.First(&targetUser, req.UserID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	// 获取或创建用户钱包
	var wallet models.Wallet
	if err := database.DB.Where("user_id = ?", req.UserID).First(&wallet).Error; err != nil {
		// 如果钱包不存在，创建一个
		wallet = models.Wallet{
			UserID:    req.UserID,
			Balance:   0,
			TotalEarn: 0,
		}
		if err := database.DB.Create(&wallet).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建钱包失败"})
			return
		}
	}

	// 记录变动前余额
	balanceBefore := wallet.Balance

	// 添加积分
	wallet.Balance += req.Points
	wallet.TotalEarn += float64(req.Points) * 0.01 // 更新累计收益（10积分=0.1元）

	if err := database.DB.Save(&wallet).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新钱包失败"})
		return
	}

	// 记录积分变动
	operatorID, _ := c.Get("user_id")
	operatorIDUint := operatorID.(uint)

	// 记录积分变动
	utils.CreatePointsRecord(
		req.UserID,
		models.PointsChangeTypeManualAdd,
		req.Points,
		balanceBefore,
		wallet.Balance,
		req.Description,
		nil, // 手动添加没有关联ID
		"manual",
	)

	// 记录操作日志
	details := map[string]interface{}{
		"target_user_id":  req.UserID,
		"target_username": targetUser.Username,
		"points":          req.Points,
		"description":     req.Description,
		"balance_before":  balanceBefore,
		"balance_after":   wallet.Balance,
	}
	utils.CreateAuditLog(
		models.AuditLogTypeVideoApprove, // 复用现有类型，或者可以创建新的类型
		req.UserID,
		&operatorIDUint,
		req.UserID, // 目标ID使用用户ID
		"user",
		"add_points",
		fmt.Sprintf("超级管理员手动给用户 %s 添加 %d 积分：%s", targetUser.Username, req.Points, req.Description),
		details,
		c,
	)

	c.JSON(http.StatusOK, gin.H{
		"message":        "积分添加成功",
		"user_id":        req.UserID,
		"points_added":   req.Points,
		"balance_before": balanceBefore,
		"balance_after":  wallet.Balance,
	})
}

// DeductPointsRequest 手动扣除积分请求
type DeductPointsRequest struct {
	UserID      uint   `json:"user_id" binding:"required"`
	Points      int    `json:"points" binding:"required,min=1"`
	Description string `json:"description" binding:"required,min=1,max=500"`
}

// DeductPointsFromUser 超级管理员手动扣除用户积分
func DeductPointsFromUser(c *gin.Context) {
	var req DeductPointsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证用户是否存在
	var targetUser models.User
	if err := database.DB.First(&targetUser, req.UserID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	// 获取用户钱包
	var wallet models.Wallet
	if err := database.DB.Where("user_id = ?", req.UserID).First(&wallet).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户钱包不存在"})
		return
	}

	// 检查余额是否足够
	if wallet.Balance < req.Points {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("用户积分不足，当前余额：%d，需要扣除：%d", wallet.Balance, req.Points)})
		return
	}

	// 记录变动前余额
	balanceBefore := wallet.Balance

	// 扣除积分
	wallet.Balance -= req.Points
	// 注意：扣除积分时，累计收益不减少（因为累计收益是历史累计的）

	if err := database.DB.Save(&wallet).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新钱包失败"})
		return
	}

	// 记录积分变动
	operatorID, _ := c.Get("user_id")
	operatorIDUint := operatorID.(uint)

	// 记录积分变动（使用负数表示扣除）
	utils.CreatePointsRecord(
		req.UserID,
		models.PointsChangeTypeManualDeduct,
		-req.Points, // 负数表示扣除
		balanceBefore,
		wallet.Balance,
		req.Description,
		nil, // 手动扣除没有关联ID
		"manual",
	)

	// 记录操作日志
	details := map[string]interface{}{
		"target_user_id":  req.UserID,
		"target_username": targetUser.Username,
		"points":          req.Points,
		"description":     req.Description,
		"balance_before":  balanceBefore,
		"balance_after":   wallet.Balance,
	}
	utils.CreateAuditLog(
		models.AuditLogTypeVideoApprove, // 复用现有类型
		req.UserID,
		&operatorIDUint,
		req.UserID, // 目标ID使用用户ID
		"user",
		"deduct_points",
		fmt.Sprintf("超级管理员手动扣除用户 %s %d 积分：%s", targetUser.Username, req.Points, req.Description),
		details,
		c,
	)

	c.JSON(http.StatusOK, gin.H{
		"message":         "积分扣除成功",
		"user_id":         req.UserID,
		"points_deducted": req.Points,
		"balance_before":  balanceBefore,
		"balance_after":   wallet.Balance,
	})
}

// GetUserWallet 获取用户钱包信息（管理员）
func GetUserWallet(c *gin.Context) {
	userIDStr := c.Query("user_id")
	if userIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id参数必填"})
		return
	}

	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的user_id"})
		return
	}

	var wallet models.Wallet
	if err := database.DB.Where("user_id = ?", uint(userID)).First(&wallet).Error; err != nil {
		// 如果钱包不存在，返回余额为0的钱包信息
		c.JSON(http.StatusOK, gin.H{
			"user_id":    uint(userID),
			"balance":    0,
			"total_earn": 0,
		})
		return
	}

	c.JSON(http.StatusOK, wallet)
}

// GetAdminWallet 获取管理员自己的钱包信息
func GetAdminWallet(c *gin.Context) {
	adminID, _ := c.Get("user_id")
	adminIDUint := adminID.(uint)

	var wallet models.Wallet
	if err := database.DB.Where("user_id = ?", adminIDUint).First(&wallet).Error; err != nil {
		// 如果钱包不存在，创建一个
		wallet = models.Wallet{
			UserID:    adminIDUint,
			Balance:   0,
			TotalEarn: 0,
		}
		database.DB.Create(&wallet)
	}

	c.JSON(http.StatusOK, wallet)
}

// GetAdminPointsRecords 获取管理员自己的积分明细
func GetAdminPointsRecords(c *gin.Context) {
	adminID, _ := c.Get("user_id")
	adminIDUint := adminID.(uint)

	page := c.DefaultQuery("page", "1")
	pageSize := c.DefaultQuery("page_size", "20")

	pageInt := 1
	pageSizeInt := 20
	if p, err := strconv.Atoi(page); err == nil && p > 0 {
		pageInt = p
	}
	if ps, err := strconv.Atoi(pageSize); err == nil && ps > 0 && ps <= 100 {
		pageSizeInt = ps
	}

	var records []models.PointsRecord
	var total int64

	query := database.DB.Model(&models.PointsRecord{}).Where("user_id = ?", adminIDUint)
	query.Count(&total)

	offset := (pageInt - 1) * pageSizeInt
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSizeInt).Find(&records).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      records,
		"total":     total,
		"page":      pageInt,
		"page_size": pageSizeInt,
	})
}

// AddPointsToAdminRequest 给管理员添加积分请求（超级管理员）
type AddPointsToAdminRequest struct {
	AdminUserID uint   `json:"admin_user_id" binding:"required"`
	Points      int    `json:"points" binding:"required,min=1"`
	Description string `json:"description" binding:"required,min=1,max=500"`
}

// AddPointsToAdmin 超级管理员给管理员添加积分
func AddPointsToAdmin(c *gin.Context) {
	var req AddPointsToAdminRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证目标用户是否存在且是管理员
	var adminUser models.User
	if err := database.DB.First(&adminUser, req.AdminUserID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "管理员不存在"})
		return
	}

	if adminUser.Role != models.RoleAdmin && adminUser.Role != models.RoleSuperAdmin {
		c.JSON(http.StatusBadRequest, gin.H{"error": "目标用户不是管理员"})
		return
	}

	// 获取或创建管理员钱包
	var wallet models.Wallet
	if err := database.DB.Where("user_id = ?", req.AdminUserID).First(&wallet).Error; err != nil {
		wallet = models.Wallet{
			UserID:    req.AdminUserID,
			Balance:   0,
			TotalEarn: 0,
		}
		database.DB.Create(&wallet)
	}

	// 记录变动前余额
	balanceBefore := wallet.Balance

	// 增加积分
	wallet.Balance += req.Points

	if err := database.DB.Save(&wallet).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新钱包失败"})
		return
	}

	// 记录积分变动
	operatorID, _ := c.Get("user_id")
	operatorIDUint := operatorID.(uint)

	utils.CreatePointsRecord(
		req.AdminUserID,
		models.PointsChangeTypeManualAdd,
		req.Points,
		balanceBefore,
		wallet.Balance,
		req.Description,
		nil,
		"manual",
	)

	// 记录操作日志
	details := map[string]interface{}{
		"target_admin_id": req.AdminUserID,
		"target_username": adminUser.Username,
		"points":          req.Points,
		"description":     req.Description,
		"balance_before":  balanceBefore,
		"balance_after":   wallet.Balance,
	}
	utils.CreateAuditLog(
		models.AuditLogTypeVideoApprove,
		req.AdminUserID,
		&operatorIDUint,
		req.AdminUserID,
		"admin",
		"add_points",
		fmt.Sprintf("超级管理员给管理员 %s 添加 %d 积分：%s", adminUser.Username, req.Points, req.Description),
		details,
		c,
	)

	c.JSON(http.StatusOK, gin.H{
		"message":        "积分添加成功",
		"admin_user_id":  req.AdminUserID,
		"points_added":   req.Points,
		"balance_before": balanceBefore,
		"balance_after":  wallet.Balance,
	})
}

// GetWaitingPaymentWithdrawals 获取提现管理列表（超级管理员）
func GetWaitingPaymentWithdrawals(c *gin.Context) {
	// 获取查询参数
	keyword := strings.TrimSpace(c.Query("keyword")) // 用户账号
	adminID := c.Query("admin_id")                   // 管理员ID筛选
	status := c.Query("status")                      // 状态筛选：waiting_payment, completed, 或空（全部）
	startDate := c.Query("start_date")               // 开始日期：YYYY-MM-DD
	endDate := c.Query("end_date")                   // 结束日期：YYYY-MM-DD
	page := c.DefaultQuery("page", "1")
	pageSize := c.DefaultQuery("page_size", "20")

	// 转换分页参数
	pageInt := 1
	pageSizeInt := 20
	if p, err := strconv.Atoi(page); err == nil && p > 0 {
		pageInt = p
	}
	if ps, err := strconv.Atoi(pageSize); err == nil && ps > 0 && ps <= 100 {
		pageSizeInt = ps
	}

	// 构建查询：通过LEFT JOIN audit_logs来获取审核通过的管理员信息
	query := database.DB.Model(&models.Withdrawal{}).
		Preload("User").
		Joins(`LEFT JOIN audit_logs ON audit_logs.target_id = withdrawals.id 
			AND audit_logs.target_type = 'withdrawal' 
			AND audit_logs.type = 'withdrawal_approve' 
			AND audit_logs.action = 'approve'`).
		Joins("LEFT JOIN users AS operators ON operators.id = audit_logs.operator_id")

	// 状态筛选：默认显示待打款和已打款完成
	if status != "" {
		// 如果指定了状态，只查询该状态
		if status == "waiting_payment" || status == "completed" {
			query = query.Where("withdrawals.status = ?", status)
		}
	} else {
		// 默认显示待打款和已打款完成
		query = query.Where("withdrawals.status IN ?", []string{
			string(models.WithdrawalStatusWaitingPayment),
			string(models.WithdrawalStatusCompleted),
		})
	}

	// 用户账号搜索
	if keyword != "" {
		searchPattern := "%" + keyword + "%"
		query = query.Joins("JOIN users ON withdrawals.user_id = users.id").
			Where("users.username LIKE ?", searchPattern)
	}

	// 管理员筛选
	if adminID != "" {
		if aid, err := strconv.ParseUint(adminID, 10, 32); err == nil {
			query = query.Where("audit_logs.operator_id = ?", uint(aid))
		}
	}

	// 时间段筛选
	if startDate != "" {
		query = query.Where("DATE(withdrawals.created_at) >= ?", startDate)
	}
	if endDate != "" {
		query = query.Where("DATE(withdrawals.created_at) <= ?", endDate)
	}

	// 获取总数
	var total int64
	query.Count(&total)

	// 分页查询
	var withdrawals []models.Withdrawal
	offset := (pageInt - 1) * pageSizeInt
	if err := query.Group("withdrawals.id").Order("withdrawals.created_at DESC").Offset(offset).Limit(pageSizeInt).Find(&withdrawals).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 为每个提现记录加载审核管理员信息
	type WithdrawalWithAdmin struct {
		models.Withdrawal
		ApprovedByAdmin *models.User `json:"approved_by_admin,omitempty"`
	}

	result := make([]WithdrawalWithAdmin, len(withdrawals))
	for i, w := range withdrawals {
		result[i].Withdrawal = w

		// 查找审核通过的管理员
		var auditLog models.AuditLog
		if err := database.DB.Where("target_id = ? AND target_type = ? AND type = ? AND action = ?",
			w.ID, "withdrawal", models.AuditLogTypeWithdrawalApprove, "approve").
			Preload("Operator").
			Order("created_at DESC").
			First(&auditLog).Error; err == nil && auditLog.Operator != nil {
			result[i].ApprovedByAdmin = auditLog.Operator
		}
	}

	// 返回分页结果
	c.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total":     total,
		"page":      pageInt,
		"page_size": pageSizeInt,
	})
}

// CompleteWithdrawalPayment 标记打款完成（超级管理员）
func CompleteWithdrawalPayment(c *gin.Context) {
	id := c.Param("id")
	superAdminID, _ := c.Get("user_id")
	superAdminIDUint := superAdminID.(uint)

	var withdrawal models.Withdrawal
	if err := database.DB.First(&withdrawal, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Withdrawal not found"})
		return
	}

	// 验证提现状态必须是待打款
	if withdrawal.Status != models.WithdrawalStatusWaitingPayment {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("提现状态不是待打款，当前状态：%s", withdrawal.Status)})
		return
	}

	// 使用事务更新状态
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		// 重新加载提现记录以确保数据一致性
		var withdrawalTx models.Withdrawal
		if err := tx.First(&withdrawalTx, id).Error; err != nil {
			return fmt.Errorf("提现记录不存在: %v", err)
		}

		// 检查状态是否仍然是待打款
		if withdrawalTx.Status != models.WithdrawalStatusWaitingPayment {
			return fmt.Errorf("提现状态已变更，无法处理")
		}

		// 更新提现状态为打款完成（使用 Update 方法直接更新字段，避免 ENUM 类型问题）
		updateData := map[string]interface{}{
			"status": string(models.WithdrawalStatusCompleted),
		}
		if err := tx.Model(&withdrawalTx).Updates(updateData).Error; err != nil {
			return fmt.Errorf("更新提现状态失败: %v", err)
		}

		// 更新外部 withdrawal 对象以便后续使用
		withdrawal = withdrawalTx
		withdrawal.Status = models.WithdrawalStatusCompleted
		return nil
	})

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 记录操作日志
	details := map[string]interface{}{
		"withdrawal_id": withdrawal.ID,
		"points":        withdrawal.Points,
		"amount":        withdrawal.Amount,
		"user_id":       withdrawal.UserID,
		"status":        "completed",
	}
	utils.CreateAuditLog(
		models.AuditLogTypeWithdrawalApprove,
		withdrawal.UserID,
		&superAdminIDUint,
		withdrawal.ID,
		"withdrawal",
		"complete_payment",
		fmt.Sprintf("超级管理员完成打款，金额：¥%.2f", withdrawal.Amount),
		details,
		c,
	)

	c.JSON(http.StatusOK, gin.H{
		"message":    "打款完成标记成功",
		"withdrawal": withdrawal,
	})
}

// GetWithdrawalAuditLogs 获取提现操作日志（超级管理员）
func GetWithdrawalAuditLogs(c *gin.Context) {
	withdrawalID := c.Param("id")

	// 转换提现ID
	var wID uint
	if id, err := strconv.ParseUint(withdrawalID, 10, 32); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid withdrawal ID"})
		return
	} else {
		wID = uint(id)
	}

	// 查询该提现的所有操作日志
	var logs []models.AuditLog
	if err := database.DB.Where("target_id = ? AND target_type = ?", wID, "withdrawal").
		Preload("User").
		Preload("Operator").
		Order("created_at DESC").
		Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": logs,
	})
}

// ExportWithdrawals 导出打款任务（超级管理员）
func ExportWithdrawals(c *gin.Context) {
	// 获取查询参数（与列表查询相同的参数）
	keyword := strings.TrimSpace(c.Query("keyword"))
	adminID := c.Query("admin_id")
	status := c.Query("status")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	// 构建查询（与列表查询相同逻辑）
	query := database.DB.Model(&models.Withdrawal{}).
		Preload("User").
		Joins(`LEFT JOIN audit_logs ON audit_logs.target_id = withdrawals.id 
			AND audit_logs.target_type = 'withdrawal' 
			AND audit_logs.type = 'withdrawal_approve' 
			AND audit_logs.action = 'approve'`).
		Joins("LEFT JOIN users AS operators ON operators.id = audit_logs.operator_id")

	// 状态筛选
	if status != "" {
		if status == "waiting_payment" || status == "completed" {
			query = query.Where("withdrawals.status = ?", status)
		}
	} else {
		query = query.Where("withdrawals.status IN ?", []string{
			string(models.WithdrawalStatusWaitingPayment),
			string(models.WithdrawalStatusCompleted),
		})
	}

	// 用户账号搜索
	if keyword != "" {
		searchPattern := "%" + keyword + "%"
		query = query.Joins("JOIN users ON withdrawals.user_id = users.id").
			Where("users.username LIKE ?", searchPattern)
	}

	// 管理员筛选
	if adminID != "" {
		if aid, err := strconv.ParseUint(adminID, 10, 32); err == nil {
			query = query.Where("audit_logs.operator_id = ?", uint(aid))
		}
	}

	// 时间段筛选
	if startDate != "" {
		query = query.Where("DATE(withdrawals.created_at) >= ?", startDate)
	}
	if endDate != "" {
		query = query.Where("DATE(withdrawals.created_at) <= ?", endDate)
	}

	// 查询所有符合条件的记录（不分页）
	var withdrawals []models.Withdrawal
	if err := query.Group("withdrawals.id").Order("withdrawals.created_at DESC").Find(&withdrawals).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 为每个提现记录加载审核管理员信息
	type WithdrawalWithAdmin struct {
		models.Withdrawal
		ApprovedByAdmin *models.User
	}

	result := make([]WithdrawalWithAdmin, len(withdrawals))
	for i, w := range withdrawals {
		result[i].Withdrawal = w

		var auditLog models.AuditLog
		if err := database.DB.Where("target_id = ? AND target_type = ? AND type = ? AND action = ?",
			w.ID, "withdrawal", models.AuditLogTypeWithdrawalApprove, "approve").
			Preload("Operator").
			Order("created_at DESC").
			First(&auditLog).Error; err == nil && auditLog.Operator != nil {
			result[i].ApprovedByAdmin = auditLog.Operator
		}
	}

	// 生成CSV内容
	csvContent := "ID,用户,真实姓名,积分,金额(元),支付方式,收款账号,审核管理员,状态,申请时间\n"
	for _, w := range result {
		statusText := "待打款"
		if w.Status == models.WithdrawalStatusCompleted {
			statusText = "打款完成"
		}

		paymentMethod := "支付宝"
		if w.PaymentMethod == "wechat" {
			paymentMethod = "微信"
		}

		adminName := "-"
		if w.ApprovedByAdmin != nil {
			adminName = w.ApprovedByAdmin.Username
		}

		userName := "-"
		if w.User.Username != "" {
			userName = w.User.Username
		}

		csvContent += fmt.Sprintf("%d,%s,%s,%d,%.2f,%s,%s,%s,%s,%s\n",
			w.ID,
			userName,
			w.RealName,
			w.Points,
			w.Amount,
			paymentMethod,
			w.PaymentAccount,
			adminName,
			statusText,
			w.CreatedAt.Format("2006-01-02 15:04:05"),
		)
	}

	// 设置响应头
	filename := fmt.Sprintf("打款任务_%s.csv", time.Now().Format("20060102_150405"))

	// 使用RFC 5987格式编码文件名，支持中文
	// 格式：filename="fallback"; filename*=UTF-8''encoded-filename
	encodedFilename := url.QueryEscape(filename)
	disposition := fmt.Sprintf(`attachment; filename="%s"; filename*=UTF-8''%s`, filename, encodedFilename)

	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", disposition)
	c.Header("Content-Transfer-Encoding", "binary")

	// 添加BOM以支持Excel正确显示中文
	c.Writer.Write([]byte{0xEF, 0xBB, 0xBF})
	c.String(http.StatusOK, csvContent)
}
