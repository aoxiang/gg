# 数据模型说明

## 1. User 用户表

### 字段定义
- `ID` (uint): 主键，自增
- `Username` (string): 用户名，唯一索引，最大长度50
- `Email` (string): 邮箱，唯一索引，最大长度100
- `Password` (string): 密码（加密存储），最大长度255
- `CreatedAt` (time.Time): 创建时间，自动设置
- `UpdatedAt` (time.Time): 更新时间，自动更新
- `DeletedAt` (gorm.DeletedAt): 软删除时间戳

### 关联关系
- **一对多**: `Videos` - 用户拥有的视频列表
- **一对一**: `Wallet` - 用户的钱包
- **一对多**: `Withdrawals` - 用户的提现记录

### 验证规则
- Username: 必填，3-20个字符
- Email: 必填，邮箱格式
- Password: 必填，最少6个字符

---

## 2. Video 视频表

### 字段定义
- `ID` (uint): 主键，自增
- `UserID` (uint): 用户ID，外键，索引
- `Title` (string): 视频标题，必填，最大长度200
- `Description` (string): 视频描述，文本类型
- `FilePath` (string): 文件路径，必填，最大长度500
- `FileSize` (int64): 文件大小（字节），默认0
- `Status` (VideoStatus): 审核状态，枚举类型
  - `pending`: 待审核
  - `approved`: 已通过
  - `rejected`: 已拒绝
- `CreatedAt` (time.Time): 创建时间，自动设置

### 关联关系
- **多对一**: `User` - 所属用户，级联删除

### 状态枚举
```go
const (
    VideoStatusPending  VideoStatus = "pending"
    VideoStatusApproved VideoStatus = "approved"
    VideoStatusRejected VideoStatus = "rejected"
)
```

---

## 3. Wallet 钱包表

### 字段定义
- `ID` (uint): 主键，自增
- `UserID` (uint): 用户ID，外键，唯一索引
- `Balance` (int): 积分余额，默认0
- `TotalEarn` (float64): 累计收益（元），默认0
- `CreatedAt` (time.Time): 创建时间，自动设置
- `UpdatedAt` (time.Time): 更新时间，自动更新

### 关联关系
- **多对一**: `User` - 所属用户，级联删除

### 方法
- `GetBalanceInYuan()`: 获取余额对应的金额（1积分=0.1元）

### 积分规则
- 上传视频：+1 积分
- 视频审核通过：+1 积分
- 1 积分 = ¥0.1

---

## 4. Withdrawal 提现表

### 字段定义
- `ID` (uint): 主键，自增
- `UserID` (uint): 用户ID，外键，索引
- `Amount` (float64): 提现金额（元），必填，默认0
- `Points` (int): 消耗积分，必填，默认0
- `Status` (WithdrawalStatus): 提现状态，枚举类型
  - `pending`: 待处理
  - `approved`: 已通过
  - `rejected`: 已拒绝
- `CreatedAt` (time.Time): 创建时间，自动设置

### 关联关系
- **多对一**: `User` - 所属用户，级联删除

### 状态枚举
```go
const (
    WithdrawalStatusPending  WithdrawalStatus = "pending"
    WithdrawalStatusApproved WithdrawalStatus = "approved"
    WithdrawalStatusRejected WithdrawalStatus = "rejected"
)
```

### 提现流程
1. 用户申请提现，扣除积分
2. 管理员审核
3. 如果拒绝，积分退回钱包

---

## 数据库关系图

```
User (1) ──< (N) Video
  │
  │ (1)
  │
  └─── (1) Wallet
  │
  │ (1)
  │
  └───< (N) Withdrawal
```

---

## 使用示例

### 创建用户和钱包
```go
user := models.User{
    Username: "testuser",
    Email:    "test@example.com",
    Password: hashedPassword,
}
db.Create(&user)

wallet := models.Wallet{
    UserID:    user.ID,
    Balance:   0,
    TotalEarn: 0,
}
db.Create(&wallet)
```

### 上传视频并增加积分
```go
video := models.Video{
    UserID:   userID,
    Title:    "My Video",
    FilePath: "/path/to/video.mp4",
    Status:   models.VideoStatusPending,
}
db.Create(&video)

// 增加积分
wallet.Balance += 1
db.Save(&wallet)
```

### 审核通过视频
```go
video.Status = models.VideoStatusApproved
db.Save(&video)

// 增加积分和累计收益
wallet.Balance += 1
wallet.TotalEarn += 0.1
db.Save(&wallet)
```

### 申请提现
```go
withdrawal := models.Withdrawal{
    UserID: userID,
    Points: 100,
    Amount: 10.0, // 100积分 = 10元
    Status: models.WithdrawalStatusPending,
}
db.Create(&withdrawal)

// 扣除积分
wallet.Balance -= 100
db.Save(&wallet)
```

