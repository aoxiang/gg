package controllers

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"video-system/database"
	"video-system/models"
	"video-system/utils"

	"github.com/gin-gonic/gin"
)

// GetAllTaobaoAccounts 获取所有淘宝账号（管理员）- 支持分页和查询
func GetAllTaobaoAccounts(c *gin.Context) {
	// 获取查询参数
	category := strings.TrimSpace(c.Query("category"))                   // 类目搜索
	description := strings.TrimSpace(c.Query("description"))             // 描述搜索
	userKeyword := strings.TrimSpace(c.Query("user_keyword"))            // 用户账号搜索（用户名）
	assignmentStatus := c.Query("assignment_status")                     // 分配状态筛选：assigned, unassigned
	sortBy := strings.TrimSpace(c.Query("sort_by"))                      // 排序字段
	sortOrder := strings.TrimSpace(c.DefaultQuery("sort_order", "desc")) // 排序方向：asc, desc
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
	query := database.DB.Model(&models.TaobaoAccount{})

	// 如果是普通管理员，只显示自己创建的淘宝账号
	if managedUserIDs != nil {
		// 普通管理员只能看到自己创建的淘宝账号
		query = query.Where("admin_user_id = ?", adminIDUint)
	}

	// 类目搜索
	if category != "" {
		searchPattern := "%" + category + "%"
		query = query.Where("category LIKE ?", searchPattern)
	}

	// 描述搜索
	if description != "" {
		searchPattern := "%" + description + "%"
		query = query.Where("description LIKE ?", searchPattern)
	}

	// 用户账号搜索：通过关联表搜索
	if userKeyword != "" {
		searchPattern := "%" + userKeyword + "%"
		query = query.Where("id IN (SELECT DISTINCT uta.taobao_account_id FROM user_taobao_accounts uta JOIN users u ON uta.user_id = u.id WHERE u.username LIKE ?)", searchPattern)
	}

	// 分配状态筛选
	if assignmentStatus != "" && (assignmentStatus == "assigned" || assignmentStatus == "unassigned") {
		if assignmentStatus == "assigned" {
			// 已分配：存在关联记录
			query = query.Where("id IN (SELECT DISTINCT taobao_account_id FROM user_taobao_accounts)")
		} else {
			// 未分配：不存在关联记录
			query = query.Where("id NOT IN (SELECT DISTINCT taobao_account_id FROM user_taobao_accounts)")
		}
	}

	// 获取总数
	var total int64
	query.Count(&total)

	// 先获取所有符合条件的数据（不分页），因为需要计算统计字段后才能排序
	var accounts []models.TaobaoAccount
	if err := query.Order("created_at DESC").Find(&accounts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch taobao accounts"})
		return
	}

	// 为每个账号添加分配状态和用户信息
	type AssignedUser struct {
		ID       uint   `json:"id"`
		Username string `json:"username"`
	}

	type TaobaoAccountWithStatus struct {
		models.TaobaoAccount
		AssignmentStatus string         `json:"assignment_status"`
		AssignedUsers    []AssignedUser `json:"assigned_users"`
		TotalVideos      int64          `json:"total_videos"`    // 视频总数量
		ApprovedVideos   int64          `json:"approved_videos"` // 审核通过数量
		TodayVideos      int64          `json:"today_videos"`    // 当日上传数量
		ApprovalRate     float64        `json:"approval_rate"`   // 通过率（百分比）
		AssignmentTime   *string        `json:"assignment_time"` // 分配时间（最早的分配时间）
	}

	result := make([]TaobaoAccountWithStatus, 0, len(accounts))
	for _, account := range accounts {
		// 获取已分配的用户
		var userAccounts []models.UserTaobaoAccount
		userAccountsQuery := database.DB.Where("taobao_account_id = ?", account.ID).
			Preload("User").
			Order("created_at ASC") // 按创建时间升序，获取最早的分配时间

		// 如果是普通管理员，只显示分配给该管理员管理的用户
		if managedUserIDs != nil {
			userAccountsQuery = userAccountsQuery.Where("user_id IN ?", managedUserIDs)
		}

		userAccountsQuery.Find(&userAccounts)

		assignedUsers := make([]AssignedUser, 0, len(userAccounts))
		var assignmentTime *string
		if len(userAccounts) > 0 {
			// 获取最早的分配时间
			timeStr := userAccounts[0].CreatedAt.Format("2006-01-02 15:04:05")
			assignmentTime = &timeStr
		}

		for _, ua := range userAccounts {
			assignedUsers = append(assignedUsers, AssignedUser{
				ID:       ua.User.ID,
				Username: ua.User.Username,
			})
		}

		assignmentStatusStr := "unassigned"
		if len(assignedUsers) > 0 {
			assignmentStatusStr = "assigned"
		}

		// 统计视频数据
		var totalVideos int64
		var approvedVideos int64
		var todayVideos int64

		// 视频总数量
		database.DB.Model(&models.Video{}).Where("taobao_account_id = ?", account.ID).Count(&totalVideos)

		// 审核通过数量
		database.DB.Model(&models.Video{}).Where("taobao_account_id = ? AND status = ?", account.ID, "approved").Count(&approvedVideos)

		// 当日上传数量
		today := time.Now().Format("2006-01-02")
		database.DB.Model(&models.Video{}).Where("taobao_account_id = ? AND DATE(created_at) = ?", account.ID, today).Count(&todayVideos)

		// 计算通过率
		var approvalRate float64
		if totalVideos > 0 {
			approvalRate = float64(approvedVideos) / float64(totalVideos) * 100
		}

		result = append(result, TaobaoAccountWithStatus{
			TaobaoAccount:    account,
			AssignmentStatus: assignmentStatusStr,
			AssignedUsers:    assignedUsers,
			TotalVideos:      totalVideos,
			ApprovedVideos:   approvedVideos,
			TodayVideos:      todayVideos,
			ApprovalRate:     approvalRate,
			AssignmentTime:   assignmentTime,
		})
	}

	// 如果指定了排序字段，进行内存排序（因为统计字段需要计算后才能排序）
	// 确保 sortOrder 是有效的值
	if sortOrder != "asc" && sortOrder != "desc" {
		sortOrder = "desc"
	}

	if sortBy != "" && (sortBy == "total_videos" || sortBy == "approved_videos" || sortBy == "today_videos" || sortBy == "approval_rate" || sortBy == "assignment_time") {
		sort.Slice(result, func(i, j int) bool {
			if sortOrder == "asc" {
				switch sortBy {
				case "total_videos":
					return result[i].TotalVideos < result[j].TotalVideos
				case "approved_videos":
					return result[i].ApprovedVideos < result[j].ApprovedVideos
				case "today_videos":
					return result[i].TodayVideos < result[j].TodayVideos
				case "approval_rate":
					return result[i].ApprovalRate < result[j].ApprovalRate
				case "assignment_time":
					if result[i].AssignmentTime == nil && result[j].AssignmentTime == nil {
						return false
					}
					if result[i].AssignmentTime == nil {
						return true
					}
					if result[j].AssignmentTime == nil {
						return false
					}
					return *result[i].AssignmentTime < *result[j].AssignmentTime
				}
			} else {
				switch sortBy {
				case "total_videos":
					return result[i].TotalVideos > result[j].TotalVideos
				case "approved_videos":
					return result[i].ApprovedVideos > result[j].ApprovedVideos
				case "today_videos":
					return result[i].TodayVideos > result[j].TodayVideos
				case "approval_rate":
					return result[i].ApprovalRate > result[j].ApprovalRate
				case "assignment_time":
					if result[i].AssignmentTime == nil && result[j].AssignmentTime == nil {
						return false
					}
					if result[i].AssignmentTime == nil {
						return false
					}
					if result[j].AssignmentTime == nil {
						return true
					}
					return *result[i].AssignmentTime > *result[j].AssignmentTime
				}
			}
			return false
		})
	} else if sortBy == "" {
		// 如果没有指定排序，默认按创建时间降序
		sort.Slice(result, func(i, j int) bool {
			return result[i].CreatedAt.After(result[j].CreatedAt)
		})
	}

	// 排序后再进行分页
	total = int64(len(result))
	offset := (pageInt - 1) * pageSizeInt

	// 确保 offset 不为负数
	if offset < 0 {
		offset = 0
	}

	// 进行分页切片
	var pagedResult []TaobaoAccountWithStatus
	if offset >= len(result) {
		// 如果 offset 超出范围，返回空数组
		pagedResult = []TaobaoAccountWithStatus{}
	} else {
		end := offset + pageSizeInt
		if end > len(result) {
			end = len(result)
		}
		pagedResult = result[offset:end]
	}

	// 返回分页结果
	c.JSON(http.StatusOK, gin.H{
		"data":      pagedResult,
		"total":     total,
		"page":      pageInt,
		"page_size": pageSizeInt,
	})
}

// GetTaobaoAccount 获取单个淘宝账号
func GetTaobaoAccount(c *gin.Context) {
	id := c.Param("id")

	// 获取当前管理员ID
	adminID, _ := c.Get("user_id")
	adminIDUint := adminID.(uint)

	// 获取管理员管理的用户ID列表
	managedUserIDs, err := utils.GetManagedUserIDs(adminIDUint)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	var account models.TaobaoAccount
	query := database.DB

	// 如果是普通管理员，只能查看自己创建的淘宝账号
	if managedUserIDs != nil {
		query = query.Where("admin_user_id = ?", adminIDUint)
	}

	if err := query.First(&account, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Taobao account not found"})
		return
	}
	c.JSON(http.StatusOK, account)
}

// CreateTaobaoAccount 创建淘宝账号（管理员）
func CreateTaobaoAccount(c *gin.Context) {
	var req models.TaobaoAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取当前管理员ID
	adminID, _ := c.Get("user_id")
	adminIDUint := adminID.(uint)

	account := models.TaobaoAccount{
		AccountName: req.AccountName,
		Category:    req.Category,
		Status:      req.Status,
		Description: req.Description,
		AdminUserID: &adminIDUint, // 自动设置为当前管理员
	}
	// 设置每日上传限制，如果未指定则使用默认值5
	if req.DailyUploadLimit != nil {
		account.DailyUploadLimit = *req.DailyUploadLimit
	} else {
		account.DailyUploadLimit = 5 // 默认值
	}

	if err := database.DB.Create(&account).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create taobao account"})
		return
	}

	c.JSON(http.StatusOK, account)
}

// UpdateTaobaoAccount 更新淘宝账号（管理员）
func UpdateTaobaoAccount(c *gin.Context) {
	id := c.Param("id")

	// 获取当前管理员ID
	adminID, _ := c.Get("user_id")
	adminIDUint := adminID.(uint)

	// 获取管理员管理的用户ID列表
	managedUserIDs, err := utils.GetManagedUserIDs(adminIDUint)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	var account models.TaobaoAccount
	query := database.DB

	// 如果是普通管理员，只能更新自己创建的淘宝账号
	if managedUserIDs != nil {
		query = query.Where("admin_user_id = ?", adminIDUint)
	}

	if err := query.First(&account, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Taobao account not found"})
		return
	}

	var req models.TaobaoAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	account.AccountName = req.AccountName
	account.Category = req.Category
	account.Status = req.Status
	account.Description = req.Description
	// 更新每日上传限制（如果提供了）
	if req.DailyUploadLimit != nil {
		account.DailyUploadLimit = *req.DailyUploadLimit
	}

	if err := database.DB.Save(&account).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update taobao account"})
		return
	}

	c.JSON(http.StatusOK, account)
}

// DeleteTaobaoAccount 删除淘宝账号（管理员）
func DeleteTaobaoAccount(c *gin.Context) {
	id := c.Param("id")

	// 获取当前管理员ID
	adminID, _ := c.Get("user_id")
	adminIDUint := adminID.(uint)

	// 获取管理员管理的用户ID列表
	managedUserIDs, err := utils.GetManagedUserIDs(adminIDUint)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	var account models.TaobaoAccount
	query := database.DB

	// 如果是普通管理员，只能删除自己创建的淘宝账号
	if managedUserIDs != nil {
		query = query.Where("admin_user_id = ?", adminIDUint)
	}

	if err := query.First(&account, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Taobao account not found"})
		return
	}

	if err := database.DB.Delete(&account).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete taobao account"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Taobao account deleted successfully"})
}

// GetUserTaobaoAccounts 获取用户分配的淘宝账号列表
func GetUserTaobaoAccounts(c *gin.Context) {
	userID, _ := c.Get("user_id")
	userIDUint := userID.(uint)

	// 获取当前用户信息，包括其管理员ID
	var user models.User
	if err := database.DB.First(&user, userIDUint).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// 如果用户没有管理员，返回空列表
	if user.AdminUserID == nil {
		c.JSON(http.StatusOK, []models.TaobaoAccount{})
		return
	}

	// 查询分配给该用户的淘宝账号
	var userAccounts []models.UserTaobaoAccount
	if err := database.DB.Where("user_id = ?", userIDUint).
		Preload("TaobaoAccount").
		Find(&userAccounts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user taobao accounts: " + err.Error()})
		return
	}

	// 获取今天的日期（只比较日期部分，忽略时间）
	today := time.Now().Format("2006-01-02")
	todayStart, _ := time.Parse("2006-01-02", today)

	// 定义响应结构体，包含今日上传数量
	type TaobaoAccountWithTodayCount struct {
		models.TaobaoAccount
		TodayUploadCount int `json:"today_upload_count"`
	}

	// 提取淘宝账号信息，只返回由该用户的管理员创建的账号
	accounts := make([]TaobaoAccountWithTodayCount, 0, len(userAccounts))
	for _, ua := range userAccounts {
		// 检查淘宝账号是否存在、状态为active，且是由该用户的管理员创建的
		if ua.TaobaoAccount.ID != 0 &&
			ua.TaobaoAccount.Status == "active" &&
			ua.TaobaoAccount.AdminUserID != nil &&
			*ua.TaobaoAccount.AdminUserID == *user.AdminUserID {
			// 查询该用户今天对该账号已上传的视频数量
			var todayUploadCount int64
			database.DB.Model(&models.Video{}).
				Where("user_id = ? AND taobao_account_id = ? AND DATE(created_at) = ?",
					userIDUint, ua.TaobaoAccount.ID, todayStart.Format("2006-01-02")).
				Count(&todayUploadCount)

			accounts = append(accounts, TaobaoAccountWithTodayCount{
				TaobaoAccount:    ua.TaobaoAccount,
				TodayUploadCount: int(todayUploadCount),
			})
		}
	}

	c.JSON(http.StatusOK, accounts)
}

// AssignTaobaoAccountsToUser 给用户分配淘宝账号（管理员）
func AssignTaobaoAccountsToUser(c *gin.Context) {
	var req models.UserTaobaoAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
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

	// 检查管理员是否有权限管理该用户
	if err := utils.CheckAdminCanManageUser(adminIDUint, req.UserID); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	// 检查用户是否存在
	var user models.User
	if err := database.DB.First(&user, req.UserID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// 开始事务
	tx := database.DB.Begin()

	// 创建新的分配（不删除现有分配，允许一个用户拥有多个淘宝账号）
	for _, accountID := range req.TaobaoAccountIDs {
		// 检查淘宝账号是否存在，并且是当前管理员创建的
		var account models.TaobaoAccount
		accountQuery := tx

		// 如果是普通管理员，只能分配自己创建的淘宝账号
		if managedUserIDs != nil {
			accountQuery = accountQuery.Where("admin_user_id = ?", adminIDUint)
		}

		if err := accountQuery.First(&account, accountID).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusForbidden, gin.H{"error": fmt.Sprintf("淘宝账号 %d 不存在或您无权使用", accountID)})
			return
		}

		// 检查是否已经存在（防止重复分配）
		var existing models.UserTaobaoAccount
		if err := tx.Where("user_id = ? AND taobao_account_id = ?", req.UserID, accountID).First(&existing).Error; err == nil {
			// 如果已存在，跳过
			continue
		}

		// 使用原生 SQL 插入，避免 created_at 字段问题
		userAccount := models.UserTaobaoAccount{
			UserID:          req.UserID,
			TaobaoAccountID: accountID,
		}

		// 尝试创建，如果失败（可能是 created_at 字段问题），使用原生 SQL 插入
		if err := tx.Create(&userAccount).Error; err != nil {
			// 如果错误是关于 created_at 字段，使用原生 SQL 插入
			if strings.Contains(err.Error(), "created_at") {
				// 检查表是否有 created_at 字段
				var count int64
				tx.Raw("SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'user_taobao_accounts' AND COLUMN_NAME = 'created_at'").Scan(&count)

				if count == 0 {
					// 表没有 created_at 字段，先添加字段
					if addErr := tx.Exec("ALTER TABLE `user_taobao_accounts` ADD COLUMN `created_at` datetime(3) NULL COMMENT '创建时间'").Error; addErr != nil {
						// 如果添加字段失败，使用不包含 created_at 的 SQL
						if err := tx.Exec("INSERT INTO user_taobao_accounts (user_id, taobao_account_id) VALUES (?, ?)", req.UserID, accountID).Error; err != nil {
							tx.Rollback()
							c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to assign taobao account %d: %v", accountID, err)})
							return
						}
					} else {
						// 字段添加成功，使用包含 created_at 的 SQL
						if err := tx.Exec("INSERT INTO user_taobao_accounts (user_id, taobao_account_id, created_at) VALUES (?, ?, ?)", req.UserID, accountID, time.Now()).Error; err != nil {
							tx.Rollback()
							c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to assign taobao account %d: %v", accountID, err)})
							return
						}
					}
				} else {
					// 表有 created_at 字段，使用包含 created_at 的 SQL
					if err := tx.Exec("INSERT INTO user_taobao_accounts (user_id, taobao_account_id, created_at) VALUES (?, ?, ?)", req.UserID, accountID, time.Now()).Error; err != nil {
						tx.Rollback()
						c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to assign taobao account %d: %v", accountID, err)})
						return
					}
				}
			} else {
				// 其他错误，直接返回
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to assign taobao account %d: %v", accountID, err)})
				return
			}
		}
	}

	tx.Commit()

	// 返回更新后的用户淘宝账号列表
	var userAccounts []models.UserTaobaoAccount
	database.DB.Where("user_id = ?", req.UserID).
		Preload("TaobaoAccount").
		Find(&userAccounts)

	accounts := make([]models.TaobaoAccount, 0, len(userAccounts))
	for _, ua := range userAccounts {
		accounts = append(accounts, ua.TaobaoAccount)
	}

	c.JSON(http.StatusOK, accounts)
}

// GetUserAssignedAccounts 获取指定用户已分配的淘宝账号（管理员）
func GetUserAssignedAccounts(c *gin.Context) {
	userID := c.Param("user_id")

	userIDUint, err := strconv.ParseUint(userID, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	var userAccounts []models.UserTaobaoAccount
	if err := database.DB.Where("user_id = ?", uint(userIDUint)).
		Preload("TaobaoAccount").
		Find(&userAccounts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user taobao accounts"})
		return
	}

	// 提取淘宝账号ID列表
	accountIDs := make([]uint, 0, len(userAccounts))
	for _, ua := range userAccounts {
		accountIDs = append(accountIDs, ua.TaobaoAccountID)
	}

	c.JSON(http.StatusOK, gin.H{"account_ids": accountIDs})
}

// TaobaoAccountAssignUsersRequest 淘宝账号分配用户请求结构
type TaobaoAccountAssignUsersRequest struct {
	UserIDs []uint `json:"user_ids" binding:"required,min=1"`
}

// AssignUsersToTaobaoAccount 给淘宝账号分配用户（管理员）
func AssignUsersToTaobaoAccount(c *gin.Context) {
	accountID := c.Param("id")

	accountIDUint, err := strconv.ParseUint(accountID, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid taobao account ID"})
		return
	}

	var req TaobaoAccountAssignUsersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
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

	// 检查淘宝账号是否存在，并且是当前管理员创建的
	var account models.TaobaoAccount
	accountQuery := database.DB

	// 如果是普通管理员，只能操作自己创建的淘宝账号
	if managedUserIDs != nil {
		accountQuery = accountQuery.Where("admin_user_id = ?", adminIDUint)
	}

	if err := accountQuery.First(&account, uint(accountIDUint)).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "淘宝账号不存在或您无权操作"})
		return
	}

	// 开始事务
	tx := database.DB.Begin()

	// 先删除该淘宝账号的所有现有分配（只删除分配给该管理员管理的用户的分配）
	deleteQuery := tx.Where("taobao_account_id = ?", uint(accountIDUint))
	if managedUserIDs != nil {
		// 如果是普通管理员，只删除分配给该管理员管理的用户的分配
		deleteQuery = deleteQuery.Where("user_id IN ?", managedUserIDs)
	}

	if err := deleteQuery.Delete(&models.UserTaobaoAccount{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to clear existing assignments"})
		return
	}

	// 创建新的分配
	for _, userID := range req.UserIDs {
		// 检查管理员是否有权限管理该用户
		if err := utils.CheckAdminCanManageUser(adminIDUint, userID); err != nil {
			tx.Rollback()
			c.JSON(http.StatusForbidden, gin.H{"error": fmt.Sprintf("用户 %d: %s", userID, err.Error())})
			return
		}

		// 检查用户是否存在
		var user models.User
		if err := tx.First(&user, userID).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("User %d not found", userID)})
			return
		}

		// 检查是否已经存在（防止重复分配）
		var existing models.UserTaobaoAccount
		if err := tx.Where("user_id = ? AND taobao_account_id = ?", userID, uint(accountIDUint)).First(&existing).Error; err == nil {
			// 如果已存在，跳过（因为我们已经删除了所有现有分配，这里应该不会发生）
			continue
		}

		// 使用原生 SQL 插入，避免 created_at 字段问题
		// 先尝试使用模型创建
		userAccount := models.UserTaobaoAccount{
			UserID:          userID,
			TaobaoAccountID: uint(accountIDUint),
		}

		// 尝试创建，如果失败（可能是 created_at 字段问题），使用原生 SQL 插入
		if err := tx.Create(&userAccount).Error; err != nil {
			// 如果错误是关于 created_at 字段，先尝试修复表结构，然后使用原生 SQL 插入
			if strings.Contains(err.Error(), "created_at") {
				// 检查表是否有 created_at 字段
				var count int64
				tx.Raw("SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'user_taobao_accounts' AND COLUMN_NAME = 'created_at'").Scan(&count)

				if count == 0 {
					// 表没有 created_at 字段，先添加字段
					if addErr := tx.Exec("ALTER TABLE `user_taobao_accounts` ADD COLUMN `created_at` datetime(3) NULL COMMENT '创建时间'").Error; addErr != nil {
						// 如果添加字段失败，使用不包含 created_at 的 SQL
						if err := tx.Exec("INSERT INTO user_taobao_accounts (user_id, taobao_account_id) VALUES (?, ?)", userID, uint(accountIDUint)).Error; err != nil {
							tx.Rollback()
							c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to assign user %d: %v", userID, err)})
							return
						}
					} else {
						// 字段添加成功，使用包含 created_at 的 SQL
						if err := tx.Exec("INSERT INTO user_taobao_accounts (user_id, taobao_account_id, created_at) VALUES (?, ?, ?)", userID, uint(accountIDUint), time.Now()).Error; err != nil {
							tx.Rollback()
							c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to assign user %d: %v", userID, err)})
							return
						}
					}
				} else {
					// 表有 created_at 字段，使用包含 created_at 的 SQL
					if err := tx.Exec("INSERT INTO user_taobao_accounts (user_id, taobao_account_id, created_at) VALUES (?, ?, ?)", userID, uint(accountIDUint), time.Now()).Error; err != nil {
						tx.Rollback()
						c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to assign user %d: %v", userID, err)})
						return
					}
				}
			} else {
				// 其他错误，直接返回
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to assign user %d: %v", userID, err)})
				return
			}
		}
	}

	tx.Commit()

	// 返回更新后的用户列表
	var userAccounts []models.UserTaobaoAccount
	database.DB.Where("taobao_account_id = ?", uint(accountIDUint)).
		Preload("User").
		Find(&userAccounts)

	userIDs := make([]uint, 0, len(userAccounts))
	for _, ua := range userAccounts {
		userIDs = append(userIDs, ua.UserID)
	}

	c.JSON(http.StatusOK, gin.H{"user_ids": userIDs})
}

// GetTaobaoAccountAssignedUsers 获取指定淘宝账号已分配的用户（管理员）
func GetTaobaoAccountAssignedUsers(c *gin.Context) {
	accountID := c.Param("id")

	accountIDUint, err := strconv.ParseUint(accountID, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid taobao account ID"})
		return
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

	var userAccounts []models.UserTaobaoAccount
	query := database.DB.Where("taobao_account_id = ?", uint(accountIDUint)).Preload("User")

	// 如果是普通管理员，只显示分配给该管理员管理的用户
	if managedUserIDs != nil {
		query = query.Where("user_id IN ?", managedUserIDs)
	}

	if err := query.Find(&userAccounts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch assigned users"})
		return
	}

	// 返回用户信息列表（包含ID、用户名）
	users := make([]map[string]interface{}, 0, len(userAccounts))
	userIDs := make([]uint, 0, len(userAccounts))
	for _, ua := range userAccounts {
		userIDs = append(userIDs, ua.UserID)
		users = append(users, map[string]interface{}{
			"id":       ua.User.ID,
			"username": ua.User.Username,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"user_ids": userIDs,
		"users":    users,
	})
}

// RevokeTaobaoAccount 收回淘宝账号（移除所有用户分配）
func RevokeTaobaoAccount(c *gin.Context) {
	accountID := c.Param("id")

	accountIDUint, err := strconv.ParseUint(accountID, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid taobao account ID"})
		return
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

	// 检查淘宝账号是否存在
	var account models.TaobaoAccount
	if err := database.DB.First(&account, uint(accountIDUint)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Taobao account not found"})
		return
	}

	// 如果是普通管理员，只删除分配给该管理员管理的用户的分配
	query := database.DB.Where("taobao_account_id = ?", uint(accountIDUint))
	if managedUserIDs != nil {
		query = query.Where("user_id IN ?", managedUserIDs)
	}

	if err := query.Delete(&models.UserTaobaoAccount{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to revoke taobao account"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Taobao account revoked successfully"})
}
