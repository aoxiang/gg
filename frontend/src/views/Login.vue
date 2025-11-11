<template>
  <div class="login-container">
    <el-card class="login-card">
      <template #header>
        <h2>用户登录</h2>
      </template>
      <el-form :model="form" :rules="rules" ref="formRef" label-width="80px">
        <el-form-item label="用户名" prop="username">
          <el-input v-model="form.username" placeholder="请输入用户名" />
        </el-form-item>
        <el-form-item label="密码" prop="password">
          <el-input
            v-model="form.password"
            type="password"
            placeholder="请输入密码"
            show-password
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleLogin" :loading="loading">
            登录
          </el-button>
          <el-button @click="$router.push('/register')">注册</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useUserStore } from '../store/user'
import api from '../api'

const router = useRouter()
const userStore = useUserStore()
const formRef = ref()
const loading = ref(false)

const form = reactive({
  username: '',
  password: '',
})

const rules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 20, message: '用户名长度在3到20个字符', trigger: 'blur' },
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, message: '密码长度不能少于6位', trigger: 'blur' },
  ],
}

// 获取并显示最新公告
const showLatestAnnouncement = async () => {
  try {
    const response = await api.get('/announcements', {
      params: { limit: 1 },
    })
    
    if (response.data && response.data.length > 0) {
      const announcement = response.data[0]
      
      // 检查是否已读（使用localStorage记录已读的公告ID）
      const readAnnouncements = JSON.parse(
        localStorage.getItem('readAnnouncements') || '[]'
      )
      
      // 如果已经读过，不弹出
      if (readAnnouncements.includes(announcement.id)) {
        return
      }
      
      // 格式化内容，转义HTML并保留换行符
      const formatContent = (content: string) => {
        if (!content) return ''
        // 先转义HTML特殊字符
        return content
          .replace(/&/g, '&amp;')
          .replace(/</g, '&lt;')
          .replace(/>/g, '&gt;')
          .replace(/"/g, '&quot;')
          .replace(/'/g, '&#039;')
          .replace(/\n/g, '<br>')
      }
      
      // 弹出公告
      ElMessageBox.alert(formatContent(announcement.content), announcement.title, {
        confirmButtonText: '我知道了',
        dangerouslyUseHTMLString: true,
        type: announcement.priority > 50 ? 'warning' : 'info',
        customClass: 'announcement-dialog',
      }).then(() => {
        // 标记为已读
        readAnnouncements.push(announcement.id)
        localStorage.setItem('readAnnouncements', JSON.stringify(readAnnouncements))
      }).catch(() => {
        // 即使取消也标记为已读
        readAnnouncements.push(announcement.id)
        localStorage.setItem('readAnnouncements', JSON.stringify(readAnnouncements))
      })
    }
  } catch (error) {
    // 获取公告失败不影响登录流程
    console.error('Failed to fetch announcements:', error)
  }
}

const handleLogin = async () => {
  if (!formRef.value) return
  await formRef.value.validate(async (valid: boolean) => {
    if (valid) {
      loading.value = true
      try {
        await userStore.login(form.username, form.password)
        ElMessage.success('登录成功')
        
        // 登录成功后显示最新公告
        await showLatestAnnouncement()
        
        router.push('/dashboard')
      } catch (error: any) {
        ElMessage.error(error.response?.data?.error || '登录失败')
      } finally {
        loading.value = false
      }
    }
  })
}
</script>

<style scoped>
.login-container {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 100vh;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.login-card {
  width: 400px;
}

.login-card h2 {
  margin: 0;
  text-align: center;
}
</style>

<style>
.announcement-dialog {
  max-width: 600px;
}

.announcement-dialog .el-message-box__message {
  text-align: left;
  line-height: 1.8;
  white-space: pre-wrap;
  word-break: break-word;
}
</style>

