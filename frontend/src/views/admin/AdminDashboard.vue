<template>
  <div class="admin-dashboard">
    <el-row :gutter="20">
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon" style="background-color: #409eff">
              <el-icon :size="30"><User /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.totalUsers }}</div>
              <div class="stat-label">{{ userStore.isSuperAdmin ? '管理员总数' : '用户总数' }}</div>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon" style="background-color: #67c23a">
              <el-icon :size="30"><VideoCamera /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.pendingVideos }}</div>
              <div class="stat-label">待审核视频</div>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon" style="background-color: #e6a23c">
              <el-icon :size="30"><Money /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.pendingWithdrawals }}</div>
              <div class="stat-label">待审核提现</div>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon" style="background-color: #f56c6c">
              <el-icon :size="30"><Document /></el-icon>
            </div>
            <div class="stat-info">
              <div class="stat-value">{{ stats.totalVideos }}</div>
              <div class="stat-label">视频总数</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px">
      <el-col :span="12">
        <el-card>
          <template #header>
            <div class="card-header">
              <h3>待审核视频</h3>
              <el-button type="text" @click="$router.push('/admin/videos')">
                查看全部 →
              </el-button>
            </div>
          </template>
          <el-table :data="recentVideos" style="width: 100%">
            <el-table-column prop="title" label="标题" />
            <el-table-column prop="user.username" label="用户" width="100" />
            <el-table-column label="操作" width="150">
              <template #default="scope">
                <el-button
                  type="success"
                  size="small"
                  @click="handleApprove('video', scope.row.id)"
                >
                  通过
                </el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>

      <el-col :span="12">
        <el-card>
          <template #header>
            <div class="card-header">
              <h3>待审核提现</h3>
              <el-button type="text" @click="$router.push('/admin/withdrawals')">
                查看全部 →
              </el-button>
            </div>
          </template>
          <el-table :data="recentWithdrawals" style="width: 100%">
            <el-table-column prop="user.username" label="用户" width="100" />
            <el-table-column prop="points" label="积分" width="80" />
            <el-table-column label="金额" width="100">
              <template #default="scope">
                ¥{{ scope.row.amount.toFixed(2) }}
              </template>
            </el-table-column>
            <el-table-column label="操作" width="150">
              <template #default="scope">
                <el-button
                  type="success"
                  size="small"
                  @click="handleApprove('withdrawal', scope.row.id)"
                >
                  通过
                </el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { User, VideoCamera, Money, Document } from '@element-plus/icons-vue'
import { useUserStore } from '../../store/user'
import api from '../../api'

const userStore = useUserStore()

const stats = ref({
  totalUsers: 0,
  pendingVideos: 0,
  pendingWithdrawals: 0,
  totalVideos: 0,
})

const recentVideos = ref([])
const recentWithdrawals = ref([])

onMounted(() => {
  fetchStats()
  fetchRecentData()
})

const fetchStats = async () => {
  try {
    const [usersRes, videosRes, withdrawalsRes] = await Promise.all([
      api.get('/admin/users', { params: { page: 1, page_size: 1000 } }), // 获取所有用户用于统计
      api.get('/admin/videos'),
      api.get('/admin/withdrawals', { params: { page: 1, page_size: 1000 } }), // 获取所有提现用于统计
    ])

    // 处理用户数据（分页格式）
    let users: any[] = []
    if (usersRes.data && typeof usersRes.data === 'object') {
      if ('data' in usersRes.data && Array.isArray(usersRes.data.data)) {
        users = usersRes.data.data
      } else if (Array.isArray(usersRes.data)) {
        users = usersRes.data
      }
    }

    // 处理视频数据（数组格式）
    let videos: any[] = []
    if (videosRes.data) {
      if (Array.isArray(videosRes.data)) {
        videos = videosRes.data
      } else if (videosRes.data.data && Array.isArray(videosRes.data.data)) {
        videos = videosRes.data.data
      }
    }

    // 处理提现数据（分页格式）
    let withdrawals: any[] = []
    if (withdrawalsRes.data && typeof withdrawalsRes.data === 'object') {
      if ('data' in withdrawalsRes.data && Array.isArray(withdrawalsRes.data.data)) {
        withdrawals = withdrawalsRes.data.data
      } else if (Array.isArray(withdrawalsRes.data)) {
        withdrawals = withdrawalsRes.data
      }
    }

    // 根据角色过滤用户统计
    if (userStore.isSuperAdmin) {
      stats.value.totalUsers = users.filter((u: any) => 
        u.role === 'admin' || u.role === 'super_admin'
      ).length
    } else {
      stats.value.totalUsers = users.filter((u: any) => u.role === 'user').length
    }

    stats.value.totalVideos = videos.length
    stats.value.pendingVideos = videos.filter((v: any) => v.status === 'pending').length
    stats.value.pendingWithdrawals = withdrawals.filter((w: any) => w.status === 'pending').length
  } catch (error) {
    console.error('Failed to fetch stats:', error)
  }
}

const fetchRecentData = async () => {
  try {
    const [videosRes, withdrawalsRes] = await Promise.all([
      api.get('/admin/videos'),
      api.get('/admin/withdrawals', { params: { page: 1, page_size: 100 } }),
    ])

    // 处理视频数据（数组格式）
    let videos: any[] = []
    if (videosRes.data) {
      if (Array.isArray(videosRes.data)) {
        videos = videosRes.data
      } else if (videosRes.data.data && Array.isArray(videosRes.data.data)) {
        videos = videosRes.data.data
      }
    }

    // 处理提现数据（分页格式）
    let withdrawals: any[] = []
    if (withdrawalsRes.data && typeof withdrawalsRes.data === 'object') {
      if ('data' in withdrawalsRes.data && Array.isArray(withdrawalsRes.data.data)) {
        withdrawals = withdrawalsRes.data.data
      } else if (Array.isArray(withdrawalsRes.data)) {
        withdrawals = withdrawalsRes.data
      }
    }

    recentVideos.value = videos
      .filter((v: any) => v.status === 'pending')
      .slice(0, 5)

    recentWithdrawals.value = withdrawals
      .filter((w: any) => w.status === 'pending')
      .slice(0, 5)
  } catch (error) {
    console.error('Failed to fetch recent data:', error)
  }
}

const handleApprove = async (type: string, id: number) => {
  try {
    if (type === 'video') {
      await api.post(`/admin/videos/${id}/approve`)
      ElMessage.success('视频审核通过')
    } else {
      await api.post(`/admin/withdrawals/${id}/approval`, { status: 'approved' })
      ElMessage.success('提现审核通过')
    }
    fetchStats()
    fetchRecentData()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error || '操作失败')
  }
}
</script>

<style scoped>
.admin-dashboard {
  padding: 0;
}

.stat-card {
  cursor: default;
}

.stat-content {
  display: flex;
  align-items: center;
  gap: 20px;
}

.stat-icon {
  width: 60px;
  height: 60px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
}

.stat-info {
  flex: 1;
}

.stat-value {
  font-size: 32px;
  font-weight: bold;
  color: #303133;
  line-height: 1;
  margin-bottom: 8px;
}

.stat-label {
  font-size: 14px;
  color: #909399;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-header h3 {
  margin: 0;
  font-size: 16px;
}
</style>

