# 系统改动说明

## 主要改动

### 1. 用户层级系统
- 添加了用户层级（UserLevel）模型，支持多级VIP用户配置
- 每个层级可以配置不同的上传积分和审核通过积分
- 系统初始化时自动创建默认层级（普通用户、VIP1-VIP5）

### 2. 用户角色系统
- 新增三种用户角色：
  - `super_admin`: 超级管理员（可管理所有功能）
  - `admin`: 管理员（可审核视频和提现）
  - `user`: 普通用户（只能使用基础功能）

### 3. 支付信息管理
- Wallet表新增字段：
  - `real_name`: 真实姓名
  - `alipay_account`: 支付宝账号
  - `alipay_qr_code`: 支付宝收款码URL
  - `wechat_account`: 微信账号
  - `wechat_qr_code`: 微信收款码URL
- Withdrawal表新增字段：
  - `real_name`: 真实姓名
  - `payment_method`: 支付方式（alipay/wechat）
  - `payment_account`: 支付账号
  - `payment_qr_code`: 收款码URL
  - `reject_reason`: 拒绝原因

### 4. 积分奖励系统优化
- 上传视频和审核通过的积分根据用户层级动态计算
- 不同层级的用户获得不同的积分奖励

### 5. 权限管理
- 新增管理员中间件（AdminMiddleware、SuperAdminMiddleware）
- 视频审核和提现审核功能仅管理员可访问
- 层级管理和用户角色管理仅超级管理员可访问

## API接口变更

### 新增接口

#### 管理员接口（需要管理员权限）
- `GET /api/admin/videos` - 获取所有视频（用于审核）
- `POST /api/admin/videos/:id/approve` - 审核通过视频
- `POST /api/admin/videos/:id/reject` - 拒绝视频
- `GET /api/admin/withdrawals` - 获取所有提现申请
- `POST /api/admin/withdrawals/:id/approval` - 审批提现（通过/拒绝）
- `GET /api/admin/users` - 获取所有用户
- `POST /api/admin/users/role-level` - 更新用户角色和层级
- `GET /api/admin/levels` - 获取所有层级
- `POST /api/admin/levels` - 创建层级
- `PUT /api/admin/levels/:id` - 更新层级
- `DELETE /api/admin/levels/:id` - 删除层级

#### 用户接口
- `PUT /api/wallet/payment-info` - 更新支付信息
- `GET /api/levels` - 获取所有层级（只读）

### 修改的接口
- `POST /api/withdraw` - 提现申请，新增必填字段：
  - `real_name`: 真实姓名
  - `payment_method`: 支付方式
  - `payment_account`: 支付账号
  - `payment_qr_code`: 收款码（可选）

## 数据库模型变更

### User表
- 新增 `role` 字段：用户角色（super_admin/admin/user）
- 新增 `level_id` 字段：用户层级ID
- 移除 `vip_level` 字段

### 新增 UserLevel表
- `id`: 主键
- `name`: 层级名称
- `level`: 层级等级（数字）
- `upload_points`: 上传视频获得积分
- `approval_points`: 审核通过获得积分
- `description`: 层级描述

### Wallet表
- 新增 `real_name`: 真实姓名
- 新增 `alipay_account`: 支付宝账号
- 新增 `alipay_qr_code`: 支付宝收款码
- 新增 `wechat_account`: 微信账号
- 新增 `wechat_qr_code`: 微信收款码

### Withdrawal表
- 新增 `real_name`: 真实姓名
- 新增 `payment_method`: 支付方式
- 新增 `payment_account`: 支付账号
- 新增 `payment_qr_code`: 收款码
- 新增 `reject_reason`: 拒绝原因
- 字段类型调整：`payment_method` 从enum改为string

## 前端页面变更

### 新增页面
- `/admin/users` - 用户管理页面（超级管理员）
- `/admin/levels` - 层级管理页面（超级管理员）

### 修改的页面
- **Wallet.vue**: 新增支付信息设置表单
- **Withdrawals.vue**: 提现表单新增支付信息字段
- **Admin.vue**: 重构为视频和提现审核页面
- **App.vue**: 管理菜单改为子菜单，区分不同管理功能

### 路由变更
- 新增管理员权限检查（requiresAdmin）
- 新增 `/admin/users` 和 `/admin/levels` 路由

## 使用说明

### 首次运行
1. 启动后端：系统会自动创建默认层级
2. 首个注册的用户建议手动在数据库中设置为 `super_admin`
3. 超级管理员可以在用户管理页面设置其他管理员

### 层级管理
- 超级管理员可以创建、编辑、删除层级
- 每个层级可以配置不同的积分奖励
- 用户的层级由管理员在用户管理页面设置

### 提现流程
1. 用户在钱包页面设置支付信息（真实姓名、支付宝/微信账号）
2. 用户在提现页面申请提现，填写提现积分和支付信息
3. 管理员在管理后台审核提现申请
4. 管理员可以通过或拒绝提现申请（拒绝时需填写原因）
5. 拒绝的提现会自动返还积分到用户钱包

### 视频审核流程
1. 用户上传视频（根据层级获得上传积分）
2. 管理员在管理后台查看待审核视频
3. 管理员可以通过或拒绝视频
4. 视频通过后，用户获得额外的审核通过积分（根据层级）

## 技术细节

### 后端
- 新增 `middleware/admin.go` - 管理员权限中间件
- 新增 `controllers/admin_controller.go` - 管理员功能控制器
- 新增 `models/user_level.go` - 用户层级模型
- 更新 `models/user.go` - 添加角色和层级字段
- 更新 `models/wallet.go` - 添加支付信息字段
- 更新 `controllers/video_controller.go` - 根据层级计算积分
- 更新 `controllers/wallet_controller.go` - 添加支付信息更新

### 前端
- 更新 `store/user.ts` - 添加 isAdmin 和 isSuperAdmin 计算属性
- 更新路由守卫 - 添加管理员权限检查
- 新增管理页面组件

## 注意事项

1. 数据库迁移：首次运行会自动创建新表和字段
2. 默认层级：系统会自动创建6个默认层级（ID 1-6）
3. 兼容性：旧的VIPLevel相关代码已移除，使用UserLevel替代
4. 权限控制：所有管理功能都需要管理员权限，前后端都有检查

