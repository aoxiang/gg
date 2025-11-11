package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	"video-system/config"
	"video-system/database"
	"video-system/models"
)

// PushPlusResponse PushPlus API响应
type PushPlusResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data string `json:"data,omitempty"`
}

// SendWechatPush 发送微信推送消息
// userID: 用户ID
// title: 消息标题
// content: 消息内容
// template: 消息模板（可选，默认为"html"）
func SendWechatPush(userID uint, title string, content string, template ...string) error {
	// 获取用户的推送token
	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		return fmt.Errorf("用户不存在: %v", err)
	}

	// 优先使用用户的token，如果没有则使用全局token
	token := user.WechatPushToken
	if token == "" {
		token = config.AppConfig.PushPlusToken
	}

	// 如果都没有配置，则不发送推送
	if token == "" {
		return nil // 静默失败，不返回错误
	}

	// 确定模板类型（如果指定了模板类型则使用，否则默认使用txt避免显示字段标签）
	templateType := "txt" // 默认使用txt模板，避免显示"工单名称"和"设备名称"等标签
	if len(template) > 0 && template[0] != "" {
		templateType = template[0]
	}

	// 构建请求数据
	// 注意：PushPlus的微信模板消息会显示"工单名称"和"设备名称"标签
	// 解决方案：将title和content合并到content中，title设置为简短提示
	// 或者用户需要在PushPlus公众号发送"激活消息"来激活客服消息功能
	requestData := map[string]interface{}{
		"token":    token,
		"title":    "积分变动通知",                                // 使用固定标题，避免显示为工单名称
		"content":  fmt.Sprintf("%s\n\n%s", title, content), // 将备注说明和积分信息合并到content中
		"template": templateType,
	}

	jsonData, err := json.Marshal(requestData)
	if err != nil {
		return fmt.Errorf("序列化请求数据失败: %v", err)
	}

	// 发送HTTP请求
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	req, err := http.NewRequest("POST", "https://www.pushplus.plus/send", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("创建请求失败: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("发送请求失败: %v", err)
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取响应失败: %v", err)
	}

	// 记录响应体以便调试（仅在前100个字符）
	responseStr := string(body)
	if len(responseStr) > 100 {
		fmt.Printf("PushPlus API响应: %s...\n", responseStr[:100])
	} else {
		fmt.Printf("PushPlus API响应: %s\n", responseStr)
	}

	// 解析响应
	var pushResp PushPlusResponse
	if err := json.Unmarshal(body, &pushResp); err != nil {
		// 如果解析失败，返回原始响应
		return fmt.Errorf("解析响应失败: %v, 原始响应: %s", err, responseStr)
	}

	// 检查响应状态（PushPlus返回code=200表示成功）
	if pushResp.Code != 200 {
		// 提供更详细的错误信息
		errorMsg := fmt.Sprintf("推送失败 (code: %d, msg: %s)", pushResp.Code, pushResp.Msg)
		if pushResp.Code == 401 {
			errorMsg += " - Token无效或已过期，请检查Token是否正确"
		} else if pushResp.Code == 403 {
			errorMsg += " - 未实名认证或超过每日推送限制（200条）"
		} else if pushResp.Code == 500 {
			errorMsg += " - PushPlus服务器错误，请稍后重试"
		}
		return fmt.Errorf(errorMsg)
	}

	return nil
}

// SendPointsChangeNotification 发送积分变动通知
func SendPointsChangeNotification(userID uint, points int, balanceBefore int, balanceAfter int, changeType models.PointsChangeType, description string) {
	// 验证余额是否正确：变动后余额应该等于变动前余额加上变动积分
	expectedBalanceAfter := balanceBefore + points
	if balanceAfter != expectedBalanceAfter {
		// 如果余额不匹配，记录警告并使用计算后的正确值
		fmt.Printf("警告：积分变动余额不匹配 (用户ID: %d, 变动前: %d, 变动积分: %d, 期望变动后: %d, 实际变动后: %d)，使用期望值\n",
			userID, balanceBefore, points, expectedBalanceAfter, balanceAfter)
		balanceAfter = expectedBalanceAfter
	}

	// 使用备注说明作为标题
	title := description

	var pointsText string
	if points > 0 {
		pointsText = fmt.Sprintf("+%d", points)
	} else {
		pointsText = fmt.Sprintf("%d", points)
	}

	// 构建消息内容（纯文本格式，只显示变动后的余额）
	content := fmt.Sprintf("%s 积分\n当前余额：%d 积分",
		pointsText,
		balanceAfter,
	)

	// 异步发送推送（不阻塞主流程）
	// 使用txt模板，避免显示"工单名称"和"设备名称"等标签
	go func() {
		if err := SendWechatPush(userID, title, content, "txt"); err != nil {
			// 记录错误但不影响主流程
			fmt.Printf("发送微信推送失败 (用户ID: %d): %v\n", userID, err)
		}
	}()
}

// getChangeTypeText 获取变动类型的中文描述
func getChangeTypeText(changeType models.PointsChangeType) string {
	switch changeType {
	case models.PointsChangeTypeVideoApprove:
		return "视频审核通过"
	case models.PointsChangeTypeWithdrawal:
		return "提现扣除"
	case models.PointsChangeTypeWithdrawalBack:
		return "提现退回"
	case models.PointsChangeTypeManualAdd:
		return "管理员手动添加"
	case models.PointsChangeTypeManualDeduct:
		return "管理员手动扣除"
	default:
		return "未知类型"
	}
}
