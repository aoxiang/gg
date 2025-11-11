<template>
  <div class="admin-page">
    <el-tabs v-model="activeTab" type="border-card" @tab-change="handleTabChange">
      <!-- 视频审核 -->
      <el-tab-pane label="视频审核" name="videos">
        <el-table :data="videos" v-loading="videosLoading">
          <el-table-column prop="id" label="ID" width="80" />
          <el-table-column prop="title" label="标题" />
          <el-table-column prop="user.username" label="上传者" />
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
          <el-table-column label="操作" width="200">
            <template #default="scope">
              <el-button
                v-if="scope.row.status === 'pending'"
                type="success"
                size="small"
                @click="approveVideo(scope.row.id)"
              >
                通过
              </el-button>
              <el-button
                v-if="scope.row.status === 'pending'"
                type="danger"
                size="small"
                @click="rejectVideo(scope.row.id)"
              >
                拒绝
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>

      <!-- 提现审核 -->
      <el-tab-pane label="提现审核" name="withdrawals">
        <!-- 搜索表单 -->
        <div class="search-bar">
          <el-form :inline="true" :model="withdrawalSearchForm" class="search-form">
            <el-form-item label="用户账号">
              <el-input
                v-model="withdrawalSearchForm.keyword"
                placeholder="用户名或邮箱"
                clearable
                style="width: 200px;"
              />
            </el-form-item>
            <el-form-item label="审核状态">
              <el-select v-model="withdrawalSearchForm.status" placeholder="全部状态" clearable style="width: 150px;">
                <el-option label="待处理" value="pending" />
                <el-option label="待打款" value="waiting_payment" />
                <el-option label="打款完成" value="completed" />
                <el-option label="已拒绝" value="rejected" />
              </el-select>
            </el-form-item>
            <el-form-item label="开始日期">
              <el-date-picker
                v-model="withdrawalSearchForm.startDate"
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
                v-model="withdrawalSearchForm.endDate"
                type="date"
                placeholder="选择结束日期"
                format="YYYY-MM-DD"
                value-format="YYYY-MM-DD"
                style="width: 150px;"
                clearable
              />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="handleWithdrawalSearch">
                <el-icon><Search /></el-icon>
                搜索
              </el-button>
              <el-button @click="handleWithdrawalReset">重置</el-button>
            </el-form-item>
          </el-form>
        </div>

        <el-table :data="withdrawals" v-loading="withdrawalsLoading">
          <el-table-column prop="id" label="ID" width="80" />
          <el-table-column prop="user.username" label="用户" />
          <el-table-column prop="real_name" label="真实姓名" />
          <el-table-column prop="points" label="积分" />
          <el-table-column prop="amount" label="金额">
            <template #default="scope">
              ¥{{ scope.row.amount.toFixed(2) }}
            </template>
          </el-table-column>
          <el-table-column prop="payment_method" label="支付方式">
            <template #default="scope">
              {{ scope.row.payment_method === 'alipay' ? '支付宝' : '微信' }}
            </template>
          </el-table-column>
          <el-table-column prop="payment_account" label="收款账号" />
          <el-table-column prop="status" label="状态">
            <template #default="scope">
              <el-tag
                :type="
                  scope.row.status === 'completed'
                    ? 'success'
                    : scope.row.status === 'waiting_payment'
                    ? 'info'
                    : scope.row.status === 'rejected'
                    ? 'danger'
                    : 'warning'
                "
              >
                {{
                  scope.row.status === 'completed'
                    ? '打款完成'
                    : scope.row.status === 'waiting_payment'
                    ? '待打款'
                    : scope.row.status === 'rejected'
                    ? '已拒绝'
                    : '待处理'
                }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="reject_reason" label="拒绝理由" width="200">
            <template #default="scope">
              <span v-if="scope.row.reject_reason" style="color: #f56c6c;">
                {{ scope.row.reject_reason }}
              </span>
              <span v-else style="color: #909399;">-</span>
            </template>
          </el-table-column>
          <el-table-column prop="created_at" label="申请时间">
            <template #default="scope">
              {{ formatDateTime(scope.row.created_at) }}
            </template>
          </el-table-column>
          <el-table-column label="操作" width="200">
            <template #default="scope">
              <el-button
                v-if="scope.row.status === 'pending'"
                type="success"
                size="small"
                @click="approveWithdrawal(scope.row.id)"
              >
                通过
              </el-button>
              <el-button
                v-if="scope.row.status === 'pending'"
                type="danger"
                size="small"
                @click="showRejectDialog(scope.row)"
              >
                拒绝
              </el-button>
              <span v-if="scope.row.status !== 'pending'" style="color: #909399; font-size: 12px;">
                {{ scope.row.status === 'waiting_payment' ? '已提交待打款' : scope.row.status === 'completed' ? '已打款完成' : '已处理' }}
              </span>
            </template>
          </el-table-column>
        </el-table>

        <!-- 分页组件 -->
        <div class="pagination-container">
          <el-pagination
            v-model:current-page="withdrawalPagination.page"
            v-model:page-size="withdrawalPagination.pageSize"
            :page-sizes="[10, 20, 50, 100]"
            :total="withdrawalPagination.total"
            layout="total, sizes, prev, pager, next, jumper"
            @size-change="handleWithdrawalSizeChange"
            @current-change="handleWithdrawalPageChange"
          />
        </div>
      </el-tab-pane>
    </el-tabs>

    <!-- 拒绝提现对话框 -->
    <el-dialog v-model="rejectDialogVisible" title="拒绝提现" width="500px">
      <el-form :model="rejectForm" label-width="100px">
        <el-form-item label="拒绝原因" required>
          <el-input
            v-model="rejectForm.reject_reason"
            type="textarea"
            :rows="4"
            placeholder="请输入拒绝原因"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="rejectDialogVisible = false">取消</el-button>
        <el-button type="danger" @click="rejectWithdrawal">确认拒绝</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Search } from '@element-plus/icons-vue'
import api from '../api'
import { formatDateTime } from '../utils/date'

interface Video {
  id: number
  title: string
  status: string
  created_at: string
  user: {
    username: string
  }
}

interface Withdrawal {
  id: number
  user: {
    username: string
  }
  real_name: string
  points: number
  amount: number
  payment_method: string
  payment_account: string
  status: string
  reject_reason?: string
  created_at: string
}

// 根据路由判断当前tab
const route = useRoute()
const activeTab = ref(route.path.includes('withdrawal') ? 'withdrawals' : 'videos')

const handleTabChange = (tabName: string) => {
  // 可以根据需要添加tab切换逻辑
}
const videos = ref<Video[]>([])
const withdrawals = ref<Withdrawal[]>([])
const videosLoading = ref(false)
const withdrawalsLoading = ref(false)
const rejectDialogVisible = ref(false)
const rejectForm = ref({
  id: 0,
  reject_reason: '',
})

const withdrawalSearchForm = ref({
  keyword: '',
  status: '',
  startDate: '',
  endDate: '',
})

const withdrawalPagination = ref({
  page: 1,
  pageSize: 20,
  total: 0,
})

onMounted(() => {
  fetchVideos()
  fetchWithdrawals()
})

const fetchVideos = async () => {
  videosLoading.value = true
  try {
    const response = await api.get('/admin/videos')
    videos.value = response.data || []
  } catch (error) {
    ElMessage.error('获取视频列表失败')
  } finally {
    videosLoading.value = false
  }
}

const fetchWithdrawals = async () => {
  withdrawalsLoading.value = true
  try {
    const params: any = {
      page: withdrawalPagination.value.page,
      page_size: withdrawalPagination.value.pageSize,
    }
    
    // 添加搜索条件
    if (withdrawalSearchForm.value.keyword) {
      params.keyword = withdrawalSearchForm.value.keyword.trim()
    }
    if (withdrawalSearchForm.value.status) {
      params.status = withdrawalSearchForm.value.status
    }
    if (withdrawalSearchForm.value.startDate) {
      params.start_date = withdrawalSearchForm.value.startDate
    }
    if (withdrawalSearchForm.value.endDate) {
      params.end_date = withdrawalSearchForm.value.endDate
    }

    const response = await api.get('/admin/withdrawals', { params })
    
    // 处理响应数据
    if (response.data && typeof response.data === 'object') {
      // 如果返回的是分页结构
      if ('data' in response.data) {
        withdrawals.value = response.data.data || []
        withdrawalPagination.value.total = response.data.total || 0
      } else if (Array.isArray(response.data)) {
        // 兼容旧格式（数组）
        withdrawals.value = response.data
        withdrawalPagination.value.total = response.data.length
      } else {
        withdrawals.value = []
        withdrawalPagination.value.total = 0
      }
    } else {
      withdrawals.value = []
      withdrawalPagination.value.total = 0
    }
  } catch (error) {
    ElMessage.error('获取提现列表失败')
    withdrawals.value = []
    withdrawalPagination.value.total = 0
  } finally {
    withdrawalsLoading.value = false
  }
}

const handleWithdrawalSearch = () => {
  withdrawalPagination.value.page = 1 // 重置到第一页
  fetchWithdrawals()
}

const handleWithdrawalReset = () => {
  withdrawalSearchForm.value = {
    keyword: '',
    status: '',
    startDate: '',
    endDate: '',
  }
  withdrawalPagination.value.page = 1
  fetchWithdrawals()
}

const handleWithdrawalPageChange = (page: number) => {
  withdrawalPagination.value.page = page
  fetchWithdrawals()
}

const handleWithdrawalSizeChange = (size: number) => {
  withdrawalPagination.value.pageSize = size
  withdrawalPagination.value.page = 1
  fetchWithdrawals()
}

const approveVideo = async (id: number) => {
  try {
    await api.post(`/admin/videos/${id}/approve`)
    ElMessage.success('视频审核通过')
    fetchVideos()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error || '操作失败')
  }
}

const rejectVideo = async (id: number) => {
  try {
    await api.post(`/admin/videos/${id}/reject`)
    ElMessage.success('视频已拒绝')
    fetchVideos()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error || '操作失败')
  }
}

const approveWithdrawal = async (id: number) => {
  try {
    await api.post(`/admin/withdrawals/${id}/approval`, {
      status: 'waiting_payment',
    })
    ElMessage.success('提现审核通过，已提交到待打款任务')
    fetchWithdrawals()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error || '操作失败')
  }
}

const showRejectDialog = (row: Withdrawal) => {
  rejectForm.value.id = row.id
  rejectForm.value.reject_reason = ''
  rejectDialogVisible.value = true
}

const rejectWithdrawal = async () => {
  if (!rejectForm.value.reject_reason) {
    ElMessage.warning('请输入拒绝原因')
    return
  }

  try {
    await api.post(`/admin/withdrawals/${rejectForm.value.id}/approval`, {
      status: 'rejected',
      reject_reason: rejectForm.value.reject_reason,
    })
    ElMessage.success('提现已拒绝')
    rejectDialogVisible.value = false
    fetchWithdrawals()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error || '操作失败')
  }
}
</script>

<style scoped>
.admin-page {
  padding: 20px;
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
