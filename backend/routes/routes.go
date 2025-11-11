package routes

import (
	"video-system/controllers"
	"video-system/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRoutes() *gin.Engine {
	r := gin.Default()
	
	// 设置最大上传文件大小为500MB
	r.MaxMultipartMemory = 500 << 20 // 500MB
	
	// 静态文件服务 - 提供上传的文件访问
	r.Static("/uploads", "./uploads")

	// CORS middleware - 允许所有本地开发端口
	// 使用AllowOriginFunc动态检查，允许localhost和127.0.0.1的所有端口
	r.Use(cors.New(cors.Config{
		AllowOriginFunc: func(origin string) bool {
			// 允许所有localhost和127.0.0.1的任意端口，以及私有IP段
			if origin == "" {
				return true
			}
			if len(origin) < 9 {
				return false
			}
			// 检查是否是localhost或127.0.0.1
			if len(origin) >= 17 && origin[:17] == "http://localhost:" {
				return true
			}
			if len(origin) >= 11 && origin[:11] == "http://127.0.0.1:" {
				return true
			}
			// 检查私有IP段
			if len(origin) >= 11 && (origin[:11] == "http://192.168." || origin[:11] == "http://198.18.") {
				return true
			}
			if len(origin) >= 10 && origin[:10] == "http://10." {
				return true
			}
			if len(origin) >= 9 && origin[:9] == "http://172." {
				return true
			}
			return false
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH", "HEAD"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept", "X-Requested-With", "Access-Control-Request-Method", "Access-Control-Request-Headers"},
		ExposeHeaders:    []string{"Content-Length", "Content-Type", "Content-Disposition"},
		AllowCredentials: true,
		MaxAge:           12 * 3600, // 12 hours
	}))

	// Public routes
	api := r.Group("/api")
	{
		api.POST("/register", controllers.Register)
		api.POST("/login", controllers.Login)
	}

	// Third-party tool routes (需要管理员权限)
	thirdParty := r.Group("/api/third-party")
	thirdParty.Use(middleware.AuthMiddleware(), middleware.AdminMiddleware())
	{
		// 获取待审核视频（自动变为审核中状态）
		thirdParty.GET("/videos/pending", controllers.GetPendingVideoForReview)
		// 获取处理中的视频用于检查审核状态（状态为processing，contentId不为空）
		// 注意：这个路由必须在 /videos/:video_id/:content_id 之前，避免路由冲突
		thirdParty.GET("/videos/check", controllers.GetProcessingVideoForCheck)
		// 下载视频（需要管理员权限）
		thirdParty.GET("/videos/:video_id/download", controllers.DownloadVideoForReview)
		// 更新视频的contentId（第三方工具下载后回传，需要管理员权限）
		// 支持两种方式：PUT /videos/:video_id/content-id (JSON) 或 GET /videos/:video_id/:content_id (路径参数)
		thirdParty.PUT("/videos/:video_id/content-id", controllers.UpdateVideoContentID)
		thirdParty.GET("/videos/:video_id/:content_id", controllers.UpdateVideoContentID)
		// 提交审核结果
		thirdParty.POST("/videos/:video_id/review", controllers.SubmitVideoReviewResult)
	}

	// Protected routes for all users
	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	{
		// User profile
		protected.GET("/profile", controllers.GetProfile)
		protected.PUT("/profile", controllers.UpdateProfile)
		protected.POST("/upload/avatar", controllers.UploadAvatar)
		protected.PUT("/profile/wechat-push-token", controllers.UpdateWechatPushToken)

		// Video operations
		protected.POST("/upload", controllers.UploadVideo)
		protected.POST("/upload/qr-code", controllers.UploadQRCode)
		protected.GET("/videos/my", controllers.GetMyVideos)

		// Wallet operations
		protected.GET("/wallet", controllers.GetWallet)
		protected.PUT("/wallet/payment-info", controllers.UpdatePaymentInfo)
		protected.POST("/withdraw", controllers.RequestWithdrawal)
		protected.GET("/withdrawals/my", controllers.GetMyWithdrawals)
		protected.GET("/points/records", controllers.GetPointsRecords)

		// User levels (read only for users)
		protected.GET("/levels", controllers.GetAllUserLevels)

		// Announcements (read only for users)
		protected.GET("/announcements", controllers.GetPublishedAnnouncements)
		protected.GET("/announcements/:id", controllers.GetAnnouncement)

		// Taobao accounts (for users)
		protected.GET("/taobao-accounts/my", controllers.GetUserTaobaoAccounts)
	}

	// Admin routes
	admin := r.Group("/api/admin")
	admin.Use(middleware.AuthMiddleware(), middleware.AdminMiddleware())
	{
		// Video management
		admin.GET("/videos", controllers.GetAllVideosForReview)
		admin.POST("/videos/:id/approve", controllers.ApproveVideo)
		admin.POST("/videos/:id/reject", controllers.RejectVideo)

		// Withdrawal management
		admin.GET("/withdrawals", controllers.GetAllWithdrawals)
		admin.POST("/withdrawals/:id/approval", controllers.ApproveWithdrawal)

		// User management
		admin.GET("/users", controllers.GetAllUsers)
		admin.POST("/users/role-level", controllers.UpdateUserRoleAndLevel)
		admin.GET("/users/wallet", controllers.GetUserWallet)
		
		// Admin wallet management
		admin.GET("/wallet", controllers.GetAdminWallet)
		admin.GET("/points-records", controllers.GetAdminPointsRecords)

		// User level management
		admin.GET("/levels", controllers.GetAllUserLevels)
		admin.POST("/levels", controllers.CreateUserLevel)
		admin.PUT("/levels/:id", controllers.UpdateUserLevel)
		admin.DELETE("/levels/:id", controllers.DeleteUserLevel)

		// Audit log management
		admin.GET("/audit-logs", controllers.GetAllAuditLogs)
		admin.GET("/audit-logs/stats", controllers.GetAuditLogStats)

		// Announcement management
		admin.GET("/announcements", controllers.GetAllAnnouncements)
		admin.POST("/announcements", controllers.CreateAnnouncement)
		admin.GET("/announcements/:id", controllers.GetAnnouncement)
		admin.PUT("/announcements/:id", controllers.UpdateAnnouncement)
		admin.DELETE("/announcements/:id", controllers.DeleteAnnouncement)

		// Taobao account management
		admin.GET("/taobao-accounts", controllers.GetAllTaobaoAccounts)
		admin.POST("/taobao-accounts", controllers.CreateTaobaoAccount)
		admin.GET("/taobao-accounts/:id", controllers.GetTaobaoAccount)
		admin.PUT("/taobao-accounts/:id", controllers.UpdateTaobaoAccount)
		admin.DELETE("/taobao-accounts/:id", controllers.DeleteTaobaoAccount)
		admin.POST("/taobao-accounts/:id/assign-users", controllers.AssignUsersToTaobaoAccount)
		admin.GET("/taobao-accounts/:id/users", controllers.GetTaobaoAccountAssignedUsers)
		admin.POST("/taobao-accounts/:id/revoke", controllers.RevokeTaobaoAccount)
		// 保留旧的API以兼容（如果需要）
		admin.POST("/taobao-accounts/assign", controllers.AssignTaobaoAccountsToUser)
		admin.GET("/users/:user_id/taobao-accounts", controllers.GetUserAssignedAccounts)
	}

	// Super admin only routes
	superAdmin := r.Group("/api/super-admin")
	superAdmin.Use(middleware.AuthMiddleware(), middleware.SuperAdminMiddleware())
	{
		// 手动添加积分
		superAdmin.POST("/users/add-points", controllers.AddPointsToUser)
		// 手动扣除积分
		superAdmin.POST("/users/deduct-points", controllers.DeductPointsFromUser)
		// 分配用户给管理员
		superAdmin.POST("/users/assign-to-admin", controllers.AssignUsersToAdmin)
		// 取消用户的管理员分配
		superAdmin.POST("/users/unassign-from-admin", controllers.UnassignUsersFromAdmin)
		// 给管理员添加积分
		superAdmin.POST("/admins/add-points", controllers.AddPointsToAdmin)
		// 提现管理
		superAdmin.GET("/withdrawals/waiting-payment", controllers.GetWaitingPaymentWithdrawals)
		superAdmin.GET("/withdrawals/export", controllers.ExportWithdrawals)
		superAdmin.POST("/withdrawals/:id/complete-payment", controllers.CompleteWithdrawalPayment)
		superAdmin.GET("/withdrawals/:id/audit-logs", controllers.GetWithdrawalAuditLogs)
	}

	return r
}
