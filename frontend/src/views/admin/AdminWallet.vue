<template>
  <div class="admin-wallet-page">
    <el-card shadow="never">
      <template #header>
        <div class="page-header">
          <div class="header-left">
            <el-icon class="header-icon"><Money /></el-icon>
            <h3>积分管理</h3>
          </div>
        </div>
      </template>

      <!-- 积分余额卡片 -->
      <el-row :gutter="20" style="margin-bottom: 20px;">
        <el-col :span="8">
          <el-card class="wallet-card">
            <div class="wallet-content">
              <div class="wallet-label">当前积分余额</div>
              <div class="wallet-value">{{ wallet?.balance || 0 }}</div>
            </div>
          </el-card>
        </el-col>
        <el-col :span="8">
          <el-card class="wallet-card">
            <div class="wallet-content">
              <div class="wallet-label">可提现金额</div>
              <div class="wallet-value">¥{{ ((wallet?.balance || 0) * 0.01).toFixed(2) }}</div>
            </div>
          </el-card>
        </el-col>
        <el-col :span="8">
          <el-card class="wallet-card">
            <div class="wallet-content">
              <div class="wallet-label">累计收益</div>
              <div class="wallet-value">¥{{ (wallet?.total_earn || 0).toFixed(2) }}</div>
            </div>
          </el-card>
        </el-col>
      </el-row>

      <!-- 积分明细 -->
      <el-divider content-position="left">积分明细</el-divider>

      <!-- 搜索表单 -->
      <div class="search-bar">
        <el-form :inline="true" :model="searchForm" class="search-form">
          <el-form-item label="变动类型">
            <el-select
              v-model="searchForm.change_type"
              placeholder="全部类型"
              clearable
              style="width: 150px;"
              @change="handleSearch"
            >
              <el-option label="视频审核通过" value="video_approve" />
              <el-option label="提现扣除" value="withdrawal" />
              <el-option label="提现退回" value="withdrawal_back" />
              <el-option label="管理员手动添加" value="manual_add" />
              <el-option label="管理员手动扣除" value="manual_deduct" />
            </el-select>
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

      <!-- 积分明细表格 -->
      <el-table :data="records" style="width: 100%" v-loading="loading">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="change_type" label="变动类型" width="120">
          <template #default="scope">
            <el-tag
              :type="
                scope.row.change_type === 'video_approve'
                  ? 'success'
                  : scope.row.change_type === 'withdrawal'
                  ? 'warning'
                  : scope.row.change_type === 'withdrawal_back'
                  ? 'info'
                  : scope.row.change_type === 'manual_add'
                  ? 'primary'
                  : 'danger'
              "
            >
              {{
                scope.row.change_type === 'video_approve'
                  ? '视频审核通过'
                  : scope.row.change_type === 'withdrawal'
                  ? '提现扣除'
                  : scope.row.change_type === 'withdrawal_back'
                  ? '提现退回'
                  : scope.row.change_type === 'manual_add'
                  ? '管理员手动添加'
                  : '管理员手动扣除'
              }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="points" label="积分变动" width="120">
          <template #default="scope">
            <span
              :style="{
                color: scope.row.points > 0 ? '#67c23a' : '#f56c6c',
                fontWeight: 'bold',
              }"
            >
              {{ scope.row.points > 0 ? '+' : '' }}{{ scope.row.points }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="balance_before" label="变动前余额" width="120">
          <template #default="scope">
            {{ scope.row.balance_before }}
          </template>
        </el-table-column>
        <el-table-column prop="balance_after" label="变动后余额" width="120">
          <template #default="scope">
            <span style="font-weight: bold; color: #409eff;">
              {{ scope.row.balance_after }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="description" label="描述" min-width="200" show-overflow-tooltip />
        <el-table-column prop="created_at" label="变动时间" width="180">
          <template #default="scope">
            {{ formatDateTime(scope.row.created_at) }}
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
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Money, Search } from '@element-plus/icons-vue'
import api from '../../api'
import { formatDateTime } from '../../utils/date'

interface Wallet {
  balance: number
  total_earn: number
}

interface PointsRecord {
  id: number
  user_id: number
  change_type: string
  points: number
  balance_before: number
  balance_after: number
  description: string
  related_id?: number
  related_type?: string
  created_at: string
}

const wallet = ref<Wallet | null>(null)
const records = ref<PointsRecord[]>([])
const loading = ref(false)

const searchForm = ref({
  change_type: '',
})

const pagination = ref({
  page: 1,
  pageSize: 20,
  total: 0,
})

onMounted(() => {
  fetchWallet()
  fetchRecords()
})

const fetchWallet = async () => {
  try {
    const response = await api.get('/admin/wallet')
    wallet.value = response.data
  } catch (error) {
    console.error('Failed to fetch wallet:', error)
    ElMessage.error('获取钱包信息失败')
  }
}

const fetchRecords = async () => {
  loading.value = true
  try {
    const params: any = {
      page: pagination.value.page,
      page_size: pagination.value.pageSize,
    }

    // 添加变动类型筛选
    if (searchForm.value.change_type) {
      params.change_type = searchForm.value.change_type
    }

    const response = await api.get('/admin/points-records', { params })

    // 处理响应数据
    if (response.data && typeof response.data === 'object') {
      if ('data' in response.data) {
        // 分页结构
        records.value = response.data.data || []
        pagination.value.total = response.data.total || 0
      } else if (Array.isArray(response.data)) {
        // 兼容旧格式（数组）
        records.value = response.data
        pagination.value.total = response.data.length
      } else {
        records.value = []
        pagination.value.total = 0
      }
    } else {
      records.value = []
      pagination.value.total = 0
    }
  } catch (error) {
    console.error('Failed to fetch points records:', error)
    ElMessage.error('获取积分明细失败')
    records.value = []
    pagination.value.total = 0
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.value.page = 1 // 重置到第一页
  fetchRecords()
}

const handleReset = () => {
  searchForm.value = {
    change_type: '',
  }
  pagination.value.page = 1
  fetchRecords()
}

const handlePageChange = (page: number) => {
  pagination.value.page = page
  fetchRecords()
}

const handleSizeChange = (size: number) => {
  pagination.value.pageSize = size
  pagination.value.page = 1
  fetchRecords()
}
</script>

<style scoped>
.admin-wallet-page {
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

.wallet-card {
  text-align: center;
}

.wallet-content {
  padding: 20px;
}

.wallet-label {
  font-size: 14px;
  color: #909399;
  margin-bottom: 10px;
}

.wallet-value {
  font-size: 32px;
  font-weight: bold;
  color: #409eff;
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

