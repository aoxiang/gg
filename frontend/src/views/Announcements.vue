<template>
  <div class="announcements-page">
    <el-card>
      <template #header>
        <h3>系统公告</h3>
      </template>

      <el-empty v-if="!loading && announcements.length === 0" description="暂无公告" />

      <div v-else>
        <el-timeline v-loading="loading">
          <el-timeline-item
            v-for="announcement in announcements"
            :key="announcement.id"
            :timestamp="formatDateTime(announcement.published_at || announcement.created_at)"
            placement="top"
            :color="announcement.priority > 50 ? '#f56c6c' : '#409eff'"
          >
            <el-card shadow="hover" class="announcement-card">
              <template #header>
                <div class="announcement-header">
                  <h4 class="announcement-title">{{ announcement.title }}</h4>
                  <el-tag v-if="announcement.priority > 50" type="danger" size="small">
                    重要
                  </el-tag>
                </div>
              </template>
              <div class="announcement-content" v-html="formatContent(announcement.content)"></div>
              <div class="announcement-footer">
                <span class="announcement-creator">
                  发布者：{{ announcement.creator?.username || '系统管理员' }}
                </span>
              </div>
            </el-card>
          </el-timeline-item>
        </el-timeline>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import api from '../api'
import { formatDateTime } from '../utils/date'

interface Announcement {
  id: number
  title: string
  content: string
  status: string
  priority: number
  creator?: {
    username: string
  }
  published_at?: string
  created_at: string
}

const announcements = ref<Announcement[]>([])
const loading = ref(false)

onMounted(() => {
  fetchAnnouncements()
})

const fetchAnnouncements = async () => {
  loading.value = true
  try {
    const response = await api.get('/announcements', {
      params: { limit: 50 },
    })
    announcements.value = response.data
  } catch (error: any) {
    console.error('Failed to fetch announcements:', error)
    ElMessage.error('获取公告列表失败')
  } finally {
    loading.value = false
  }
}

// 格式化内容，将换行符转换为HTML
const formatContent = (content: string) => {
  if (!content) return ''
  // 转义HTML，然后转换换行符
  return content
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#039;')
    .replace(/\n/g, '<br>')
}
</script>

<style scoped>
.announcements-page {
  padding: 0;
}

.announcement-card {
  margin-bottom: 10px;
}

.announcement-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.announcement-title {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  color: #303133;
}

.announcement-content {
  line-height: 1.8;
  color: #606266;
  white-space: pre-wrap;
  word-break: break-word;
  margin: 15px 0;
}

.announcement-footer {
  margin-top: 15px;
  padding-top: 15px;
  border-top: 1px solid #ebeef5;
  color: #909399;
  font-size: 12px;
}

.announcement-creator {
  display: inline-block;
}
</style>

