<template>
  <div class="waiting-payment-page">
    <el-card shadow="never">
      <template #header>
        <div class="page-header">
          <div class="header-left">
            <el-icon class="header-icon"><Money /></el-icon>
            <h3>提现管理</h3>
          </div>
          <div class="header-right">
            <el-button
              type="primary"
              :icon="Download"
              @click="handleExport"
              :loading="exporting"
            >
              导出打款任务
            </el-button>
          </div>
        </div>
      </template>

      <!-- 搜索表单 -->
      <div class="search-bar">
        <el-form :inline="true" :model="searchForm" class="search-form">
          <el-form-item label="用户账号">
            <el-input
              v-model="searchForm.keyword"
              placeholder="用户名"
              clearable
              style="width: 200px;"
            />
          </el-form-item>
          <el-form-item label="审核管理员">
            <el-select
              v-model="searchForm.adminId"
              placeholder="全部管理员"
              clearable
              style="width: 150px;"
            >
              <el-option
                v-for="admin in adminList"
                :key="admin.id"
                :label="admin.username"
                :value="admin.id"
              />
            </el-select>
          </el-form-item>
          <el-form-item label="状态">
            <el-select
              v-model="searchForm.status"
              placeholder="全部状态"
              clearable
              style="width: 150px;"
            >
              <el-option label="待打款" value="waiting_payment" />
              <el-option label="打款完成" value="completed" />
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

      <!-- 提现列表 -->
      <el-table
        ref="tableRef"
        :data="withdrawals"
        v-loading="loading"
        style="width: 100%"
        :row-key="(row) => row.id"
        @expand-change="handleExpandChange"
      >
        <el-table-column type="expand" width="50">
          <template #default="scope">
            <div class="audit-logs-container" v-loading="scope.row.loadingLogs">
              <div class="logs-header">
                <h4>操作日志</h4>
              </div>
              <el-timeline v-if="scope.row.auditLogs && scope.row.auditLogs.length > 0">
                <el-timeline-item
                  v-for="log in scope.row.auditLogs"
                  :key="log.id"
                  :timestamp="formatDateTime(log.created_at)"
                  placement="top"
                >
                  <el-card>
                    <div class="log-content">
                      <div class="log-action">
                        <el-tag
                          :type="
                            log.action === 'approve'
                              ? 'success'
                              : log.action === 'reject'
                              ? 'danger'
                              : 'info'
                          "
                          size="small"
                        >
                          {{
                            log.action === 'approve'
                              ? '审核通过'
                              : log.action === 'reject'
                              ? '拒绝'
                              : log.action === 'request'
                              ? '申请'
                              : log.action === 'complete_payment'
                              ? '打款完成'
                              : log.action
                          }}
                        </el-tag>
                      </div>
                      <div class="log-description">{{ log.description }}</div>
                      <div class="log-operator" v-if="log.operator">
                        操作人：{{ log.operator.username }}
                      </div>
                    </div>
                  </el-card>
                </el-timeline-item>
              </el-timeline>
              <el-empty v-else description="暂无操作日志" :image-size="80" />
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="user.username" label="用户" width="120" />
        <el-table-column prop="real_name" label="真实姓名" width="120" />
        <el-table-column prop="points" label="积分" width="100" />
        <el-table-column prop="amount" label="金额" width="120">
          <template #default="scope">
            ¥{{ scope.row.amount.toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column prop="payment_method" label="支付方式" width="100">
          <template #default="scope">
            {{ scope.row.payment_method === 'alipay' ? '支付宝' : '微信' }}
          </template>
        </el-table-column>
        <el-table-column prop="payment_account" label="收款账号" width="150" show-overflow-tooltip />
        <el-table-column prop="approved_by_admin" label="审核管理员" width="120">
          <template #default="scope">
            <span v-if="scope.row.approved_by_admin">
              {{ scope.row.approved_by_admin.username }}
            </span>
            <span v-else style="color: #909399;">-</span>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="120">
          <template #default="scope">
            <el-tag
              :type="
                scope.row.status === 'completed'
                  ? 'success'
                  : scope.row.status === 'waiting_payment'
                  ? 'info'
                  : 'warning'
              "
            >
              {{
                scope.row.status === 'completed'
                  ? '打款完成'
                  : scope.row.status === 'waiting_payment'
                  ? '待打款'
                  : scope.row.status
              }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="申请时间" width="180">
          <template #default="scope">
            {{ formatDateTime(scope.row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="220" fixed="right">
          <template #default="scope">
            <div class="action-buttons">
              <el-button
                type="primary"
                size="small"
                @click="viewAuditLogs(scope.row)"
              >
                查看日志
              </el-button>
              <el-button
                v-if="scope.row.status === 'waiting_payment'"
                type="success"
                size="small"
                @click="completePayment(scope.row.id)"
              >
                标记打款完成
              </el-button>
            </div>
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
import { ElMessage, ElMessageBox } from 'element-plus'
import { Money, Search, Download } from '@element-plus/icons-vue'
import api from '../../api'
import { formatDateTime } from '../../utils/date'

interface Withdrawal {
  id: number
  user: {
    username: string
  }
  approved_by_admin?: {
    id: number
    username: string
  }
  real_name: string
  points: number
  amount: number
  payment_method: string
  payment_account: string
  status: string
  created_at: string
  auditLogs?: AuditLog[]
  loadingLogs?: boolean
}

interface AuditLog {
  id: number
  type: string
  action: string
  description: string
  operator?: {
    id: number
    username: string
  }
  user?: {
    id: number
    username: string
  }
  created_at: string
}

interface Admin {
  id: number
  username: string
}

const withdrawals = ref<Withdrawal[]>([])
const adminList = ref<Admin[]>([])
const loading = ref(false)
const exporting = ref(false)
const tableRef = ref()
const expandedRows = ref<Withdrawal[]>([])

const searchForm = ref({
  keyword: '',
  adminId: null as number | null,
  status: '',
  startDate: '',
  endDate: '',
})

const pagination = ref({
  page: 1,
  pageSize: 20,
  total: 0,
})

onMounted(() => {
  fetchAdminList()
  fetchWithdrawals()
})

const fetchWithdrawals = async () => {
  loading.value = true
  try {
    const params: any = {
      page: pagination.value.page,
      page_size: pagination.value.pageSize,
    }

    if (searchForm.value.keyword) {
      params.keyword = searchForm.value.keyword.trim()
    }
    if (searchForm.value.adminId) {
      params.admin_id = searchForm.value.adminId
    }
    if (searchForm.value.status) {
      params.status = searchForm.value.status
    }
    if (searchForm.value.startDate) {
      params.start_date = searchForm.value.startDate
    }
    if (searchForm.value.endDate) {
      params.end_date = searchForm.value.endDate
    }

    const response = await api.get('/super-admin/withdrawals/waiting-payment', { params })

    if (response.data && typeof response.data === 'object') {
      if ('data' in response.data) {
        withdrawals.value = response.data.data || []
        pagination.value.total = response.data.total || 0
      } else {
        withdrawals.value = []
        pagination.value.total = 0
      }
    } else {
      withdrawals.value = []
      pagination.value.total = 0
    }
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error || '获取提现列表失败')
    withdrawals.value = []
    pagination.value.total = 0
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.value.page = 1
  fetchWithdrawals()
}

const handleReset = () => {
  searchForm.value = {
    keyword: '',
    adminId: null,
    status: '',
    startDate: '',
    endDate: '',
  }
  pagination.value.page = 1
  fetchWithdrawals()
}

// 获取管理员列表
const fetchAdminList = async () => {
  try {
    const response = await api.get('/admin/users', {
      params: {
        role: 'admin',
        page: 1,
        page_size: 1000,
      },
    })
    
    if (response.data && response.data.data) {
      adminList.value = response.data.data
    } else if (Array.isArray(response.data)) {
      adminList.value = response.data
    }
  } catch (error) {
    console.error('获取管理员列表失败:', error)
  }
}

// 展开行变化时加载日志
const handleExpandChange = (row: Withdrawal, expandedRowsList: Withdrawal[]) => {
  expandedRows.value = expandedRowsList
  if (expandedRowsList.includes(row) && !row.auditLogs && !row.loadingLogs) {
    // 展开时加载日志
    loadAuditLogs(row)
  }
}

// 加载操作日志
const loadAuditLogs = async (row: Withdrawal) => {
  if (row.loadingLogs) return
  
  row.loadingLogs = true
  try {
    const response = await api.get(`/super-admin/withdrawals/${row.id}/audit-logs`)
    if (response.data && response.data.data) {
      row.auditLogs = response.data.data
    } else {
      row.auditLogs = []
    }
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error || '获取操作日志失败')
    row.auditLogs = []
  } finally {
    row.loadingLogs = false
  }
}

// 查看操作日志（按钮点击）
const viewAuditLogs = async (row: Withdrawal) => {
  await loadAuditLogs(row)
  // 展开该行
  if (tableRef.value) {
    const isExpanded = expandedRows.value.some(r => r.id === row.id)
    if (!isExpanded) {
      tableRef.value.toggleRowExpansion(row, true)
    }
  }
}

const handlePageChange = (page: number) => {
  pagination.value.page = page
  fetchWithdrawals()
}

const handleSizeChange = (size: number) => {
  pagination.value.pageSize = size
  pagination.value.page = 1
  fetchWithdrawals()
}

const completePayment = async (id: number) => {
  try {
    await ElMessageBox.confirm('确认已完成打款？', '提示', {
      confirmButtonText: '确认',
      cancelButtonText: '取消',
      type: 'warning',
    })

    await api.post(`/super-admin/withdrawals/${id}/complete-payment`)
    ElMessage.success('打款完成标记成功')
    fetchWithdrawals()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.response?.data?.error || '操作失败')
    }
  }
}

// 导出打款任务
const handleExport = async () => {
  exporting.value = true
  try {
    const params: any = {}

    if (searchForm.value.keyword) {
      params.keyword = searchForm.value.keyword.trim()
    }
    if (searchForm.value.adminId) {
      params.admin_id = searchForm.value.adminId
    }
    if (searchForm.value.status) {
      params.status = searchForm.value.status
    }
    if (searchForm.value.startDate) {
      params.start_date = searchForm.value.startDate
    }
    if (searchForm.value.endDate) {
      params.end_date = searchForm.value.endDate
    }

    const response = await api.get('/super-admin/withdrawals/export', {
      params,
      responseType: 'blob',
    })

    // 创建下载链接
    const blob = new Blob([response.data], { type: 'text/csv;charset=utf-8;' })
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    
    // 从响应头获取文件名，支持RFC 5987格式
    const contentDisposition = response.headers['content-disposition'] || response.headers['Content-Disposition']
    let filename = '打款任务.csv'
    if (contentDisposition) {
      // 优先尝试RFC 5987格式：filename*=UTF-8''encoded-filename
      const rfc5987Match = contentDisposition.match(/filename\*=UTF-8''([^;]+)/i)
      if (rfc5987Match && rfc5987Match[1]) {
        filename = decodeURIComponent(rfc5987Match[1])
      } else {
        // 回退到标准格式：filename="filename" 或 filename=filename
        const filenameMatch = contentDisposition.match(/filename[^;=\n]*=((['"]).*?\2|[^;\n]*)/)
        if (filenameMatch && filenameMatch[1]) {
          filename = decodeURIComponent(filenameMatch[1].replace(/['"]/g, ''))
        }
      }
    }
    
    link.setAttribute('download', filename)
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
    window.URL.revokeObjectURL(url)
    
    ElMessage.success('导出成功')
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error || '导出失败')
  } finally {
    exporting.value = false
  }
}
</script>

<style scoped>
.waiting-payment-page {
  padding: 20px;
  min-height: calc(100vh - 60px);
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 10px;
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

.audit-logs-container {
  padding: 20px;
  background-color: #f5f7fa;
}

.logs-header {
  margin-bottom: 15px;
}

.logs-header h4 {
  margin: 0;
  color: #303133;
  font-size: 16px;
  font-weight: 600;
}

.log-content {
  padding: 10px 0;
}

.log-action {
  margin-bottom: 8px;
}

.log-description {
  color: #606266;
  margin-bottom: 8px;
  line-height: 1.6;
}

.log-operator {
  color: #909399;
  font-size: 12px;
}

.action-buttons {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}
</style>

