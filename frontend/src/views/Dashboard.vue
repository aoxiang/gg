<template>
  <div class="dashboard">
    <el-row :gutter="20">
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-value">{{ wallet?.balance || 0 }}</div>
            <div class="stat-label">当前积分</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-value" style="font-size: 24px;">
              <el-tag type="info" size="large" v-if="userStore.user?.level">
                {{ userStore.user.level.name }}
              </el-tag>
              <span v-else style="color: #909399;">未设置</span>
            </div>
            <div class="stat-label">用户层级</div>
            <div style="font-size: 12px; color: #909399; margin-top: 5px;" v-if="userStore.user?.level">
              审核通过 +{{ userStore.user.level.approval_points }} 积分
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-value">¥{{ ((wallet?.balance || 0) * 0.01).toFixed(2) }}</div>
            <div class="stat-label">可提现金额</div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-value">{{ myVideos.length }}</div>
            <div class="stat-label">我的视频</div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-card class="recent-videos" style="margin-top: 20px">
      <template #header>
        <h3>最近上传的视频</h3>
      </template>
      <el-table :data="myVideos.slice(0, 5)" style="width: 100%">
        <el-table-column prop="title" label="标题" />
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
        <el-table-column prop="created_at" label="上传时间">
          <template #default="scope">
            {{ formatDateTime(scope.row.created_at) }}
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import api from '../api'
import { formatDateTime } from '../utils/date'
import { useUserStore } from '../store/user'

const userStore = useUserStore()

interface Wallet {
  balance: number
  total_earn: number
}

interface Video {
  id: number
  title: string
  status: string
  created_at: string
}

const wallet = ref<Wallet | null>(null)
const myVideos = ref<Video[]>([])

onMounted(async () => {
  // 确保用户信息已加载（包含层级信息）
  if (!userStore.user) {
    try {
      await userStore.fetchProfile()
    } catch (error) {
      console.error('获取用户信息失败:', error)
    }
  }
  await fetchWallet()
  await fetchVideos()
})

const fetchWallet = async () => {
  try {
    const response = await api.get('/wallet')
    wallet.value = response.data
  } catch (error) {
    console.error('Failed to fetch wallet:', error)
  }
}

const fetchVideos = async () => {
  try {
    const response = await api.get('/videos/my')
    myVideos.value = response.data
  } catch (error) {
    console.error('Failed to fetch videos:', error)
  }
}
</script>

<style scoped>
.dashboard {
  padding: 20px;
}

.stat-card {
  text-align: center;
}

.stat-content {
  padding: 20px;
}

.stat-value {
  font-size: 36px;
  font-weight: bold;
  color: #409eff;
  margin-bottom: 10px;
}

.stat-label {
  font-size: 14px;
  color: #909399;
}

.recent-videos h3 {
  margin: 0;
}
</style>

