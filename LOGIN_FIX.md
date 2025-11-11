# 登录状态保持问题修复

## 问题描述
普通用户登录后，刷新页面就会掉线（被登出）。

## 根本原因
前端调用 `/api/profile` 接口获取用户信息，但后端没有实现这个接口，导致：
1. 页面刷新时调用 `fetchProfile()` 失败
2. `store/user.ts` 中的错误处理会调用 `logout()`
3. 用户被强制登出

## 修复方案

### 1. 后端修改

#### ✅ 添加 GetProfile 接口
在 `backend/controllers/auth_controller.go` 中添加：

```go
func GetProfile(c *gin.Context) {
    userID, exists := c.Get("user_id")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }
    
    var user models.User
    if err := database.DB.Preload("Level").First(&user, userID).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
        return
    }

    user.Password = ""
    c.JSON(http.StatusOK, user)
}
```

**要点**：
- 使用中间件注入的 `user_id` 获取当前用户
- `Preload("Level")` 预加载用户层级信息
- 清空密码字段，避免泄露

#### ✅ 注册 /profile 路由
在 `backend/routes/routes.go` 中的 `protected` 路由组添加：

```go
protected := r.Group("/api")
protected.Use(middleware.AuthMiddleware())
{
    // User profile
    protected.GET("/profile", controllers.GetProfile)
    
    // ... 其他路由
}
```

#### ✅ 登录时预加载用户信息
修改 `Login` 函数，添加 `Preload("Level")`：

```go
var user models.User
if err := database.DB.Preload("Level").Where("email = ?", req.Email).First(&user).Error; err != nil {
    // ...
}
```

### 2. 前端流程

#### 登录流程
```
用户输入账号密码
↓
调用 /api/login
↓
后端返回 { token, user }
↓
保存 token 到 localStorage
↓
保存 user 到 store
↓
跳转到对应页面
```

#### 刷新页面流程
```
页面刷新/重新打开
↓
App.vue onMounted 检测到 localStorage 有 token
↓
调用 fetchProfile() → /api/profile
↓
后端验证 token，返回用户信息
↓
更新 store 中的 user
↓
路由守卫根据 user.role 决定访问权限
```

### 3. 路由守卫逻辑

在 `frontend/src/router/index.ts` 中：

```typescript
router.beforeEach(async (to, from, next) => {
  const userStore = useUserStore()
  const token = localStorage.getItem('token')

  // 需要登录但没有token
  if (to.meta.requiresAuth && !token) {
    return next('/login')
  }

  // 需要用户信息的路由，确保先加载用户信息
  if (to.meta.requiresUser || to.meta.requiresAdmin) {
    if (!userStore.user) {
      await userStore.fetchProfile() // 关键：等待用户信息加载
    }
    
    // 验证角色权限
    // ...
  }

  next()
})
```

### 4. 状态管理

在 `frontend/src/store/user.ts` 中：

```typescript
async function fetchProfile() {
  try {
    const response = await api.get('/profile')
    user.value = response.data
  } catch (error) {
    console.error('Failed to fetch profile:', error)
    logout() // 如果获取失败，清除登录状态
  }
}
```

**错误处理**：
- ✅ 如果 token 过期或无效 → 后端返回 401 → 前端拦截器清除 token → 跳转登录页
- ✅ 如果网络错误或其他错误 → `fetchProfile` catch 块处理 → 调用 logout()

## 测试步骤

### 1. 测试普通用户登录保持
```
1. 普通用户登录 (user@test.com)
2. 跳转到 /dashboard
3. 刷新页面 F5
4. ✅ 应该保持登录状态，仍在 /dashboard
```

### 2. 测试管理员登录保持
```
1. 管理员登录 (admin@admin.com)
2. 跳转到 /admin/dashboard
3. 刷新页面 F5
4. ✅ 应该保持登录状态，仍在 /admin/dashboard
```

### 3. 测试角色隔离
```
1. 普通用户登录
2. 手动访问 /admin/dashboard
3. ✅ 应该被重定向到 /dashboard
```

```
1. 管理员登录
2. 手动访问 /dashboard (普通用户页面)
3. ✅ 应该被重定向到 /admin/dashboard
```

### 4. 测试token过期
```
1. 登录后手动删除 localStorage 中的 token
2. 刷新页面
3. ✅ 应该跳转到登录页
```

## 关键修复点

### ❌ 修复前
- 后端没有 `/api/profile` 接口
- 前端刷新时调用 `fetchProfile()` 失败（404）
- 错误处理触发 `logout()`
- 用户被强制登出

### ✅ 修复后
- 后端添加 `/api/profile` 接口
- 前端刷新时成功获取用户信息
- `store.user` 被正确更新
- 路由守卫根据角色正确导航
- 用户状态保持正常

## API 端点总结

| 端点 | 方法 | 认证 | 说明 |
|------|------|------|------|
| `/api/login` | POST | ❌ | 用户登录 |
| `/api/register` | POST | ❌ | 用户注册 |
| `/api/profile` | GET | ✅ | 获取当前用户信息（新增） |
| `/api/wallet` | GET | ✅ | 获取钱包信息 |
| `/api/videos/my` | GET | ✅ | 获取我的视频 |

## 技术细节

### Token 验证流程
```
前端请求 /api/profile
↓
axios 拦截器添加 Authorization: Bearer <token>
↓
后端 AuthMiddleware 验证 token
↓
解析 token 获取 user_id
↓
设置 c.Set("user_id", userID)
↓
GetProfile 从 context 获取 user_id
↓
查询数据库返回用户信息
```

### 数据预加载
```go
// ✅ 正确：预加载关联数据
database.DB.Preload("Level").First(&user, userID)

// ❌ 错误：不预加载会导致 user.Level 为 nil
database.DB.First(&user, userID)
```

返回的用户信息包含完整的层级信息：
```json
{
  "id": 1,
  "username": "testuser",
  "email": "user@test.com",
  "role": "user",
  "level_id": 1,
  "level": {
    "id": 1,
    "name": "普通用户",
    "upload_points": 10,
    "approval_points": 10
  }
}
```

## 故障排查

### 问题1: 刷新后仍然掉线
**检查**:
1. 浏览器 Console 是否有 404 错误
2. 后端是否正确启动
3. `/api/profile` 路由是否注册

### 问题2: token 验证失败
**检查**:
1. localStorage 中是否有 token
2. token 是否过期（JWT 有效期）
3. 后端 JWT 密钥是否正确

### 问题3: 角色权限错误
**检查**:
1. `user.role` 字段是否正确
2. 路由守卫逻辑是否正确
3. 后端是否返回完整的用户信息

## 总结

这次修复的核心是**补全了用户信息恢复的链路**：

1. ✅ 后端提供 `/api/profile` 接口
2. ✅ 前端刷新时调用接口恢复用户信息
3. ✅ 路由守卫等待用户信息加载完成
4. ✅ 根据用户角色正确导航

这样就实现了完整的登录状态保持功能！

