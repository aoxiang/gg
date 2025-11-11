package utils

import (
	"fmt"
	"video-system/database"
	"video-system/models"
)

// CheckAdminCanManageUser 检查管理员是否有权限管理指定用户
// 超级管理员可以管理所有用户，普通管理员只能管理自己管理的用户
func CheckAdminCanManageUser(adminID uint, targetUserID uint) error {
	// 获取管理员信息
	var admin models.User
	if err := database.DB.First(&admin, adminID).Error; err != nil {
		return fmt.Errorf("管理员不存在")
	}

	// 超级管理员可以管理所有用户
	if admin.Role == models.RoleSuperAdmin {
		return nil
	}

	// 普通管理员只能管理自己管理的用户
	if admin.Role == models.RoleAdmin {
		var targetUser models.User
		if err := database.DB.First(&targetUser, targetUserID).Error; err != nil {
			return fmt.Errorf("目标用户不存在")
		}

		// 检查目标用户的管理员ID是否等于当前管理员ID
		if targetUser.AdminUserID == nil || *targetUser.AdminUserID != adminID {
			return fmt.Errorf("您没有权限管理该用户")
		}

		return nil
	}

	return fmt.Errorf("您不是管理员")
}

// GetManagedUserIDs 获取管理员管理的所有用户ID列表
// 超级管理员返回nil（表示所有用户），普通管理员返回管理的用户ID列表
func GetManagedUserIDs(adminID uint) ([]uint, error) {
	var admin models.User
	if err := database.DB.First(&admin, adminID).Error; err != nil {
		return nil, fmt.Errorf("管理员不存在")
	}

	// 超级管理员可以管理所有用户，返回nil表示不限制
	if admin.Role == models.RoleSuperAdmin {
		return nil, nil
	}

	// 普通管理员只能管理自己管理的用户
	if admin.Role == models.RoleAdmin {
		var managedUsers []models.User
		if err := database.DB.Where("admin_user_id = ?", adminID).Find(&managedUsers).Error; err != nil {
			return nil, err
		}

		userIDs := make([]uint, len(managedUsers))
		for i, user := range managedUsers {
			userIDs[i] = user.ID
		}

		return userIDs, nil
	}

	return nil, fmt.Errorf("您不是管理员")
}

