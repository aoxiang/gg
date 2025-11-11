<template>
  <div class="admin-login-container">
    <div class="login-box">
      <div class="login-header">
        <h2>管理员后台登录</h2>
        <p class="subtitle">Admin Portal</p>
      </div>

      <el-form :model="form" :rules="rules" ref="formRef" class="login-form">
        <el-form-item prop="username">
          <el-input
            v-model="form.username"
            placeholder="请输入用户名"
            size="large"
            prefix-icon="User"
          />
        </el-form-item>

        <el-form-item prop="password">
          <el-input
            v-model="form.password"
            type="password"
            placeholder="请输入密码"
            size="large"
            prefix-icon="Lock"
            @keyup.enter="handleLogin"
            show-password
          />
        </el-form-item>

        <el-form-item>
          <el-button
            type="primary"
            size="large"
            :loading="loading"
            @click="handleLogin"
            style="width: 100%"
          >
            登录
          </el-button>
        </el-form-item>
      </el-form>

      <div class="login-tips">
        <el-alert
          title="仅限管理员使用"
          type="warning"
          :closable="false"
          show-icon
        >
          <template #default>
            <p>此入口仅供管理员和超级管理员使用</p>
            <p>普通用户请访问：<a href="/login">普通用户登录</a></p>
          </template>
        </el-alert>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, type FormInstance } from 'element-plus'
import { useUserStore } from '../../store/user'

const router = useRouter()
const userStore = useUserStore()
const formRef = ref<FormInstance>()
const loading = ref(false)

const form = reactive({
  username: '',
  password: '',
})

const rules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 20, message: '用户名长度在3到20个字符之间', trigger: 'blur' },
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, message: '密码长度至少6位', trigger: 'blur' },
  ],
}

const handleLogin = async () => {
  if (!formRef.value) return

  await formRef.value.validate(async (valid) => {
    if (!valid) return

    loading.value = true
    try {
      await userStore.login(form.username, form.password)
      
      // 检查是否是管理员
      if (userStore.user?.role === 'admin' || userStore.user?.role === 'super_admin') {
        ElMessage.success('登录成功')
        router.push('/admin/dashboard')
      } else {
        // 不是管理员，退出登录
        userStore.logout()
        ElMessage.error('此账号无管理员权限，请使用管理员账号登录')
      }
    } catch (error: any) {
      ElMessage.error(error.response?.data?.error || '登录失败')
    } finally {
      loading.value = false
    }
  })
}
</script>

<style scoped>
.admin-login-container {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: 20px;
}

.login-box {
  width: 100%;
  max-width: 450px;
  background: white;
  border-radius: 10px;
  padding: 40px;
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.2);
}

.login-header {
  text-align: center;
  margin-bottom: 40px;
}

.login-header h2 {
  margin: 0 0 10px 0;
  color: #303133;
  font-size: 28px;
}

.subtitle {
  color: #909399;
  margin: 0;
  font-size: 14px;
  text-transform: uppercase;
  letter-spacing: 2px;
}

.login-form {
  margin-bottom: 20px;
}

.login-tips {
  margin-top: 20px;
}

.login-tips :deep(.el-alert__description) {
  font-size: 13px;
  line-height: 1.6;
}

.login-tips :deep(.el-alert__description) p {
  margin: 5px 0;
}

.login-tips :deep(.el-alert__description) a {
  color: #409eff;
  text-decoration: none;
}

.login-tips :deep(.el-alert__description) a:hover {
  text-decoration: underline;
}
</style>

