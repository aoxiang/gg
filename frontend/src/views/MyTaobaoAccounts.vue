<template>
  <div class="my-taobao-accounts-page">
    <el-card shadow="never">
      <template #header>
        <div class="page-header">
          <div class="header-left">
            <el-icon class="header-icon"><ShoppingBag /></el-icon>
            <h3>我的淘宝账号</h3>
          </div>
          <div class="header-right">
            <el-tag type="info" size="large">
              共 {{ taobaoAccounts.length }} 个账号
            </el-tag>
          </div>
        </div>
      </template>

      <!-- 账号列表 -->
      <div v-if="taobaoAccounts.length > 0" class="accounts-container">
        <div
          v-for="account in taobaoAccounts"
          :key="account.id"
          class="account-card"
        >
          <div class="account-content">
            <div class="account-left">
              <div class="account-icon-wrapper">
                <el-icon class="account-icon"><Shop /></el-icon>
              </div>
              <div class="account-info">
                <div class="account-name">{{ account.account_name }}</div>
                <div class="account-meta">
                  <el-tag type="primary" size="small" effect="light">
                    <el-icon><PriceTag /></el-icon>
                    {{ account.category }}
                  </el-tag>
                </div>
              </div>
            </div>
            <div class="account-right">
              <el-button
                type="primary"
                size="default"
                :icon="Upload"
                @click="handleUploadForAccount(account)"
                class="upload-btn"
              >
                上传视频
              </el-button>
            </div>
          </div>
        </div>
      </div>

      <!-- 空状态 -->
      <el-empty
        v-else
        description="暂无分配的淘宝账号"
        :image-size="120"
      >
        <template #description>
          <div class="empty-description">
            <p>您还没有被分配任何淘宝账号</p>
            <p class="empty-tip">请联系管理员为您分配淘宝账号</p>
          </div>
        </template>
      </el-empty>
    </el-card>

    <!-- 上传对话框 -->
    <el-dialog
      v-model="showUploadDialog"
      width="600px"
      :close-on-click-modal="false"
    >
      <template #header>
        <div style="display: flex; align-items: center; justify-content: space-between;">
          <span>上传视频 - {{ selectedAccount?.account_name || '' }}</span>
          <div v-if="selectedAccount" style="display: flex; align-items: center; gap: 8px;">
            <el-tag 
              :type="(selectedAccount.today_upload_count || 0) >= (selectedAccount.daily_upload_limit || 5) ? 'danger' : 'success'"
              size="large"
              effect="dark"
            >
              <el-icon style="margin-right: 4px;"><Upload /></el-icon>
              今日已上传：{{ selectedAccount.today_upload_count || 0 }} / {{ selectedAccount.daily_upload_limit || 5 }}
            </el-tag>
            <span v-if="(selectedAccount.today_upload_count || 0) >= (selectedAccount.daily_upload_limit || 5)" 
                  style="color: #f56c6c; font-weight: bold; font-size: 14px;">
              已达上限
            </span>
          </div>
        </div>
      </template>
      <el-form :model="uploadForm" label-width="100px">
        <el-form-item label="淘宝账号">
          <el-input
            :value="selectedAccount?.account_name"
            disabled
            style="width: 100%"
          >
            <template #prepend>
              <el-icon><Shop /></el-icon>
            </template>
          </el-input>
          <div v-if="selectedAccount" style="margin-top: 8px; color: #409eff; font-size: 12px;">
            <el-icon><PriceTag /></el-icon>
            类目：{{ selectedAccount.category }}
          </div>
        </el-form-item>
        <el-form-item label="视频标题" required>
          <el-input
            v-model="uploadForm.title"
            placeholder="请输入视频标题"
            clearable
          />
        </el-form-item>
        <el-form-item label="商品ID或商品链接" required>
          <el-input
            v-model="uploadForm.product_id"
            placeholder="请输入商品ID或商品链接"
            clearable
            :disabled="isUploadLimitReached"
          />
          <div style="font-size: 12px; color: #909399; margin-top: 5px;">
            支持输入12位数字商品ID或淘宝/天猫商品链接
          </div>
        </el-form-item>
        <el-form-item label="视频文件" required>
          <el-upload
            ref="uploadRef"
            :auto-upload="false"
            :on-change="handleFileChange"
            :limit="1"
            accept="video/*"
            :disabled="isUploadLimitReached"
          >
            <el-button type="primary" :disabled="isUploadLimitReached">选择文件</el-button>
            <template #tip>
              <div class="el-upload__tip">只能上传视频文件，最大500MB</div>
            </template>
          </el-upload>
          <div v-if="selectedFile" style="margin-top: 10px;">
            <div style="font-size: 12px; color: #666;">
              已选择: {{ selectedFile.name }} ({{ formatFileSize(selectedFile.size) }})
            </div>
          </div>
          <el-progress
            v-if="uploading"
            :percentage="uploadProgress"
            :status="uploadProgress === 100 ? 'success' : undefined"
            style="margin-top: 10px;"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="handleCancelUpload">取消</el-button>
        <el-button 
          type="primary" 
          @click="handleUpload" 
          :loading="uploading"
          :disabled="isUploadLimitReached"
        >
          上传
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { ShoppingBag, Shop, PriceTag, Upload } from '@element-plus/icons-vue'
import api from '../api'

interface TaobaoAccount {
  id: number
  account_name: string
  category: string
  status: string
  daily_upload_limit?: number
  today_upload_count?: number
}

const taobaoAccounts = ref<TaobaoAccount[]>([])
const loading = ref(false)
const showUploadDialog = ref(false)
const uploading = ref(false)
const uploadProgress = ref(0)
const uploadRef = ref()
const selectedFile = ref<File | null>(null)
const selectedAccount = ref<TaobaoAccount | null>(null)

const uploadForm = ref({
  title: '',
  product_id: '',
})

// 计算是否达到上传上限
const isUploadLimitReached = computed(() => {
  if (!selectedAccount.value) return false
  const todayCount = selectedAccount.value.today_upload_count || 0
  const limit = selectedAccount.value.daily_upload_limit || 5
  return todayCount >= limit
})

onMounted(() => {
  fetchTaobaoAccounts()
})

const fetchTaobaoAccounts = async () => {
  loading.value = true
  try {
    const response = await api.get('/taobao-accounts/my')
    taobaoAccounts.value = response.data || []
  } catch (error) {
    console.error('Failed to fetch taobao accounts:', error)
    ElMessage.error('获取淘宝账号列表失败')
  } finally {
    loading.value = false
  }
}

const handleUploadForAccount = (account: TaobaoAccount) => {
  selectedAccount.value = account
  uploadForm.value = {
    title: '',
    product_id: '',
  }
  selectedFile.value = null
  if (uploadRef.value) {
    uploadRef.value.clearFiles()
  }
  showUploadDialog.value = true
}

const handleCancelUpload = () => {
  showUploadDialog.value = false
  selectedAccount.value = null
  uploadForm.value = {
    title: '',
    product_id: '',
  }
  selectedFile.value = null
  if (uploadRef.value) {
    uploadRef.value.clearFiles()
  }
}

const handleFileChange = (file: any) => {
  // 检查文件大小（500MB限制）
  const maxSize = 500 * 1024 * 1024 // 500MB
  if (file.raw.size > maxSize) {
    ElMessage.error('文件大小不能超过500MB')
    if (uploadRef.value) {
      uploadRef.value.clearFiles()
    }
    selectedFile.value = null
    return
  }
  selectedFile.value = file.raw
  
  // 如果标题为空，自动使用文件名（去掉扩展名）作为标题
  if (!uploadForm.value.title || uploadForm.value.title.trim() === '') {
    const fileName = file.name
    const nameWithoutExt = fileName.replace(/\.[^/.]+$/, '') // 移除文件扩展名
    uploadForm.value.title = nameWithoutExt
  }
}

const formatFileSize = (bytes: number): string => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return Math.round(bytes / Math.pow(k, i) * 100) / 100 + ' ' + sizes[i]
}

// 从商品主页URL中提取itemId
const extractItemIdFromUrl = (input: string): string | null => {
  if (!input || !input.trim()) {
    return null
  }

  const trimmed = input.trim()

  // 如果是纯数字，直接返回
  if (/^\d+$/.test(trimmed)) {
    return trimmed
  }

  // 尝试解析URL
  try {
    const url = new URL(trimmed)
    
    // 从URL参数中提取 itemId 或 itemIds
    const itemId = url.searchParams.get('itemId') || url.searchParams.get('itemIds')
    
    if (itemId) {
      // 如果itemIds是多个ID用逗号分隔，取第一个
      const firstId = itemId.split(',')[0].trim()
      return firstId
    }
  } catch (e) {
    // 如果不是有效的URL，尝试从字符串中提取 itemId 或 itemIds
    // 匹配常见的URL格式：...?itemId=123456 或 ...&itemId=123456
    const itemIdMatch = trimmed.match(/[?&]itemIds?=([^&]+)/i)
    if (itemIdMatch && itemIdMatch[1]) {
      const firstId = itemIdMatch[1].split(',')[0].trim()
      return firstId
    }
    
    // 如果都不匹配，返回null
    return null
  }

  return null
}

const handleUpload = async () => {
  // 检查是否达到上传上限
  if (isUploadLimitReached.value) {
    ElMessage.error('今日上传数量已达上限，请明天再试')
    return
  }

  if (!uploadForm.value.product_id) {
    ElMessage.warning('请输入商品ID或商品主页地址')
    return
  }

  // 提取商品ID
  let productId = uploadForm.value.product_id.trim()
  
  // 如果输入的是URL，尝试提取itemId
  if (!/^\d+$/.test(productId)) {
    const extractedId = extractItemIdFromUrl(productId)
    if (!extractedId) {
      ElMessage.warning('无法从商品主页链接中提取itemId，请检查链接格式')
      return
    }
    productId = extractedId
  }

  // 验证商品ID是否为12位纯数字
  if (!/^\d{12}$/.test(productId)) {
    ElMessage.warning('商品ID必须是12位数字，请检查输入的itemId是否正确')
    return
  }

  if (!selectedFile.value) {
    ElMessage.warning('请选择视频文件')
    return
  }
  if (!selectedAccount.value) {
    ElMessage.warning('请选择淘宝账号')
    return
  }

  // 如果标题为空，自动使用文件名（去掉扩展名）作为标题
  let videoTitle = uploadForm.value.title.trim()
  if (!videoTitle) {
    const fileName = selectedFile.value.name
    videoTitle = fileName.replace(/\.[^/.]+$/, '') // 移除文件扩展名
  }

  uploading.value = true
  uploadProgress.value = 0
  try {
    const formData = new FormData()
    formData.append('video', selectedFile.value)
    formData.append('title', videoTitle)
    formData.append('product_id', productId) // 使用提取并验证后的商品ID
    formData.append('taobao_account_id', String(selectedAccount.value.id))

    await api.post('/upload', formData, {
      headers: {
        'Content-Type': 'multipart/form-data',
      },
      timeout: 600000, // 10分钟超时，适合大文件上传
      onUploadProgress: (progressEvent) => {
        if (progressEvent.total) {
          uploadProgress.value = Math.round((progressEvent.loaded * 100) / progressEvent.total)
        }
      },
    })

    ElMessage.success('上传成功')
    handleCancelUpload()
    // 刷新淘宝账号列表以更新今日上传数量
    await fetchTaobaoAccounts()
    // 可以在这里刷新视频列表或跳转到视频页面
  } catch (error: any) {
    if (error.code === 'ECONNABORTED') {
      ElMessage.error('上传超时，请检查网络连接或文件大小')
    } else if (error.response?.status === 409) {
      // 409 Conflict - 重复上传
      ElMessage.error(error.response?.data?.error || '该视频已存在，不能重复上传')
    } else {
      ElMessage.error(error.response?.data?.error || '上传失败')
    }
    uploadProgress.value = 0
  } finally {
    uploading.value = false
  }
}
</script>

<style scoped>
.my-taobao-accounts-page {
  padding: 20px;
  min-height: calc(100vh - 60px);
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}

.header-icon {
  font-size: 24px;
  color: #409eff;
}

.header-left h3 {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  color: #303133;
}

.accounts-container {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.account-card {
  background: linear-gradient(135deg, #ffffff 0%, #f8f9fa 100%);
  border: 1px solid #e4e7ed;
  border-radius: 12px;
  padding: 20px;
  transition: all 0.3s ease;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.05);
}

.account-card:hover {
  border-color: #409eff;
  box-shadow: 0 4px 12px rgba(64, 158, 255, 0.15);
  transform: translateY(-2px);
}

.account-content {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
}

.account-left {
  display: flex;
  align-items: center;
  gap: 16px;
  flex: 1;
}

.account-icon-wrapper {
  width: 48px;
  height: 48px;
  border-radius: 12px;
  background: linear-gradient(135deg, #409eff 0%, #66b1ff 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 2px 8px rgba(64, 158, 255, 0.3);
}

.account-icon {
  font-size: 24px;
  color: #fff;
}

.account-info {
  flex: 1;
}

.account-name {
  font-size: 16px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 8px;
}

.account-meta {
  display: flex;
  align-items: center;
  gap: 8px;
}

.account-right {
  flex-shrink: 0;
}

.upload-btn {
  padding: 10px 24px;
  font-size: 14px;
  font-weight: 500;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(64, 158, 255, 0.2);
  transition: all 0.3s ease;
}

.upload-btn:hover {
  box-shadow: 0 4px 12px rgba(64, 158, 255, 0.3);
  transform: translateY(-1px);
}

.empty-description {
  text-align: center;
}

.empty-description p {
  margin: 8px 0;
  color: #909399;
}

.empty-tip {
  font-size: 12px;
  color: #c0c4cc;
}

:deep(.el-card__header) {
  padding: 20px;
  border-bottom: 1px solid #ebeef5;
}

:deep(.el-card__body) {
  padding: 24px;
}

:deep(.el-tag) {
  border-radius: 6px;
}

:deep(.el-tag--small) {
  padding: 2px 8px;
  font-size: 12px;
}

:deep(.el-tag--small .el-icon) {
  margin-right: 4px;
}
</style>

