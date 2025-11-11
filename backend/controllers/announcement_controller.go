package controllers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"video-system/database"
	"video-system/models"
)

// GetAllAnnouncements 获取所有公告（管理员）- 支持分页和筛选
func GetAllAnnouncements(c *gin.Context) {
	// 获取查询参数
	page := c.DefaultQuery("page", "1")
	pageSize := c.DefaultQuery("page_size", "20")
	status := c.Query("status") // 状态筛选：draft, published, archived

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
	query := database.DB.Model(&models.Announcement{}).Preload("Creator")

	// 状态筛选
	if status != "" && (status == "draft" || status == "published" || status == "archived") {
		query = query.Where("status = ?", status)
	}

	// 获取总数
	var total int64
	query.Count(&total)

	// 分页查询
	var announcements []models.Announcement
	offset := (pageInt - 1) * pageSizeInt
	query.Order("priority DESC, created_at DESC").Offset(offset).Limit(pageSizeInt).Find(&announcements)

	// 返回分页结果
	c.JSON(http.StatusOK, gin.H{
		"data":      announcements,
		"total":     total,
		"page":      pageInt,
		"page_size": pageSizeInt,
	})
}

// GetPublishedAnnouncements 获取已发布的公告（用户）
func GetPublishedAnnouncements(c *gin.Context) {
	// 获取查询参数
	limit := c.DefaultQuery("limit", "10")

	limitInt := 10
	if l, err := strconv.Atoi(limit); err == nil && l > 0 && l <= 50 {
		limitInt = l
	}

	// 查询已发布的公告，按优先级和创建时间排序
	var announcements []models.Announcement
	database.DB.Where("status = ?", models.AnnouncementStatusPublished).
		Preload("Creator").
		Order("priority DESC, published_at DESC, created_at DESC").
		Limit(limitInt).
		Find(&announcements)

	c.JSON(http.StatusOK, announcements)
}

// GetAnnouncement 获取单个公告详情
func GetAnnouncement(c *gin.Context) {
	id := c.Param("id")

	var announcement models.Announcement
	if err := database.DB.Preload("Creator").First(&announcement, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Announcement not found"})
		return
	}

	c.JSON(http.StatusOK, announcement)
}

// CreateAnnouncement 创建公告（管理员）
func CreateAnnouncement(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req models.AnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	announcement := models.Announcement{
		Title:     req.Title,
		Content:   req.Content,
		Status:    req.Status,
		Priority:  req.Priority,
		CreatedBy: userID.(uint),
	}

	// 如果状态是已发布，设置发布时间
	if req.Status == models.AnnouncementStatusPublished {
		now := time.Now()
		announcement.PublishedAt = &now
	}

	if err := database.DB.Create(&announcement).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create announcement"})
		return
	}

	// 重新加载关联数据
	database.DB.Preload("Creator").First(&announcement, announcement.ID)

	c.JSON(http.StatusOK, announcement)
}

// UpdateAnnouncement 更新公告（管理员）
func UpdateAnnouncement(c *gin.Context) {
	id := c.Param("id")

	var announcement models.Announcement
	if err := database.DB.First(&announcement, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Announcement not found"})
		return
	}

	var req models.AnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 如果状态从非发布变为已发布，设置发布时间
	if announcement.Status != models.AnnouncementStatusPublished && req.Status == models.AnnouncementStatusPublished {
		now := time.Now()
		announcement.PublishedAt = &now
	}

	announcement.Title = req.Title
	announcement.Content = req.Content
	announcement.Status = req.Status
	announcement.Priority = req.Priority

	if err := database.DB.Save(&announcement).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update announcement"})
		return
	}

	// 重新加载关联数据
	database.DB.Preload("Creator").First(&announcement, announcement.ID)

	c.JSON(http.StatusOK, announcement)
}

// DeleteAnnouncement 删除公告（管理员）
func DeleteAnnouncement(c *gin.Context) {
	id := c.Param("id")

	var announcement models.Announcement
	if err := database.DB.First(&announcement, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Announcement not found"})
		return
	}

	if err := database.DB.Delete(&announcement).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete announcement"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Announcement deleted successfully"})
}

