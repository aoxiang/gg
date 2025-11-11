package controllers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"

	"video-system/config"
	"video-system/database"
	"video-system/models"
	"video-system/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func UploadVideo(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req models.VideoUploadRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证商品ID必须是12位数字
	matched, _ := regexp.MatchString(`^\d{12}$`, req.ProductID)
	if !matched {
		c.JSON(http.StatusBadRequest, gin.H{"error": "商品ID必须是12位数字"})
		return
	}

	file, err := c.FormFile("video")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Video file is required"})
		return
	}

	// 检查文件大小（500MB限制）
	const maxFileSize = 500 * 1024 * 1024 // 500MB
	if file.Size > maxFileSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件大小不能超过500MB"})
		return
	}

	// 打开上传的文件
	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open file"})
		return
	}
	defer src.Close()

	// 计算文件的MD5值
	md5Hash, err := utils.CalculateFileMD5FromReader(src)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to calculate file MD5"})
		return
	}

	// 检查数据库中是否已存在相同MD5的视频
	var existingVideo models.Video
	if err := database.DB.Where("md5 = ?", md5Hash).First(&existingVideo).Error; err == nil {
		// 如果找到了相同MD5的视频，拒绝上传
		c.JSON(http.StatusConflict, gin.H{
			"error":             "该视频已存在，不能重复上传",
			"existing_video_id": existingVideo.ID,
		})
		return
	}

	// 检查每日上传限制（如果指定了淘宝账号）
	if req.TaobaoAccountID != nil && *req.TaobaoAccountID > 0 {
		// 获取淘宝账号信息
		var taobaoAccount models.TaobaoAccount
		if err := database.DB.First(&taobaoAccount, *req.TaobaoAccountID).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "淘宝账号不存在"})
			return
		}

		// 获取今天的日期（只比较日期部分，忽略时间）
		today := time.Now().Format("2006-01-02")
		todayStart, _ := time.Parse("2006-01-02", today)

		// 查询该用户今天对该淘宝账号已上传的视频数量
		var todayUploadCount int64
		database.DB.Model(&models.Video{}).
			Where("user_id = ? AND taobao_account_id = ? AND DATE(created_at) = ?", 
				userID, *req.TaobaoAccountID, todayStart.Format("2006-01-02")).
			Count(&todayUploadCount)

		// 检查是否超过每日上传限制
		if int(todayUploadCount) >= taobaoAccount.DailyUploadLimit {
			c.JSON(http.StatusForbidden, gin.H{
				"error": fmt.Sprintf("今日上传数量已达上限（%d个），请明天再试", taobaoAccount.DailyUploadLimit),
				"daily_upload_limit": taobaoAccount.DailyUploadLimit,
				"today_upload_count": todayUploadCount,
			})
			return
		}
	}

	// 重置文件指针到开头，以便保存文件
	src.Seek(0, io.SeekStart)

	// Create upload directory if not exists
	uploadDir := config.AppConfig.UploadDir
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create upload directory"})
		return
	}

	// Save file
	filename := filepath.Join(uploadDir, strconv.Itoa(int(userID.(uint)))+"_"+strconv.FormatInt(time.Now().Unix(), 10)+"_"+file.Filename)
	dst, err := os.Create(filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create file"})
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		os.Remove(filename) // 如果保存失败，删除已创建的文件
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	// Create video record
	video := models.Video{
		UserID:          userID.(uint),
		Title:           req.Title,
		Description:     "", // 描述字段保留但不再使用
		ProductID:       req.ProductID,
		FilePath:        filename,
		FileSize:        file.Size,
		MD5:             &md5Hash,
		Status:          models.VideoStatusPending,
		TaobaoAccountID: req.TaobaoAccountID,
	}

	if err := database.DB.Create(&video).Error; err != nil {
		os.Remove(filename) // 如果数据库保存失败，删除已保存的文件
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create video record"})
		return
	}

	// 不给上传积分，只有审核通过才给积分

	c.JSON(http.StatusOK, video)
}

func GetMyVideos(c *gin.Context) {
	userID, _ := c.Get("user_id")

	// 获取查询参数
	page := c.DefaultQuery("page", "1")
	pageSize := c.DefaultQuery("page_size", "10")
	status := c.Query("status")        // 审核状态：pending, approved, rejected
	startDate := c.Query("start_date") // 开始日期：YYYY-MM-DD
	endDate := c.Query("end_date")     // 结束日期：YYYY-MM-DD

	// 转换分页参数
	pageInt := 1
	pageSizeInt := 10
	if p, err := strconv.Atoi(page); err == nil && p > 0 {
		pageInt = p
	}
	if ps, err := strconv.Atoi(pageSize); err == nil && ps > 0 && ps <= 100 {
		pageSizeInt = ps
	}

	// 构建基础查询
	baseQuery := database.DB.Model(&models.Video{}).Where("user_id = ?", userID)

	// 状态筛选
	if status != "" && (status == "pending" || status == "approved" || status == "rejected") {
		baseQuery = baseQuery.Where("status = ?", status)
	}

	// 时间段筛选
	if startDate != "" {
		baseQuery = baseQuery.Where("DATE(created_at) >= ?", startDate)
	}
	if endDate != "" {
		baseQuery = baseQuery.Where("DATE(created_at) <= ?", endDate)
	}

	// 获取总数
	var total int64
	baseQuery.Count(&total)

	// 分页查询
	var videos []models.Video
	offset := (pageInt - 1) * pageSizeInt
	baseQuery.Preload("TaobaoAccount").Order("created_at DESC").Offset(offset).Limit(pageSizeInt).Find(&videos)

	// 返回分页结果
	c.JSON(http.StatusOK, gin.H{
		"data":      videos,
		"total":     total,
		"page":      pageInt,
		"page_size": pageSizeInt,
	})
}

func GetAllVideos(c *gin.Context) {
	var videos []models.Video
	database.DB.Preload("User").Order("created_at DESC").Find(&videos)

	c.JSON(http.StatusOK, videos)
}

func GetVideo(c *gin.Context) {
	id := c.Param("id")

	var video models.Video
	if err := database.DB.Preload("User").First(&video, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Video not found"})
		return
	}

	c.JSON(http.StatusOK, video)
}

func ApproveVideo(c *gin.Context) {
	id := c.Param("id")
	adminID, _ := c.Get("user_id")
	adminIDUint := adminID.(uint)

	var video models.Video
	if err := database.DB.First(&video, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Video not found"})
		return
	}

	// 检查管理员是否有权限管理该用户的视频
	if err := utils.CheckAdminCanManageUser(adminIDUint, video.UserID); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	if video.Status == models.VideoStatusApproved {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Video already approved"})
		return
	}

	video.Status = models.VideoStatusApproved
	database.DB.Save(&video)

	// 获取用户的层级信息，根据层级设置给用户积分
	var user models.User
	if err := database.DB.Preload("Level").First(&user, video.UserID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户信息失败"})
		return
	}

	// 根据用户的层级设置获取审核通过获得的积分
	points := 10 // 默认积分
	if user.Level != nil && user.Level.ApprovalPoints > 0 {
		points = user.Level.ApprovalPoints
	}

	// 使用事务确保数据一致性
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		// 1. 从管理员的积分中扣除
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

		// 检查管理员积分是否足够
		if adminWallet.Balance < points {
			return fmt.Errorf("管理员积分不足，当前余额：%d，需要：%d", adminWallet.Balance, points)
		}

		// 扣除管理员积分
		adminBalanceBefore := adminWallet.Balance
		adminWallet.Balance -= points
		if err := tx.Save(&adminWallet).Error; err != nil {
			return fmt.Errorf("扣除管理员积分失败: %v", err)
		}

		// 记录管理员积分变动
		videoID := video.ID
		levelName := "默认"
		if user.Level != nil {
			levelName = user.Level.Name
		}
		utils.CreatePointsRecord(
			adminIDUint,
			models.PointsChangeTypeManualDeduct,
			-points, // 负数表示扣除
			adminBalanceBefore,
			adminWallet.Balance,
			fmt.Sprintf("审核通过用户视频（用户层级：%s），扣除%d积分给用户", levelName, points),
			&videoID,
			"video",
		)

		// 2. 给用户增加积分
		var userWallet models.Wallet
		if err := tx.Where("user_id = ?", video.UserID).First(&userWallet).Error; err != nil {
			// 如果用户没有钱包，创建一个
			userWallet = models.Wallet{
				UserID:    video.UserID,
				Balance:   0,
				TotalEarn: 0,
			}
			if err := tx.Create(&userWallet).Error; err != nil {
				return fmt.Errorf("创建用户钱包失败: %v", err)
			}
		}

		userBalanceBefore := userWallet.Balance
		userWallet.Balance += points
		userWallet.TotalEarn += float64(points) * 0.01 // 1积分 = 0.01元
		if err := tx.Save(&userWallet).Error; err != nil {
			return fmt.Errorf("增加用户积分失败: %v", err)
		}

		// 记录用户积分变动
		utils.CreatePointsRecord(
			video.UserID,
			models.PointsChangeTypeVideoApprove,
			points,
			userBalanceBefore,
			userWallet.Balance,
			fmt.Sprintf("视频审核通过获得积分（层级：%s，%d积分）", levelName, points),
			&videoID,
			"video",
		)

		return nil
	})

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 记录审核通过日志
	operatorID, _ := c.Get("user_id")
	operatorIDUint := operatorID.(uint)
	details := map[string]interface{}{
		"video_id": video.ID,
		"title":    video.Title,
		"points":   points,
	}
	utils.CreateAuditLog(
		models.AuditLogTypeVideoApprove,
		video.UserID,
		&operatorIDUint,
		video.ID,
		"video",
		"approve",
		fmt.Sprintf("管理员审核通过视频：%s，奖励%d积分", video.Title, points),
		details,
		c,
	)

	c.JSON(http.StatusOK, video)
}

func RejectVideo(c *gin.Context) {
	id := c.Param("id")
	adminID, _ := c.Get("user_id")
	adminIDUint := adminID.(uint)

	var video models.Video
	if err := database.DB.First(&video, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Video not found"})
		return
	}

	// 检查管理员是否有权限管理该用户的视频
	if err := utils.CheckAdminCanManageUser(adminIDUint, video.UserID); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	video.Status = models.VideoStatusRejected
	database.DB.Save(&video)

	// 记录拒绝日志
	operatorID, _ := c.Get("user_id")
	operatorIDUint := operatorID.(uint)
	details := map[string]interface{}{
		"video_id": video.ID,
		"title":    video.Title,
	}
	utils.CreateAuditLog(
		models.AuditLogTypeVideoReject,
		video.UserID,
		&operatorIDUint,
		video.ID,
		"video",
		"reject",
		fmt.Sprintf("管理员拒绝视频：%s", video.Title),
		details,
		c,
	)

	c.JSON(http.StatusOK, video)
}

func DeleteVideo(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("user_id")

	var video models.Video
	if err := database.DB.First(&video, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Video not found"})
		return
	}

	if video.UserID != userID.(uint) {
		c.JSON(http.StatusForbidden, gin.H{"error": "Not authorized"})
		return
	}

	// Delete file
	os.Remove(video.FilePath)

	database.DB.Delete(&video)
	c.JSON(http.StatusOK, gin.H{"message": "Video deleted successfully"})
}

// UploadQRCode 上传二维码图片
func UploadQRCode(c *gin.Context) {
	userID, _ := c.Get("user_id")

	file, err := c.FormFile("qr_code")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "QR code file is required"})
		return
	}

	qrType := c.PostForm("type") // alipay or wechat
	if qrType != "alipay" && qrType != "wechat" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid QR code type"})
		return
	}

	// 检查文件大小（5MB限制）
	const maxFileSize = 5 * 1024 * 1024 // 5MB
	if file.Size > maxFileSize {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件大小不能超过5MB"})
		return
	}

	// 检查文件类型
	allowedTypes := []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}
	ext := filepath.Ext(file.Filename)
	allowed := false
	for _, t := range allowedTypes {
		if ext == t {
			allowed = true
			break
		}
	}
	if !allowed {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的文件类型，仅支持 jpg, jpeg, png, gif, webp"})
		return
	}

	// Create upload directory if not exists
	uploadDir := filepath.Join(config.AppConfig.UploadDir, "qr-codes")
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create upload directory"})
		return
	}

	// Save file with unique name
	filename := filepath.Join(uploadDir, strconv.Itoa(int(userID.(uint)))+"_"+qrType+"_"+strconv.FormatInt(time.Now().Unix(), 10)+ext)
	if err := c.SaveUploadedFile(file, filename); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	// Return URL (relative path)
	url := "/uploads/qr-codes/" + filepath.Base(filename)
	c.JSON(http.StatusOK, gin.H{"url": url})
}
