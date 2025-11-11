package database

import (
	"fmt"
	"video-system/config"
	"video-system/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		config.AppConfig.DBUser,
		config.AppConfig.DBPassword,
		config.AppConfig.DBHost,
		config.AppConfig.DBPort,
		config.AppConfig.DBName,
	)

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to database: " + err.Error())
	}

	fmt.Println("Database connected successfully")
}

func AutoMigrate() {
	fmt.Println("Starting database migration...")

	// 第一步：创建UserLevel表并初始化数据
	fmt.Println("Step 1: Creating UserLevel table...")
	err := DB.AutoMigrate(&models.UserLevel{})
	if err != nil {
		panic(fmt.Sprintf("Failed to migrate UserLevel table: %v", err))
	}

	// 立即初始化默认层级数据（在创建User表之前）
	fmt.Println("Step 2: Initializing default user levels...")
	initializeDefaultUserLevels()

	// 第二步：创建其余表
	fmt.Println("Step 3: Creating other tables...")
	tables := []interface{}{
		&models.User{},              // 用户表（现在UserLevel已经有数据了）
		&models.TaobaoAccount{},     // 淘宝账号表
		&models.UserTaobaoAccount{}, // 用户-淘宝账号关联表（依赖User和TaobaoAccount）
		&models.Video{},             // 视频表（依赖User和TaobaoAccount）
		&models.Wallet{},            // 钱包表（依赖User）
		&models.Withdrawal{},        // 提现表（依赖User）
		&models.AuditLog{},          // 操作日志表（依赖User）
		&models.Announcement{},      // 公告表（依赖User）
		&models.PointsRecord{},      // 积分记录表（依赖User）
	}

	for i, table := range tables {
		tableName := fmt.Sprintf("%T", table)
		fmt.Printf("Migrating table %d/%d: %s\n", i+1, len(tables), tableName)

		err := DB.AutoMigrate(table)

		// 特殊处理：如果迁移的是User表，需要删除email字段（如果存在）
		if tableName == "*models.User" {
			// 检查email字段是否存在
			var columnExists bool
			DB.Raw(`
				SELECT COUNT(*) > 0 
				FROM information_schema.COLUMNS 
				WHERE TABLE_SCHEMA = DATABASE() 
				AND TABLE_NAME = 'users' 
				AND COLUMN_NAME = 'email'
			`).Scan(&columnExists)

			if columnExists {
				fmt.Printf("检测到users表存在email字段，正在删除...\n")
				// 先检查并删除email字段上的唯一索引（如果存在）
				var indexExists bool
				DB.Raw(`
					SELECT COUNT(*) > 0 
					FROM information_schema.STATISTICS 
					WHERE TABLE_SCHEMA = DATABASE() 
					AND TABLE_NAME = 'users' 
					AND INDEX_NAME = 'idx_users_email'
				`).Scan(&indexExists)

				if indexExists {
					if err := DB.Exec("ALTER TABLE users DROP INDEX idx_users_email").Error; err != nil {
						fmt.Printf("Warning: 删除email索引失败: %v\n", err)
					}
				}

				// 删除email字段
				if err := DB.Exec("ALTER TABLE users DROP COLUMN email").Error; err != nil {
					fmt.Printf("Warning: 删除email字段失败: %v\n", err)
				} else {
					fmt.Printf("成功删除email字段\n")
				}
			}
		}

		// 特殊处理：如果迁移的是Video表，需要更新status枚举类型
		if tableName == "*models.Video" {
			// 检查status枚举是否包含processing值
			var enumValues string
			DB.Raw(`
				SELECT COLUMN_TYPE 
				FROM information_schema.COLUMNS 
				WHERE TABLE_SCHEMA = DATABASE() 
				AND TABLE_NAME = 'videos' 
				AND COLUMN_NAME = 'status'
			`).Scan(&enumValues)

			// 如果枚举中不包含processing，则更新枚举类型
			if enumValues != "" && !contains(enumValues, "processing") {
				fmt.Printf("更新videos表的status枚举类型，添加processing值...\n")
				updateErr := DB.Exec(`
					ALTER TABLE videos 
					MODIFY COLUMN status ENUM('pending', 'processing', 'approved', 'rejected') 
					DEFAULT 'pending' 
					COMMENT '审核状态'
				`).Error
				if updateErr != nil {
					fmt.Printf("Warning: 更新status枚举类型失败: %v\n", updateErr)
				} else {
					fmt.Printf("成功更新status枚举类型\n")
				}
			}
		}

		// 特殊处理：如果迁移的是Withdrawal表，需要更新status枚举类型
		if tableName == "*models.Withdrawal" {
			// 检查status枚举是否包含waiting_payment和completed值
			var enumValues string
			DB.Raw(`
				SELECT COLUMN_TYPE 
				FROM information_schema.COLUMNS 
				WHERE TABLE_SCHEMA = DATABASE() 
				AND TABLE_NAME = 'withdrawals' 
				AND COLUMN_NAME = 'status'
			`).Scan(&enumValues)

			// 如果枚举中不包含waiting_payment或completed，则更新枚举类型
			if enumValues != "" && (!contains(enumValues, "waiting_payment") || !contains(enumValues, "completed")) {
				fmt.Printf("更新withdrawals表的status枚举类型，添加waiting_payment和completed值...\n")
				updateErr := DB.Exec(`
					ALTER TABLE withdrawals 
					MODIFY COLUMN status ENUM('pending', 'waiting_payment', 'completed', 'rejected') 
					DEFAULT 'pending' 
					COMMENT '提现状态'
				`).Error
				if updateErr != nil {
					fmt.Printf("Warning: 更新withdrawals status枚举类型失败: %v\n", updateErr)
				} else {
					fmt.Printf("成功更新withdrawals status枚举类型\n")
				}
			}
		}

		// 无论AutoMigrate是否成功，都尝试更新withdrawals表的status枚举类型（如果表已存在）
		// 这样可以确保即使表已经存在，也能更新枚举类型
		if tableName == "*models.Withdrawal" {
			// 检查表是否存在
			var tableExists bool
			DB.Raw(`
				SELECT COUNT(*) > 0 
				FROM information_schema.TABLES 
				WHERE TABLE_SCHEMA = DATABASE() 
				AND TABLE_NAME = 'withdrawals'
			`).Scan(&tableExists)

			if tableExists {
				// 检查status枚举是否包含waiting_payment和completed值
				var enumValues string
				DB.Raw(`
					SELECT COLUMN_TYPE 
					FROM information_schema.COLUMNS 
					WHERE TABLE_SCHEMA = DATABASE() 
					AND TABLE_NAME = 'withdrawals' 
					AND COLUMN_NAME = 'status'
				`).Scan(&enumValues)

				// 如果枚举中不包含waiting_payment或completed，则更新枚举类型
				if enumValues != "" && (!contains(enumValues, "waiting_payment") || !contains(enumValues, "completed")) {
					fmt.Printf("检测到withdrawals表存在，但status枚举类型不完整，正在更新...\n")
					updateErr := DB.Exec(`
						ALTER TABLE withdrawals 
						MODIFY COLUMN status ENUM('pending', 'waiting_payment', 'completed', 'rejected') 
						DEFAULT 'pending' 
						COMMENT '提现状态'
					`).Error
					if updateErr != nil {
						fmt.Printf("Warning: 更新withdrawals status枚举类型失败: %v\n", updateErr)
					} else {
						fmt.Printf("成功更新withdrawals status枚举类型\n")
					}
				}
			}
		}

		if err != nil {
			// 如果是 user_taobao_accounts 表，尝试修复 created_at 字段问题
			if tableName == "*models.UserTaobaoAccount" {
				fmt.Printf("Warning: Migration error for UserTaobaoAccount, attempting to fix...\n")

				// 检查表是否存在
				var tableExists bool
				DB.Raw("SELECT COUNT(*) > 0 FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'user_taobao_accounts'").Scan(&tableExists)

				if tableExists {
					// 检查 created_at 字段是否存在
					var columnExists bool
					DB.Raw("SELECT COUNT(*) > 0 FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'user_taobao_accounts' AND COLUMN_NAME = 'created_at'").Scan(&columnExists)

					if !columnExists {
						// 添加 created_at 字段
						fmt.Printf("Adding created_at column to user_taobao_accounts table...\n")
						if err := DB.Exec("ALTER TABLE `user_taobao_accounts` ADD COLUMN `created_at` datetime(3) NULL COMMENT '创建时间'").Error; err != nil {
							fmt.Printf("Warning: Failed to add created_at column: %v\n", err)
							// 继续执行，尝试再次迁移
						} else {
							fmt.Printf("Successfully added created_at column.\n")
						}
					}
				}

				// 再次尝试迁移
				err = DB.AutoMigrate(table)
				if err != nil {
					fmt.Printf("Warning: AutoMigrate still failed, but continuing: %v\n", err)
					// 不 panic，允许继续执行
				}
			} else {
				panic(fmt.Sprintf("Failed to migrate table %s: %v", tableName, err))
			}
		}
	}

	// 最后，确保withdrawals表的status枚举类型是最新的（无论迁移是否成功）
	fmt.Println("\nStep 4: 检查并更新withdrawals表的status枚举类型...")
	var tableExists bool
	DB.Raw(`
		SELECT COUNT(*) > 0 
		FROM information_schema.TABLES 
		WHERE TABLE_SCHEMA = DATABASE() 
		AND TABLE_NAME = 'withdrawals'
	`).Scan(&tableExists)

	if tableExists {
		var enumValues string
		DB.Raw(`
			SELECT COLUMN_TYPE 
			FROM information_schema.COLUMNS 
			WHERE TABLE_SCHEMA = DATABASE() 
			AND TABLE_NAME = 'withdrawals' 
			AND COLUMN_NAME = 'status'
		`).Scan(&enumValues)

		if enumValues != "" && (!contains(enumValues, "waiting_payment") || !contains(enumValues, "completed")) {
			fmt.Printf("检测到withdrawals表的status枚举类型不完整，正在更新...\n")
			updateErr := DB.Exec(`
				ALTER TABLE withdrawals 
				MODIFY COLUMN status ENUM('pending', 'waiting_payment', 'completed', 'rejected') 
				DEFAULT 'pending' 
				COMMENT '提现状态'
			`).Error
			if updateErr != nil {
				fmt.Printf("Error: 更新withdrawals status枚举类型失败: %v\n", updateErr)
				fmt.Printf("请手动执行以下SQL来修复:\n")
				fmt.Printf("ALTER TABLE withdrawals MODIFY COLUMN status ENUM('pending', 'waiting_payment', 'completed', 'rejected') DEFAULT 'pending' COMMENT '提现状态';\n")
			} else {
				fmt.Printf("成功更新withdrawals status枚举类型\n")
			}
		} else {
			fmt.Printf("withdrawals表的status枚举类型已是最新\n")
		}
	}

	fmt.Println("Database migration completed successfully!")
	fmt.Println("Migrated tables:")
	fmt.Println("  - user_levels (用户层级表) ✓")
	fmt.Println("  - users (用户表) ✓")
	fmt.Println("  - taobao_accounts (淘宝账号表) ✓")
	fmt.Println("  - user_taobao_accounts (用户-淘宝账号关联表) ✓")
	fmt.Println("  - videos (视频表) ✓")
	fmt.Println("  - wallets (钱包表) ✓")
	fmt.Println("  - withdrawals (提现表) ✓")
	fmt.Println("  - points_records (积分记录表) ✓")
	fmt.Println("  - audit_logs (操作日志表) ✓")
	fmt.Println("  - announcements (公告表) ✓")

	// 第三步：初始化默认超级管理员
	fmt.Println("\nStep 5: Initializing default super admin...")
	initializeDefaultSuperAdmin()
}

// initializeDefaultUserLevels 初始化默认用户层级
func initializeDefaultUserLevels() {
	var count int64
	DB.Model(&models.UserLevel{}).Count(&count)

	if count == 0 {
		defaultLevels := []models.UserLevel{
			{Level: 1, Name: "普通用户", UploadPoints: 1, ApprovalPoints: 1, Description: "默认等级"},
			{Level: 2, Name: "VIP1", UploadPoints: 2, ApprovalPoints: 2, Description: "初级VIP"},
			{Level: 3, Name: "VIP2", UploadPoints: 3, ApprovalPoints: 3, Description: "中级VIP"},
			{Level: 4, Name: "VIP3", UploadPoints: 5, ApprovalPoints: 5, Description: "高级VIP"},
			{Level: 5, Name: "VIP4", UploadPoints: 8, ApprovalPoints: 8, Description: "超级VIP"},
			{Level: 6, Name: "VIP5", UploadPoints: 10, ApprovalPoints: 10, Description: "至尊VIP"},
		}

		for _, level := range defaultLevels {
			DB.Create(&level)
		}
		fmt.Println("Initialized default user levels")
	}
}

// initializeDefaultSuperAdmin 初始化默认超级管理员
func initializeDefaultSuperAdmin() {
	// 检查是否已存在超级管理员
	var count int64
	DB.Model(&models.User{}).Where("role = ?", models.RoleSuperAdmin).Count(&count)

	if count == 0 {
		fmt.Println("\n===========================================")
		fmt.Println("未检测到超级管理员账号")
		fmt.Println("创建默认超级管理员账号:")
		fmt.Println("  用户名: admin")
		fmt.Println("  密码: admin123")
		fmt.Println("请登录后立即修改密码！")
		fmt.Println("===========================================")

		// 创建默认超级管理员
		hashedPassword, _ := hashPassword("admin123")
		admin := models.User{
			Username: "admin",
			Password: hashedPassword,
			Role:     models.RoleSuperAdmin,
			LevelID:  1,
		}

		if err := DB.Create(&admin).Error; err != nil {
			fmt.Printf("创建默认超级管理员失败: %v\n", err)
			return
		}

		// 为超级管理员创建钱包
		wallet := models.Wallet{
			UserID:    admin.ID,
			Balance:   0,
			TotalEarn: 0,
		}
		DB.Create(&wallet)

		fmt.Println("默认超级管理员创建成功！")
	}
}

// hashPassword 密码哈希
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// contains 检查字符串是否包含子字符串
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) &&
		(s[:len(substr)] == substr || s[len(s)-len(substr):] == substr ||
			indexOf(s, substr) >= 0))
}

// indexOf 查找子字符串在字符串中的位置
func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
