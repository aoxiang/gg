<template>
  <div class="profile-page">
    <el-card>
      <template #header>
        <h3>用户设置</h3>
      </template>
      
      <el-form :model="profileForm" label-width="120px" style="max-width: 600px;">
        <el-form-item label="用户名">
          <el-input v-model="profileForm.username" disabled />
        </el-form-item>
        
        <el-form-item label="用户层级" v-if="userStore.user?.level">
          <el-tag type="info" size="large">
            {{ userStore.user.level.name }}
            <span style="margin-left: 8px; font-size: 12px; color: #909399;">
              (审核通过 +{{ userStore.user.level.approval_points }} 积分)
            </span>
          </el-tag>
        </el-form-item>
        
        <el-form-item label="头像">
          <div class="avatar-upload">
            <el-avatar 
              :size="100" 
              :src="avatarPreview || getImageUrl(profileForm.avatar) || 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png'"
            />
            <el-upload
              :auto-upload="false"
              :on-change="handleAvatarChange"
              :show-file-list="false"
              accept="image/*"
            >
              <el-button type="primary" style="margin-left: 20px;">选择头像</el-button>
            </el-upload>
            <el-button 
              v-if="avatarFile" 
              type="success" 
              @click="uploadAvatar"
              :loading="uploading"
              style="margin-left: 10px;"
            >
              上传头像
            </el-button>
          </div>
        </el-form-item>
        
        <el-divider />
        
        <el-form-item label="微信推送">
          <div style="width: 100%;">
            <el-input
              v-model="wechatPushToken"
              placeholder="请输入PushPlus Token（可选）"
              style="margin-bottom: 10px;"
            >
              <template #append>
                <el-button @click="bindWechatPush" :loading="bindingPush">绑定</el-button>
              </template>
            </el-input>
            <div style="font-size: 12px; color: #909399; margin-top: 5px;">
              <p style="margin: 5px 0;">绑定后，积分变动时会通过微信推送通知您</p>
              <p style="margin: 5px 0;">
                获取Token：访问 
                <a href="https://www.pushplus.plus/" target="_blank" style="color: #409eff;">PushPlus官网</a>
                注册并获取Token
              </p>
              <p style="margin: 5px 0; color: #e6a23c;">
                <strong>注意：</strong>从2024年8月1日起，PushPlus要求用户完成实名认证才能使用推送功能
              </p>
              <p style="margin: 5px 0; color: #e6a23c;">
                每日推送限制：200条/天
              </p>
            </div>
          </div>
        </el-form-item>
        
        <el-form-item>
          <el-button type="primary" @click="updateProfile" :loading="saving">
            保存设置
          </el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { useUserStore } from '../store/user'
import api from '../api'

const userStore = useUserStore()

const profileForm = ref({
  username: '',
  avatar: '',
})

const avatarFile = ref<File | null>(null)
const avatarPreview = ref<string>('')
const uploading = ref(false)
const saving = ref(false)
const wechatPushToken = ref('')
const bindingPush = ref(false)

onMounted(() => {
  fetchProfile()
})

const fetchProfile = async () => {
  try {
    await userStore.fetchProfile()
    if (userStore.user) {
      profileForm.value = {
        username: userStore.user.username,
        avatar: userStore.user.avatar || '',
      }
      // 加载微信推送Token（如果后端返回）
      wechatPushToken.value = (userStore.user as any).wechat_push_token || ''
    }
  } catch (error) {
    ElMessage.error('获取用户信息失败')
  }
}

const handleAvatarChange = (file: any) => {
  avatarFile.value = file.raw
  // 创建预览
  const reader = new FileReader()
  reader.onload = (e) => {
    avatarPreview.value = e.target?.result as string
  }
  reader.readAsDataURL(file.raw)
}

const uploadAvatar = async () => {
  if (!avatarFile.value) return
  
  uploading.value = true
  try {
    const formData = new FormData()
    formData.append('avatar', avatarFile.value)
    
    const response = await api.post('/upload/avatar', formData, {
      headers: {
        'Content-Type': 'multipart/form-data',
      },
    })
    
    profileForm.value.avatar = response.data.url
    avatarPreview.value = ''
    avatarFile.value = null
    
    // 更新用户信息
    await userStore.fetchProfile()
    
    ElMessage.success('头像上传成功')
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error || '头像上传失败')
  } finally {
    uploading.value = false
  }
}

const getImageUrl = (url: string) => {
  if (!url) return ''
  // 如果是相对路径，添加API基础URL
  if (url.startsWith('/uploads/')) {
    return `/api${url}`
  }
  return url
}

const updateProfile = async () => {
  saving.value = true
  try {
    await api.put('/profile', profileForm.value)
    await userStore.fetchProfile()
    ElMessage.success('设置保存成功')
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error || '保存失败')
  } finally {
    saving.value = false
  }
}

const bindWechatPush = async () => {
  if (!wechatPushToken.value.trim()) {
    ElMessage.warning('请输入PushPlus Token')
    return
  }

  bindingPush.value = true
  try {
    const response = await api.put('/profile/wechat-push-token', {
      token: wechatPushToken.value.trim(),
    })
    
    // 如果推送失败，显示详细提示
    if (response.data.error) {
      ElMessage.warning(response.data.message || 'Token已保存，但测试推送失败')
      if (response.data.tips && Array.isArray(response.data.tips)) {
        // 显示详细提示
        setTimeout(() => {
          ElMessage({
            message: response.data.tips.join('\n'),
            type: 'info',
            duration: 8000,
            showClose: true,
          })
        }, 500)
      } else if (response.data.error) {
        ElMessage({
          message: `错误详情: ${response.data.error}`,
          type: 'error',
          duration: 5000,
          showClose: true,
        })
      }
    } else {
      ElMessage.success(response.data.message || '微信推送绑定成功')
    }
    
    await userStore.fetchProfile()
  } catch (error: any) {
    const errorMsg = error.response?.data?.error || error.message || '绑定失败'
    ElMessage.error(errorMsg)
    
    // 如果是推送失败但Token已保存的情况
    if (error.response?.data?.tips) {
      setTimeout(() => {
        ElMessage({
          message: error.response.data.tips.join('\n'),
          type: 'info',
          duration: 8000,
          showClose: true,
        })
      }, 500)
    }
  } finally {
    bindingPush.value = false
  }
}
</script>

<style scoped>
.profile-page {
  padding: 20px;
}

.avatar-upload {
  display: flex;
  align-items: center;
}
</style>

