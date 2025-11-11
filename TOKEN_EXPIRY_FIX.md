# 登录过期提示问题修复

## 问题描述
用户一登录就显示"登录已过期，请重新登录"的错误提示。

## 根本原因

### 问题流程
```
1. 用户访问登录页（/login）
   ↓
2. App.vue onMounted 检测到 localStorage 有旧的 token
   ↓
3. 调用 fetchProfile() 尝试获取用户信息
   ↓
4. 后端验证 token 失败，返回 401
   ↓
5. axios 拦截器捕获 401，显示"登录已过期"
   ↓
6. 用户看到错误提示（虽然人已经在登录页了）
```

### 问题原因
- App.vue 在所有页面加载时都会尝试恢复用户信息
- 即使在登录页面，也会尝试使用过期的 token 获取用户信息
- 这导致不必要的 401 错误和用户体验不佳的错误提示

## 修复方案

### 1. ✅ App.vue - 跳过登录页的用户信息获取

**修改前**：
```typescript
onMounted(async () => {
  const token = localStorage.getItem('token')
  if (token && !userStore.user) {
    await userStore.fetchProfile()  // ❌ 在登录页也会执行
  }
})
```

**修改后**：
```typescript
onMounted(async () => {
  const token = localStorage.getItem('token')
  const currentPath = router.currentRoute.value.path
  
  // 如果是登录/注册页面，不要尝试获取用户信息
  const isAuthPage = currentPath === '/login' || 
                     currentPath === '/register' || 
                     currentPath === '/admin/login'
  
  if (token && !userStore.user && !isAuthPage) {  // ✅ 跳过登录页
    await userStore.fetchProfile()
  }
})
```

### 2. ✅ API 拦截器 - 登录页不显示过期提示

**修改前**：
```typescript
if (error.response?.status === 401) {
  localStorage.removeItem('token')
  router.push('/login')
  ElMessage.error('登录已过期，请重新登录')  // ❌ 在登录页也会显示
}
```

**修改后**：
```typescript
if (error.response?.status === 401) {
  const currentPath = router.currentRoute.value.path
  const isAuthPage = currentPath === '/login' || 
                     currentPath === '/register' || 
                     currentPath === '/admin/login'
  
  localStorage.removeItem('token')
  
  if (!isAuthPage) {  // ✅ 只在非登录页显示错误
    ElMessage.error('登录已过期，请重新登录')
    // 根据当前路径跳转到对应的登录页
    if (currentPath.startsWith('/admin')) {
      router.push('/admin/login')
    } else {
      router.push('/login')
    }
  }
}
```

### 3. ✅ fetchProfile - 优化错误处理

**修改前**：
```typescript
async function fetchProfile() {
  try {
    const response = await api.get('/profile')
    user.value = response.data
  } catch (error) {
    console.error('Failed to fetch profile:', error)
    logout()  // ❌ 调用 logout 会清除 token
  }
}
```

**修改后**：
```typescript
async function fetchProfile() {
  try {
    const response = await api.get('/profile')
    user.value = response.data
    return response.data
  } catch (error) {
    console.error('Failed to fetch profile:', error)
    // 清除本地数据，但不调用 logout（避免重复清理）
    user.value = null
    token.value = null
    localStorage.removeItem('token')
    throw error  // ✅ 抛出错误，让调用者处理
  }
}
```

## 修复后的流程

### 场景1：用户直接访问登录页
```
1. 用户访问 /login
   ↓
2. App.vue onMounted 检测到当前是登录页
   ↓
3. ❌ 跳过 fetchProfile()
   ↓
4. ✅ 不会显示错误提示
   ↓
5. 用户正常看到登录表单
```

### 场景2：用户访问受保护页面（token 过期）
```
1. 用户访问 /dashboard（token 过期）
   ↓
2. 路由守卫检查 token 存在
   ↓
3. 尝试 fetchProfile()
   ↓
4. 后端返回 401
   ↓
5. axios 拦截器捕获 401
   ↓
6. ✅ 显示"登录已过期"（因为不在登录页）
   ↓
7. 跳转到 /login
```

### 场景3：用户成功登录后
```
1. 用户在 /login 输入账号密码
   ↓
2. 调用登录 API
   ↓
3. 后端返回 { token, user }
   ↓
4. 保存到 localStorage 和 store
   ↓
5. ✅ 跳转到 /dashboard
   ↓
6. 不需要 fetchProfile()（因为已有 user 信息）
```

### 场景4：用户刷新页面（token 有效）
```
1. 用户在 /dashboard 刷新页面
   ↓
2. App.vue onMounted 检测到 token 且不是登录页
   ↓
3. 调用 fetchProfile()
   ↓
4. ✅ 成功获取用户信息
   ↓
5. 更新 store.user
   ↓
6. 保持登录状态
```

## 关键改进点

| 修复前 | 修复后 |
|--------|--------|
| ❌ 登录页也会尝试 fetchProfile() | ✅ 登录页跳过 fetchProfile() |
| ❌ 登录页显示"登录已过期"提示 | ✅ 登录页不显示过期提示 |
| ❌ 401 错误总是跳转到 /login | ✅ 根据路径跳转到对应登录页 |
| ❌ fetchProfile 失败调用 logout | ✅ 只清理本地数据，不重复操作 |

## 测试验证

### 测试1：首次访问登录页
```
1. 清空浏览器缓存
2. 访问 http://localhost:5173/login
3. ✅ 不应该看到任何错误提示
4. ✅ 正常显示登录表单
```

### 测试2：旧 token 访问登录页
```
1. localStorage 中有过期的 token
2. 访问 http://localhost:5173/login
3. ✅ 不应该看到"登录已过期"提示
4. ✅ 正常显示登录表单
```

### 测试3：成功登录
```
1. 在登录页输入正确的账号密码
2. 点击登录
3. ✅ 显示"登录成功"
4. ✅ 跳转到 /dashboard（普通用户）或 /admin/dashboard（管理员）
5. ✅ 不显示任何错误提示
```

### 测试4：token 过期后访问受保护页面
```
1. token 已过期
2. 直接访问 http://localhost:5173/dashboard
3. ✅ 显示"登录已过期，请重新登录"
4. ✅ 跳转到 /login
```

### 测试5：管理员 token 过期
```
1. 管理员 token 已过期
2. 访问 http://localhost:5173/admin/dashboard
3. ✅ 显示"登录已过期，请重新登录"
4. ✅ 跳转到 /admin/login（而不是 /login）
```

### 测试6：刷新页面保持登录
```
1. 成功登录后在 /dashboard
2. 按 F5 刷新页面
3. ✅ 不显示错误提示
4. ✅ 保持登录状态
5. ✅ 仍在 /dashboard
```

## 技术细节

### 判断是否为登录页
```typescript
const isAuthPage = 
  currentPath === '/login' || 
  currentPath === '/register' || 
  currentPath === '/admin/login'
```

### 根据路径跳转到对应登录页
```typescript
if (currentPath.startsWith('/admin')) {
  router.push('/admin/login')  // 管理员登录
} else {
  router.push('/login')         // 普通用户登录
}
```

### App.vue 添加 router 导入
```typescript
import { useRouter } from 'vue-router'

const router = useRouter()
```

## 常见问题

### Q: 为什么不直接删除过期的 token？
A: 因为 localStorage 中的 token 可能是有效的，只是在某些情况下（如服务器重启、密钥更改）才会失效。我们应该尝试使用它，但在失败时优雅地处理。

### Q: 为什么 fetchProfile 要 throw error？
A: 让调用者（如路由守卫）知道获取失败，以便做出相应的处理（如重定向到登录页）。

### Q: 能不能在 App.vue 中判断 token 是否过期？
A: 前端无法准确判断 token 是否过期（可以解析 JWT 检查过期时间，但这不够安全）。最好的方式是让后端验证。

### Q: 401 错误是否总是表示 token 过期？
A: 不一定。401 表示"未授权"，可能是：
- token 过期
- token 无效
- 没有提供 token
- JWT 签名不匹配

所以我们统一处理为"需要重新登录"。

## 总结

这次修复的核心是**避免在不必要的时候显示错误提示**：

1. ✅ 登录页不尝试获取用户信息
2. ✅ 登录页不显示"登录已过期"提示
3. ✅ 根据路径跳转到对应的登录页
4. ✅ 优化错误处理，避免重复操作

这样用户体验就更加流畅了！

