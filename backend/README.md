# 视频任务系统 - 后端

## 技术栈
- Golang + Gin框架
- GORM + MySQL
- JWT认证

## 安装和运行

1. 安装依赖：
```bash
go mod download
```

2. 配置数据库：
- 创建MySQL数据库
- 复制 `.env.example` 为 `.env`
- 修改 `.env` 中的数据库配置

3. 运行服务：
```bash
go run main.go
```

服务将在 `http://localhost:8080` 启动

## API接口

### 认证接口
- `POST /api/register` - 用户注册
- `POST /api/login` - 用户登录
- `GET /api/profile` - 获取用户信息（需要认证）

### 视频接口
- `POST /api/videos/upload` - 上传视频（需要认证）
- `GET /api/videos/my` - 获取我的视频（需要认证）
- `GET /api/videos` - 获取所有视频（需要认证）
- `GET /api/videos/:id` - 获取视频详情（需要认证）
- `PUT /api/videos/:id/approve` - 审核通过视频（需要认证）
- `PUT /api/videos/:id/reject` - 审核拒绝视频（需要认证）
- `DELETE /api/videos/:id` - 删除视频（需要认证）

### 钱包接口
- `GET /api/wallet` - 获取钱包信息（需要认证）
- `GET /api/transactions` - 获取交易记录（需要认证）
- `POST /api/withdrawals` - 申请提现（需要认证）
- `GET /api/withdrawals/my` - 获取我的提现记录（需要认证）
- `GET /api/withdrawals` - 获取所有提现记录（需要认证）
- `PUT /api/withdrawals/:id/approve` - 审核通过提现（需要认证）
- `PUT /api/withdrawals/:id/reject` - 审核拒绝提现（需要认证）

