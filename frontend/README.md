# 视频任务系统 - 前端

## 技术栈
- Vue 3 + TypeScript
- Element Plus
- Axios
- Vue Router
- Pinia

## 安装和运行

1. 安装依赖：
```bash
npm install
```

2. 启动开发服务器：
```bash
npm run dev
```

前端将在 `http://localhost:5173` 启动

## 构建生产版本

```bash
npm run build
```

## 项目结构

```
frontend/
├── src/
│   ├── api/           # API请求封装
│   ├── router/        # 路由配置
│   ├── store/         # 状态管理
│   ├── views/         # 页面组件
│   │   ├── Login.vue          # 登录页
│   │   ├── Register.vue       # 注册页
│   │   ├── Dashboard.vue      # 首页/仪表盘
│   │   ├── Videos.vue         # 视频管理页
│   │   ├── Wallet.vue         # 钱包页
│   │   ├── Withdrawals.vue    # 提现页
│   │   └── Admin.vue          # 管理页
│   ├── App.vue        # 根组件
│   └── main.ts        # 入口文件
├── index.html
├── package.json
└── vite.config.ts
```

## 功能页面

### 1. 登录/注册
- 用户注册和登录
- JWT令牌认证

### 2. 首页（Dashboard）
- 显示当前积分
- 显示可提现金额
- 显示我的视频数量
- 最近上传的视频列表

### 3. 视频管理
- 上传视频（支持文件上传）
- 查看我的视频列表
- 删除视频
- 查看视频审核状态

### 4. 钱包
- 查看当前积分
- 查看可提现金额
- 查看累计收益
- 积分规则说明

### 5. 提现
- 申请提现
- 查看提现记录
- 查看提现状态

### 6. 管理（Admin）
- 视频审核（通过/拒绝）
- 提现审核（通过/拒绝）

## API配置

前端通过代理访问后端API：
- 开发环境：`http://localhost:5173/api` -> `http://localhost:8080/api`
- 生产环境需要配置实际的后端地址

## 注意事项

1. 确保后端服务在 `http://localhost:8080` 运行
2. 首次使用需要先注册账号
3. 上传视频后需要等待审核
4. 积分规则：上传视频+1分，审核通过+1分，1积分=¥0.1

