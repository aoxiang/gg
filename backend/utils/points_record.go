package utils

import (
	"video-system/database"
	"video-system/models"
)

// CreatePointsRecord 创建积分记录
func CreatePointsRecord(userID uint, changeType models.PointsChangeType, points int, balanceBefore int, balanceAfter int, description string, relatedID *uint, relatedType string) error {
	record := models.PointsRecord{
		UserID:        userID,
		ChangeType:    changeType,
		Points:        points,
		BalanceBefore: balanceBefore,
		BalanceAfter:  balanceAfter,
		Description:   description,
		RelatedID:     relatedID,
		RelatedType:   relatedType,
	}

	// 创建积分记录
	if err := database.DB.Create(&record).Error; err != nil {
		return err
	}

	// 发送微信推送通知（异步，不阻塞主流程）
	print(description)
	print(userID)
	print(points)
	print(balanceBefore)
	print(balanceAfter)
	print(changeType)
	go SendPointsChangeNotification(userID, points, balanceBefore, balanceAfter, changeType, description)

	return nil
}
