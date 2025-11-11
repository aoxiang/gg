package controllers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"video-system/database"
	"video-system/models"
	"video-system/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// GetPendingVideoForReview 获取一个待审核的视频（下载时自动变为审核中状态）
func GetPendingVideoForReview(c *gin.Context) {
	// 获取工具ID和名称
	toolID := c.GetHeader("X-Tool-ID")
	if toolID == "" {
		toolID = c.Query("tool_id")
	}
	if toolID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "工具ID必填，请通过X-Tool-ID请求头或tool_id参数提供"})
		return
	}

	toolName := c.GetHeader("X-Tool-Name")
	if toolName == "" {
		toolName = c.Query("tool_name")
	}
	if toolName == "" {
		toolName = "未知工具"
	}

	// 使用数据库事务和行锁来确保并发安全
	var video models.Video
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		// 查找一个待处理的视频（状态为pending）
		// 使用SELECT FOR UPDATE锁定行，防止并发问题
		// MySQL 不支持 SKIP LOCKED，但我们可以先查询然后立即锁定
		err := tx.Where("status = ?", models.VideoStatusPending).
			Order("created_at ASC").
			Limit(1).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&video).Error

		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return gorm.ErrRecordNotFound
			}
			return err
		}

		// 再次验证状态（防止在查询和更新之间状态被改变）
		if video.Status != models.VideoStatusPending {
			return fmt.Errorf("视频状态已改变，当前状态：%s", video.Status)
		}

		// 更新视频状态为审核中
		now := time.Now()
		video.Status = models.VideoStatusProcessing
		video.ProcessingToolID = toolID
		video.ProcessingToolName = toolName
		video.ProcessingStartedAt = &now

		return tx.Save(&video).Error
	})

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "暂无待审核的视频"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取视频失败: " + err.Error()})
		return
	}

	// 预加载关联数据
	database.DB.Preload("User").Preload("TaobaoAccount").First(&video, video.ID)

	c.JSON(http.StatusOK, gin.H{
		"video":        video,
		"download_url": fmt.Sprintf("/api/third-party/videos/%d/download", video.ID),
	})
}

// DownloadVideoForReview 下载视频文件（用于审核，需要管理员权限）
func DownloadVideoForReview(c *gin.Context) {
	videoID := c.Param("video_id")
	adminID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "需要管理员权限"})
		return
	}
	adminIDUint := adminID.(uint)

	var video models.Video
	if err := database.DB.First(&video, videoID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "视频不存在"})
		return
	}

	// 检查管理员是否有权限管理该用户的视频
	if err := utils.CheckAdminCanManageUser(adminIDUint, video.UserID); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	// 验证视频状态必须是审核中
	if video.Status != models.VideoStatusProcessing {
		c.JSON(http.StatusBadRequest, gin.H{"error": "视频状态不是审核中，无法下载"})
		return
	}

	// 检查文件是否存在
	if _, err := os.Stat(video.FilePath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "视频文件不存在"})
		return
	}

	// 设置响应头
	filename := filepath.Base(video.FilePath)
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("Content-Type", "application/octet-stream")
	c.File(video.FilePath)
}

// SubmitVideoReviewResult 提交视频审核结果
func SubmitVideoReviewResult(c *gin.Context) {
	videoID := c.Param("video_id")

	var req struct {
		Status  string `json:"status" binding:"required,oneof=approved rejected"`
		Message string `json:"message"` // 审核说明（可选）
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 使用事务更新视频状态
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		var video models.Video
		if err := tx.First(&video, videoID).Error; err != nil {
			return err
		}

		// 验证视频状态必须是审核中
		if video.Status != models.VideoStatusProcessing {
			return fmt.Errorf("视频状态不是审核中，当前状态：%s", video.Status)
		}

		// 更新视频状态
		oldStatus := video.Status
		video.Status = models.VideoStatus(req.Status)

		// 清除处理工具信息
		video.ProcessingToolID = ""
		video.ProcessingToolName = ""
		video.ProcessingStartedAt = nil

		if err := tx.Save(&video).Error; err != nil {
			return err
		}

		// 如果状态变为已通过，给用户积分（根据用户层级）
		if req.Status == "approved" && oldStatus != models.VideoStatusApproved {
			// 获取用户的层级信息
			var user models.User
			if err := tx.Preload("Level").First(&user, video.UserID).Error; err == nil {
				// 根据用户的层级设置获取审核通过获得的积分
				points := 10 // 默认积分
				levelName := "默认"
				if user.Level != nil {
					if user.Level.ApprovalPoints > 0 {
						points = user.Level.ApprovalPoints
					}
					levelName = user.Level.Name
				}

				var wallet models.Wallet
				if err := tx.Where("user_id = ?", video.UserID).First(&wallet).Error; err != nil {
					// 如果钱包不存在，创建一个
					wallet = models.Wallet{
						UserID:    video.UserID,
						Balance:   0,
						TotalEarn: 0,
					}
					if err := tx.Create(&wallet).Error; err != nil {
						return fmt.Errorf("创建用户钱包失败: %v", err)
					}
				}

				balanceBefore := wallet.Balance
				wallet.Balance += points
				wallet.TotalEarn += float64(points) * 0.01
				if err := tx.Save(&wallet).Error; err != nil {
					return fmt.Errorf("增加用户积分失败: %v", err)
				}

				// 记录积分变动
				videoIDUint := video.ID
				utils.CreatePointsRecord(
					video.UserID,
					models.PointsChangeTypeVideoApprove,
					points,
					balanceBefore,
					wallet.Balance,
					fmt.Sprintf("视频审核通过获得积分（层级：%s，%d积分）", levelName, points),
					&videoIDUint,
					"video",
				)
			}
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取更新后的视频信息
	var video models.Video
	database.DB.First(&video, videoID)

	// 记录操作日志
	details := map[string]interface{}{
		"video_id":  videoID,
		"status":    req.Status,
		"message":   req.Message,
		"tool_id":   video.ProcessingToolID,
		"tool_name": video.ProcessingToolName,
	}
	utils.CreateAuditLog(
		models.AuditLogTypeVideoApprove,
		video.UserID,
		nil, // 第三方工具操作，没有操作者用户ID
		video.ID,
		"video",
		"third_party_review",
		fmt.Sprintf("第三方工具审核视频，结果：%s", req.Status),
		details,
		c,
	)

	c.JSON(http.StatusOK, gin.H{
		"message": "审核结果提交成功",
		"video":   video,
	})
}

// UpdateVideoContentID 更新视频的contentId（第三方工具下载视频后回传，需要管理员权限）
// 支持两种方式：
// 1. PUT /api/third-party/videos/:video_id/content-id (JSON请求体)
// 2. GET /api/third-party/videos/:video_id/:content_id (路径参数)
func UpdateVideoContentID(c *gin.Context) {
	videoID := c.Param("video_id")
	adminID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "需要管理员权限"})
		return
	}
	adminIDUint := adminID.(uint)
	var contentID string

	// 优先从路径参数获取（GET方法）
	if contentIDParam := c.Param("content_id"); contentIDParam != "" && contentIDParam != "content-id" {
		contentID = contentIDParam
	} else {
		// 从JSON请求体获取（PUT方法）
		var req struct {
			ContentID string `json:"content_id" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "content_id必填"})
			return
		}
		contentID = req.ContentID
	}

	if contentID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "content_id必填"})
		return
	}

	// 使用事务更新视频的contentId
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		var video models.Video
		if err := tx.First(&video, videoID).Error; err != nil {
			return err
		}

		// 检查管理员是否有权限管理该用户的视频
		if err := utils.CheckAdminCanManageUser(adminIDUint, video.UserID); err != nil {
			return err
		}

		// 验证视频状态必须是审核中（只有正在处理的视频才能更新contentId）
		if video.Status != models.VideoStatusProcessing {
			return fmt.Errorf("视频状态不是审核中，无法更新contentId，当前状态：%s", video.Status)
		}

		// 更新contentId
		video.ContentID = &contentID

		return tx.Save(&video).Error
	})

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取更新后的视频信息
	var video models.Video
	database.DB.First(&video, videoID)

	c.JSON(http.StatusOK, gin.H{
		"message": "contentId更新成功",
		"video":   video,
	})
}

// GetProcessingVideoForCheck 获取一条处理中的视频（状态为processing，contentId不为空）
// 用于第三方工具检查视频审核状态，并更新processing_started_at为当前时间
// 要求10分钟内只能获取这个视频一次（通过processing_started_at判断）
func GetProcessingVideoForCheck(c *gin.Context) {
	// 计算10分钟前的时间
	tenMinutesAgo := time.Now().Add(-10 * time.Minute)

	// 使用数据库事务和行锁来确保并发安全
	var video models.Video
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		// 查找一个符合条件的视频（状态为processing，contentId不为空）
		// 且processing_started_at为NULL或超过10分钟（确保10分钟内只能获取一次）
		// 使用SELECT FOR UPDATE锁定行，防止并发问题
		// MySQL 不支持 SKIP LOCKED，但我们可以先查询然后立即锁定
		err := tx.Where("status = ?", models.VideoStatusProcessing).
			Where("content_id IS NOT NULL").
			Where("content_id != ''").
			Where("(processing_started_at IS NULL OR processing_started_at < ?)", tenMinutesAgo).
			Order("processing_started_at IS NULL DESC, processing_started_at ASC").
			Limit(1).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&video).Error

		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return gorm.ErrRecordNotFound
			}
			return err
		}

		// 再次验证条件（防止在查询和更新之间状态被改变）
		if video.Status != models.VideoStatusProcessing {
			return fmt.Errorf("视频状态已改变，当前状态：%s", video.Status)
		}
		if video.ContentID == nil || *video.ContentID == "" {
			return fmt.Errorf("视频contentId为空")
		}
		// 验证时间限制：如果processing_started_at不为空，必须超过10分钟
		if video.ProcessingStartedAt != nil && !video.ProcessingStartedAt.Before(tenMinutesAgo) {
			return fmt.Errorf("视频在10分钟内已被获取过，请稍后再试")
		}

		// 更新processing_started_at为当前时间（标记为正在检查）
		now := time.Now()
		video.ProcessingStartedAt = &now

		return tx.Save(&video).Error
	})

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "暂无符合条件的处理中视频"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取视频失败: " + err.Error()})
		return
	}

	// 预加载关联数据
	database.DB.Preload("User").Preload("TaobaoAccount").First(&video, video.ID)

	c.JSON(http.StatusOK, gin.H{
		"video":   video,
		"message": "已获取视频用于检查审核状态，processing_started_at已更新",
	})
}
