<template>
  <div class="videos-page">
    <el-card>
      <template #header>
        <div class="header-actions">
          <h3>我的视频</h3>
        </div>
      </template>

      <!-- 搜索表单 -->
      <div class="search-bar">
        <el-form :inline="true" :model="searchForm" class="search-form">
          <el-form-item label="审核状态">
            <el-select v-model="searchForm.status" placeholder="全部状态" clearable style="width: 150px;">
              <el-option label="待审核" value="pending" />
              <el-option label="已通过" value="approved" />
              <el-option label="已拒绝" value="rejected" />
            </el-select>
          </el-form-item>
          <el-form-item label="开始日期">
            <el-date-picker
              v-model="searchForm.startDate"
              type="date"
              placeholder="选择开始日期"
              format="YYYY-MM-DD"
              value-format="YYYY-MM-DD"
              style="width: 150px;"
              clearable
            />
          </el-form-item>
          <el-form-item label="结束日期">
            <el-date-picker
              v-model="searchForm.endDate"
              type="date"
              placeholder="选择结束日期"
              format="YYYY-MM-DD"
              value-format="YYYY-MM-DD"
              style="width: 150px;"
              clearable
            />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">
              <el-icon><Search /></el-icon>
              搜索
            </el-button>
            <el-button @click="handleReset">重置</el-button>
          </el-form-item>
        </el-form>
      </div>

      <el-table :data="videos" style="width: 100%" v-loading="loading">
        <el-table-column prop="title" label="标题" />
        <el-table-column prop="description" label="描述" />
        <el-table-column prop="status" label="状态">
          <template #default="scope">
            <el-tag
              :type="
                scope.row.status === 'approved'
                  ? 'success'
                  : scope.row.status === 'rejected'
                  ? 'danger'
                  : 'warning'
              "
            >
              {{
                scope.row.status === 'approved'
                  ? '已通过'
                  : scope.row.status === 'rejected'
                  ? '已拒绝'
                  : '待审核'
              }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="taobao_account" label="淘宝账号">
          <template #default="scope">
            <span v-if="scope.row.taobao_account">
              {{ scope.row.taobao_account.account_name }}
            </span>
            <span v-else style="color: #909399;">未选择</span>
          </template>
        </el-table-column>
        <el-table-column prop="taobao_account" label="类目">
          <template #default="scope">
            <span v-if="scope.row.taobao_account" style="color: #409eff;">
              {{ scope.row.taobao_account.category }}
            </span>
            <span v-else style="color: #909399;">-</span>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="上传时间">
          <template #default="scope">
            {{ formatDateTime(scope.row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150">
          <template #default="scope">
            <el-button
              type="danger"
              size="small"
              @click="handleDelete(scope.row.id)"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页组件 -->
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="pagination.total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handlePageChange"
        />
      </div>
    </el-card>

    <!-- Upload Dialog -->
    <el-dialog v-model="showUploadDialog" title="上传视频" width="500px">
      <el-form :model="uploadForm" label-width="80px">
        <el-form-item label="标题" required>
          <el-input v-model="uploadForm.title" placeholder="请输入视频标题" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input
            v-model="uploadForm.description"
            type="textarea"
            :rows="3"
            placeholder="请输入视频描述"
          />
        </el-form-item>
        <el-form-item label="淘宝账号">
          <el-select
            v-model="uploadForm.taobao_account_id"
            placeholder="请选择淘宝账号"
            clearable
            style="width: 100%"
            @change="handleTaobaoAccountChange"
          >
            <el-option
              v-for="account in taobaoAccounts"
              :key="account.id"
              :label="account.account_name"
              :value="account.id"
            >
              <span style="float: left">{{ account.account_name }}</span>
              <span style="float: right; color: #8492a6; font-size: 13px">{{ account.category }}</span>
            </el-option>
          </el-select>
          <div v-if="selectedAccountCategory" style="margin-top: 8px; color: #409eff; font-size: 12px;">
            类目：{{ selectedAccountCategory }}
          </div>
        </el-form-item>
        <el-form-item label="视频文件" required>
          <el-upload
            ref="uploadRef"
            :auto-upload="false"
            :on-change="handleFileChange"
            :limit="1"
          >
            <el-button type="primary">选择文件</el-button>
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
        <el-button @click="showUploadDialog = false">取消</el-button>
        <el-button type="primary" @click="handleUpload" :loading="uploading">
          上传
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Upload, Search } from '@element-plus/icons-vue'
import api from '../api'
import { formatDateTime } from '../utils/date'

interface TaobaoAccount {
  id: number
  account_name: string
  category: string
  status: string
}

interface Video {
  id: number
  title: string
  description: string
  status: string
  created_at: string
  taobao_account?: TaobaoAccount
}

interface PaginationResponse {
  total: number
  page: number
  page_size: number
  data: Video[]
}

const videos = ref<Video[]>([])
const loading = ref(false)
const showUploadDialog = ref(false)
const uploading = ref(false)
const uploadProgress = ref(0)
const uploadRef = ref()
const selectedFile = ref<File | null>(null)
const taobaoAccounts = ref<TaobaoAccount[]>([])
const selectedAccountCategory = ref<string>('')

const uploadForm = ref({
  title: '',
  description: '',
  taobao_account_id: undefined as number | undefined,
})

const searchForm = ref({
  status: '',
  startDate: '',
  endDate: '',
})

const pagination = ref({
  page: 1,
  pageSize: 10,
  total: 0,
})

onMounted(() => {
  fetchVideos()
  fetchTaobaoAccounts()
})

const fetchVideos = async () => {
  loading.value = true
  try {
    const params: any = {
      page: pagination.value.page,
      page_size: pagination.value.pageSize,
    }

    // 添加状态筛选
    if (searchForm.value.status) {
      params.status = searchForm.value.status
    }

    // 添加时间段筛选
    if (searchForm.value.startDate) {
      params.start_date = searchForm.value.startDate
    }
    if (searchForm.value.endDate) {
      params.end_date = searchForm.value.endDate
    }

    const response = await api.get('/videos/my', { params })

    // 处理响应数据
    if (response.data && typeof response.data === 'object') {
      // 如果返回的是分页结构
      if ('data' in response.data) {
        const data: PaginationResponse = response.data
        videos.value = data.data || []
        pagination.value.total = data.total || 0
      } else if (Array.isArray(response.data)) {
        // 兼容旧格式（数组）
        videos.value = response.data
        pagination.value.total = response.data.length
      } else {
        videos.value = []
        pagination.value.total = 0
      }
    } else {
      videos.value = []
      pagination.value.total = 0
    }
  } catch (error) {
    ElMessage.error('获取视频列表失败')
    videos.value = []
    pagination.value.total = 0
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.value.page = 1 // 重置到第一页
  fetchVideos()
}

const handleReset = () => {
  searchForm.value = {
    status: '',
    startDate: '',
    endDate: '',
  }
  pagination.value.page = 1
  fetchVideos()
}

const handlePageChange = (page: number) => {
  pagination.value.page = page
  fetchVideos()
}

const handleSizeChange = (size: number) => {
  pagination.value.pageSize = size
  pagination.value.page = 1
  fetchVideos()
}

const fetchTaobaoAccounts = async () => {
  try {
    const response = await api.get('/taobao-accounts/my')
    taobaoAccounts.value = response.data || []
  } catch (error) {
    console.error('Failed to fetch taobao accounts:', error)
  }
}

const handleTaobaoAccountChange = (accountId: number | undefined) => {
  if (accountId) {
    const account = taobaoAccounts.value.find(a => a.id === accountId)
    selectedAccountCategory.value = account ? account.category : ''
  } else {
    selectedAccountCategory.value = ''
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
}

const formatFileSize = (bytes: number): string => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return Math.round(bytes / Math.pow(k, i) * 100) / 100 + ' ' + sizes[i]
}

const handleUpload = async () => {
  if (!uploadForm.value.title) {
    ElMessage.warning('请输入视频标题')
    return
  }
  if (!selectedFile.value) {
    ElMessage.warning('请选择视频文件')
    return
  }

  uploading.value = true
  uploadProgress.value = 0
  try {
    const formData = new FormData()
    formData.append('video', selectedFile.value)
    formData.append('title', uploadForm.value.title)
    formData.append('description', uploadForm.value.description)
    if (uploadForm.value.taobao_account_id) {
      formData.append('taobao_account_id', String(uploadForm.value.taobao_account_id))
    }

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
    showUploadDialog.value = false
    uploadForm.value = { title: '', description: '', taobao_account_id: undefined }
    selectedFile.value = null
    selectedAccountCategory.value = ''
    uploadProgress.value = 0
    if (uploadRef.value) {
      uploadRef.value.clearFiles()
    }
    fetchVideos()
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

const handleDelete = async (id: number) => {
  try {
    await ElMessageBox.confirm('确定要删除这个视频吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    })

    await api.delete(`/videos/${id}`)
    ElMessage.success('删除成功')
    fetchVideos()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}
</script>

<style scoped>
.videos-page {
  padding: 20px;
}

.header-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-actions h3 {
  margin: 0;
}

.search-bar {
  margin-bottom: 20px;
}

.search-form {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>

