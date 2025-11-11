<template>
  <div class="taobao-accounts-page">
    <el-card>
      <template #header>
        <div class="header-actions">
          <h3>淘宝账号管理</h3>
          <div>
            <el-button
              type="success"
              :disabled="selectedAccountIds.length === 0"
              @click="showBatchAssignDialog"
              style="margin-right: 10px;"
            >
              批量分配 ({{ selectedAccountIds.length }})
            </el-button>
            <el-button type="primary" @click="showCreateDialog">
              <el-icon><Plus /></el-icon>
              创建淘宝账号
            </el-button>
          </div>
        </div>
      </template>

      <!-- 搜索栏 -->
      <div class="search-bar">
        <el-form :inline="true" :model="searchForm" class="search-form">
          <el-form-item label="类目">
            <el-input
              v-model="searchForm.category"
              placeholder="类目"
              clearable
              style="width: 200px;"
              @clear="handleSearch"
              @keyup.enter="handleSearch"
            >
              <template #prefix>
                <el-icon><Search /></el-icon>
              </template>
            </el-input>
          </el-form-item>
          <el-form-item label="描述">
            <el-input
              v-model="searchForm.description"
              placeholder="描述"
              clearable
              style="width: 200px;"
              @clear="handleSearch"
              @keyup.enter="handleSearch"
            >
              <template #prefix>
                <el-icon><Search /></el-icon>
              </template>
            </el-input>
          </el-form-item>
          <el-form-item label="用户账号">
            <el-input
              v-model="searchForm.user_keyword"
              placeholder="用户名"
              clearable
              style="width: 200px;"
              @clear="handleSearch"
              @keyup.enter="handleSearch"
            >
              <template #prefix>
                <el-icon><Search /></el-icon>
              </template>
            </el-input>
          </el-form-item>
          <el-form-item label="分配状态">
            <el-select
              v-model="searchForm.assignment_status"
              placeholder="全部状态"
              clearable
              style="width: 120px;"
              @change="handleSearch"
            >
              <el-option label="未分配" value="unassigned" />
              <el-option label="已分配" value="assigned" />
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

      <el-table
        :data="accounts"
        v-loading="loading"
        style="margin-top: 20px;"
        @selection-change="handleSelectionChange"
        @sort-change="handleSortChange"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="account_name" label="淘宝账号" min-width="150" />
        <el-table-column prop="category" label="类目" min-width="150" />
        <el-table-column prop="assignment_status" label="分配状态" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.assignment_status === 'assigned' ? 'success' : 'warning'">
              {{ scope.row.assignment_status === 'assigned' ? '已分配' : '未分配' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="assigned_users" label="已分配用户" min-width="200">
          <template #default="scope">
            <div v-if="scope.row.assigned_users && scope.row.assigned_users.length > 0">
              <el-tag
                v-for="user in scope.row.assigned_users"
                :key="user.id"
                style="margin-right: 5px; margin-bottom: 5px;"
              >
                {{ user.username }}
              </el-tag>
            </div>
            <span v-else style="color: #909399;">暂无</span>
          </template>
        </el-table-column>
        <el-table-column
          prop="total_videos"
          label="视频总数"
          width="100"
          sortable="custom"
        >
          <template #default="scope">
            {{ scope.row.total_videos || 0 }}
          </template>
        </el-table-column>
        <el-table-column
          prop="approved_videos"
          label="通过数量"
          width="100"
          sortable="custom"
        >
          <template #default="scope">
            {{ scope.row.approved_videos || 0 }}
          </template>
        </el-table-column>
        <el-table-column
          prop="today_videos"
          label="当日上传"
          width="100"
          sortable="custom"
        >
          <template #default="scope">
            {{ scope.row.today_videos || 0 }}
          </template>
        </el-table-column>
        <el-table-column
          prop="daily_upload_limit"
          label="每日上传限制"
          width="120"
        >
          <template #default="scope">
            {{ scope.row.daily_upload_limit || 5 }}
          </template>
        </el-table-column>
        <el-table-column
          prop="approval_rate"
          label="通过率"
          width="100"
          sortable="custom"
        >
          <template #default="scope">
            {{ scope.row.approval_rate ? scope.row.approval_rate.toFixed(1) + '%' : '0.0%' }}
          </template>
        </el-table-column>
        <el-table-column
          prop="assignment_time"
          label="分配时间"
          width="180"
          sortable="custom"
        >
          <template #default="scope">
            {{ scope.row.assignment_time ? formatDateTime(scope.row.assignment_time) : '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="description" label="描述" min-width="200" show-overflow-tooltip />
        <el-table-column prop="created_at" label="创建时间" width="180">
          <template #default="scope">
            {{ formatDateTime(scope.row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="350" fixed="right">
          <template #default="scope">
            <el-button type="success" size="small" @click="showAssignUsersDialog(scope.row)">
              分配用户
            </el-button>
            <el-button
              v-if="scope.row.assignment_status === 'assigned'"
              type="warning"
              size="small"
              @click="handleRevokeAccount(scope.row)"
            >
              收回账号
            </el-button>
            <el-button type="primary" size="small" @click="showEditDialog(scope.row)">
              编辑
            </el-button>
            <el-button type="danger" size="small" @click="deleteAccount(scope.row.id)">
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
          :total="pagination.total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handlePageChange"
        />
      </div>
    </el-card>

    <!-- 创建/编辑对话框 -->
    <el-dialog
      v-model="editDialogVisible"
      :title="editForm.id ? '编辑淘宝账号' : '创建淘宝账号'"
      width="600px"
    >
      <el-form :model="editForm" :rules="rules" ref="editFormRef" label-width="120px">
        <el-form-item label="账号名称" prop="account_name">
          <el-input
            v-model="editForm.account_name"
            placeholder="请输入淘宝账号名称"
            maxlength="100"
            show-word-limit
          />
        </el-form-item>
        <el-form-item label="类目" prop="category">
          <el-input
            v-model="editForm.category"
            placeholder="请输入类目"
            maxlength="100"
            show-word-limit
          />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-radio-group v-model="editForm.status">
            <el-radio label="active">启用</el-radio>
            <el-radio label="inactive">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="描述">
          <el-input
            v-model="editForm.description"
            type="textarea"
            :rows="4"
            placeholder="请输入描述（可选）"
          />
        </el-form-item>
        <el-form-item label="每日上传限制" prop="daily_upload_limit">
          <el-input-number
            v-model="editForm.daily_upload_limit"
            :min="1"
            :max="100"
            placeholder="每个用户每天最多上传的视频数量"
            style="width: 100%"
          />
          <div style="font-size: 12px; color: #909399; margin-top: 5px;">
            每个用户每天对该账号最多可上传的视频数量
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitting">
          确定
        </el-button>
      </template>
    </el-dialog>

    <!-- 分配用户对话框 -->
    <el-dialog
      v-model="assignUsersDialogVisible"
      title="分配用户"
      width="700px"
    >
      <div style="margin-bottom: 15px;">
        <strong>淘宝账号：</strong>{{ currentAssignAccount?.account_name }} ({{ currentAssignAccount?.category }})
      </div>
      
      <!-- 搜索用户 -->
      <div style="margin-bottom: 15px;">
        <el-input
          v-model="userSearchKeyword"
          placeholder="搜索用户名"
          clearable
          @clear="handleUserSearch"
          @keyup.enter="handleUserSearch"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
          <template #append>
            <el-button @click="handleUserSearch">搜索</el-button>
          </template>
        </el-input>
      </div>

      <!-- 搜索结果列表 -->
      <div style="max-height: 400px; overflow-y: auto; border: 1px solid #dcdfe6; border-radius: 4px; padding: 10px;">
        <el-checkbox-group v-model="selectedUserIds" style="width: 100%;">
          <div
            v-for="user in searchedUsers"
            :key="user.id"
            style="padding: 8px; border-bottom: 1px solid #f0f0f0; display: flex; align-items: center;"
          >
            <el-checkbox :label="user.id" style="flex: 1;">
              <span style="margin-left: 8px;">{{ user.username }}</span>
            </el-checkbox>
          </div>
          <div v-if="searchedUsers.length === 0 && !searchingUsers" style="text-align: center; padding: 20px; color: #909399;">
            请输入关键词搜索用户
          </div>
          <div v-if="searchingUsers" style="text-align: center; padding: 20px;">
            <el-icon class="is-loading"><Loading /></el-icon>
            <span style="margin-left: 8px;">搜索中...</span>
          </div>
        </el-checkbox-group>
      </div>

      <!-- 已选择的用户 -->
      <div v-if="selectedUserIds.length > 0" style="margin-top: 15px;">
        <div style="font-weight: 500; margin-bottom: 8px;">已选择 {{ selectedUserIds.length }} 个用户：</div>
        <div style="display: flex; flex-wrap: wrap; gap: 8px;">
          <el-tag
            v-for="userId in selectedUserIds"
            :key="userId"
            closable
            @close="selectedUserIds = selectedUserIds.filter(id => id !== userId)"
          >
            {{ getUserNameById(userId) }}
          </el-tag>
        </div>
      </div>

      <template #footer>
        <el-button @click="assignUsersDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleAssignUsers" :loading="assigning">
          确定
        </el-button>
      </template>
    </el-dialog>

    <!-- 批量分配对话框 -->
    <el-dialog
      v-model="batchAssignDialogVisible"
      title="批量分配淘宝账号"
      width="700px"
    >
      <div style="margin-bottom: 15px;">
        <strong>已选择 {{ selectedAccountIds.length }} 个淘宝账号：</strong>
        <div style="margin-top: 10px; max-height: 150px; overflow-y: auto; border: 1px solid #dcdfe6; border-radius: 4px; padding: 10px;">
          <el-tag
            v-for="accountId in selectedAccountIds"
            :key="accountId"
            style="margin-right: 5px; margin-bottom: 5px;"
          >
            {{ getAccountNameById(accountId) }}
          </el-tag>
        </div>
      </div>
      
      <!-- 搜索用户 -->
      <div style="margin-bottom: 15px;">
        <el-input
          v-model="batchAssignUserKeyword"
          placeholder="搜索用户名"
          clearable
          @clear="handleBatchAssignUserSearch"
          @keyup.enter="handleBatchAssignUserSearch"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
          <template #append>
            <el-button @click="handleBatchAssignUserSearch">搜索</el-button>
          </template>
        </el-input>
      </div>

      <!-- 搜索结果列表 -->
      <div style="max-height: 300px; overflow-y: auto; border: 1px solid #dcdfe6; border-radius: 4px; padding: 10px;">
        <el-radio-group v-model="batchAssignSelectedUserId" style="width: 100%;">
          <div
            v-for="user in batchAssignSearchedUsers"
            :key="user.id"
            style="padding: 8px; border-bottom: 1px solid #f0f0f0; display: flex; align-items: center;"
          >
            <el-radio :label="user.id" style="flex: 1;">
              <span style="margin-left: 8px;">{{ user.username }}</span>
            </el-radio>
          </div>
          <div v-if="batchAssignSearchedUsers.length === 0 && !batchAssignSearching" style="text-align: center; padding: 20px; color: #909399;">
            请输入关键词搜索用户
          </div>
          <div v-if="batchAssignSearching" style="text-align: center; padding: 20px;">
            <el-icon class="is-loading"><Loading /></el-icon>
            <span style="margin-left: 8px;">搜索中...</span>
          </div>
        </el-radio-group>
      </div>

      <template #footer>
        <el-button @click="batchAssignDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleBatchAssign" :loading="batchAssigning" :disabled="!batchAssignSelectedUserId">
          确定
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance } from 'element-plus'
import { Plus, Search, Loading } from '@element-plus/icons-vue'
import api from '../../api'
import { formatDateTime } from '../../utils/date'

interface AssignedUser {
  id: number
  username: string
}

interface TaobaoAccount {
  id: number
  account_name: string
  category: string
  status: string
  assignment_status?: string
  assigned_users?: AssignedUser[]
  total_videos?: number
  approved_videos?: number
  today_videos?: number
  approval_rate?: number
  assignment_time?: string
  description: string
  daily_upload_limit?: number
  created_at: string
}

const accounts = ref<TaobaoAccount[]>([])
const loading = ref(false)
const editDialogVisible = ref(false)
const submitting = ref(false)
const editFormRef = ref<FormInstance>()
const assignUsersDialogVisible = ref(false)
const searchedUsers = ref<any[]>([])
const selectedUserIds = ref<number[]>([])
const currentAssignAccount = ref<TaobaoAccount | null>(null)
const assigning = ref(false)
const userSearchKeyword = ref('')
const searchingUsers = ref(false)

// 批量分配相关
const selectedAccountIds = ref<number[]>([])
const batchAssignDialogVisible = ref(false)
const batchAssignUserKeyword = ref('')
const batchAssignSearchedUsers = ref<any[]>([])
const batchAssignSearching = ref(false)
const batchAssignSelectedUserId = ref<number | null>(null)
const batchAssigning = ref(false)

const searchForm = ref({
  category: '',
  description: '',
  user_keyword: '',
  assignment_status: '',
})

const sortParams = ref({
  sort_by: '',
  sort_order: 'desc',
})

const pagination = ref({
  page: 1,
  pageSize: 20,
  total: 0,
})

const editForm = ref({
  id: 0,
  account_name: '',
  category: '',
  status: 'active',
  description: '',
  daily_upload_limit: 5,
})

const rules = {
  account_name: [{ required: true, message: '请输入账号名称', trigger: 'blur' }],
  category: [{ required: true, message: '请输入类目', trigger: 'blur' }],
  status: [{ required: true, message: '请选择状态', trigger: 'change' }],
}

onMounted(() => {
  fetchAccounts()
})

const fetchAccounts = async () => {
  loading.value = true
  try {
    const params: any = {
      page: pagination.value.page,
      page_size: pagination.value.pageSize,
    }
    
    console.log('分页参数:', { page: params.page, page_size: params.page_size })

    // 添加类目搜索
    if (searchForm.value.category) {
      params.category = searchForm.value.category.trim()
    }

    // 添加描述搜索
    if (searchForm.value.description) {
      params.description = searchForm.value.description.trim()
    }

    // 添加用户账号搜索
    if (searchForm.value.user_keyword) {
      params.user_keyword = searchForm.value.user_keyword.trim()
    }

    // 添加分配状态筛选
    if (searchForm.value.assignment_status) {
      params.assignment_status = searchForm.value.assignment_status
    }

    // 添加排序参数
    if (sortParams.value.sort_by) {
      params.sort_by = sortParams.value.sort_by
      params.sort_order = sortParams.value.sort_order
      console.log('发送排序参数:', { sort_by: params.sort_by, sort_order: params.sort_order })
    }

    const response = await api.get('/admin/taobao-accounts', { params })
    
    console.log('返回数据:', {
      dataLength: response.data?.data?.length || 0,
      total: response.data?.total || 0,
      page: response.data?.page || 0,
      page_size: response.data?.page_size || 0
    })
    
    // 处理响应数据
    if (response.data && typeof response.data === 'object') {
      if ('data' in response.data) {
        // 分页结构
        accounts.value = Array.isArray(response.data.data) ? response.data.data : []
        pagination.value.total = response.data.total || 0
      } else if (Array.isArray(response.data)) {
        // 兼容旧格式（数组）
        accounts.value = response.data
        pagination.value.total = response.data.length
      } else {
        accounts.value = []
        pagination.value.total = 0
      }
    } else {
      accounts.value = []
      pagination.value.total = 0
    }
  } catch (error: any) {
    console.error('Failed to fetch accounts:', error)
    ElMessage.error('获取淘宝账号列表失败')
    accounts.value = []
    pagination.value.total = 0
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.value.page = 1 // 重置到第一页
  fetchAccounts()
}

const handleReset = () => {
  searchForm.value = {
    category: '',
    description: '',
    user_keyword: '',
    assignment_status: '',
  }
  pagination.value.page = 1
  fetchAccounts()
}

const handlePageChange = (page: number) => {
  pagination.value.page = page
  fetchAccounts()
}

const handleSizeChange = (size: number) => {
  pagination.value.pageSize = size
  pagination.value.page = 1
  fetchAccounts()
}

const handleSortChange = ({ prop, order }: { prop: string; order: string | null }) => {
  console.log('排序变化:', { prop, order })
  if (order) {
    sortParams.value.sort_by = prop
    // Element Plus 的 order 值可能是 'ascending', 'descending', 或 null
    if (order === 'ascending') {
      sortParams.value.sort_order = 'asc'
    } else if (order === 'descending') {
      sortParams.value.sort_order = 'desc'
    } else {
      sortParams.value.sort_order = 'desc'
    }
  } else {
    // 取消排序
    sortParams.value.sort_by = ''
    sortParams.value.sort_order = 'desc'
  }
  console.log('排序参数:', sortParams.value)
  pagination.value.page = 1
  fetchAccounts()
}

const showCreateDialog = () => {
  editForm.value = {
    id: 0,
    account_name: '',
    category: '',
    status: 'active',
    description: '',
    daily_upload_limit: 5,
  }
  editDialogVisible.value = true
}

const showEditDialog = (account: TaobaoAccount) => {
  editForm.value = {
    id: account.id,
    account_name: account.account_name,
    category: account.category,
    status: account.status,
    description: account.description || '',
    daily_upload_limit: account.daily_upload_limit || 5,
  }
  editDialogVisible.value = true
}

const handleSubmit = async () => {
  if (!editFormRef.value) return

  await editFormRef.value.validate(async (valid) => {
    if (!valid) return

    submitting.value = true
    try {
      if (editForm.value.id) {
        // 更新
        await api.put(`/admin/taobao-accounts/${editForm.value.id}`, {
          account_name: editForm.value.account_name,
          category: editForm.value.category,
          status: editForm.value.status,
          description: editForm.value.description,
          daily_upload_limit: editForm.value.daily_upload_limit,
        })
        ElMessage.success('淘宝账号更新成功')
      } else {
        // 创建
        await api.post('/admin/taobao-accounts', {
          account_name: editForm.value.account_name,
          category: editForm.value.category,
          status: editForm.value.status,
          description: editForm.value.description,
          daily_upload_limit: editForm.value.daily_upload_limit,
        })
        ElMessage.success('淘宝账号创建成功')
      }
      editDialogVisible.value = false
      fetchAccounts()
    } catch (error: any) {
      console.error('Failed to save account:', error)
      ElMessage.error(error.response?.data?.error || '保存失败')
    } finally {
      submitting.value = false
    }
  })
}

const deleteAccount = async (id: number) => {
  try {
    await ElMessageBox.confirm('确定要删除这个淘宝账号吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    })

    await api.delete(`/admin/taobao-accounts/${id}`)
    ElMessage.success('删除成功')
    fetchAccounts()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to delete account:', error)
      ElMessage.error('删除失败')
    }
  }
}

const handleUserSearch = async () => {
  const keyword = userSearchKeyword.value.trim()
  if (!keyword) {
    ElMessage.warning('请输入搜索关键词')
    return
  }

  searchingUsers.value = true
  try {
    const response = await api.get('/admin/users', {
      params: {
        keyword: keyword,
        role: 'user',
        page: 1,
        page_size: 50, // 限制搜索结果数量
      },
    })

    if (response.data && response.data.data) {
      searchedUsers.value = response.data.data
    } else if (Array.isArray(response.data)) {
      searchedUsers.value = response.data
    } else {
      searchedUsers.value = []
    }

    if (searchedUsers.value.length === 0) {
      ElMessage.info('未找到匹配的用户')
    }
  } catch (error) {
    console.error('Failed to search users:', error)
    ElMessage.error('搜索用户失败')
    searchedUsers.value = []
  } finally {
    searchingUsers.value = false
  }
}

const getUserNameById = (userId: number) => {
  const user = searchedUsers.value.find(u => u.id === userId)
  if (user) {
    return user.username
  }
  // 如果不在搜索结果中，尝试从已分配的用户中查找
  return `用户 #${userId}`
}

const showAssignUsersDialog = async (account: TaobaoAccount) => {
  currentAssignAccount.value = account
  selectedUserIds.value = []
  searchedUsers.value = []
  userSearchKeyword.value = ''
  
  // 获取该淘宝账号已分配的用户
  try {
    const response = await api.get(`/admin/taobao-accounts/${account.id}/users`)
    if (response.data) {
      if (response.data.user_ids) {
        selectedUserIds.value = response.data.user_ids
      }
      // 如果有用户信息，添加到搜索结果中以便显示
      if (response.data.users && Array.isArray(response.data.users)) {
        searchedUsers.value = response.data.users
      }
    }
  } catch (error) {
    console.error('Failed to fetch assigned users:', error)
  }
  
  assignUsersDialogVisible.value = true
}

const handleAssignUsers = async () => {
  if (!currentAssignAccount.value) return
  
  if (selectedUserIds.value.length === 0) {
    ElMessage.warning('请至少选择一个用户')
    return
  }
  
  assigning.value = true
  try {
    await api.post(`/admin/taobao-accounts/${currentAssignAccount.value.id}/assign-users`, {
      user_ids: selectedUserIds.value,
    })
    ElMessage.success('分配成功')
    assignUsersDialogVisible.value = false
    fetchAccounts()
  } catch (error: any) {
    console.error('Failed to assign users:', error)
    ElMessage.error(error.response?.data?.error || '分配失败')
  } finally {
    assigning.value = false
  }
}

const handleRevokeAccount = async (account: TaobaoAccount) => {
  try {
    await ElMessageBox.confirm(
      `确定要收回淘宝账号"${account.account_name}"的所有用户分配吗？`,
      '确认收回',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      }
    )

    try {
      await api.post(`/admin/taobao-accounts/${account.id}/revoke`)
      ElMessage.success('收回成功')
      fetchAccounts()
    } catch (error: any) {
      console.error('Failed to revoke account:', error)
      ElMessage.error(error.response?.data?.error || '收回失败')
    }
  } catch {
    // 用户取消
  }
}

// 批量分配相关函数
const handleSelectionChange = (selection: TaobaoAccount[]) => {
  selectedAccountIds.value = selection.map(item => item.id)
}

const getAccountNameById = (accountId: number) => {
  const account = accounts.value.find(a => a.id === accountId)
  return account ? account.account_name : `账号 #${accountId}`
}

const showBatchAssignDialog = () => {
  if (selectedAccountIds.value.length === 0) {
    ElMessage.warning('请至少选择一个淘宝账号')
    return
  }
  batchAssignDialogVisible.value = true
  batchAssignUserKeyword.value = ''
  batchAssignSearchedUsers.value = []
  batchAssignSelectedUserId.value = null
}

const handleBatchAssignUserSearch = async () => {
  const keyword = batchAssignUserKeyword.value.trim()
  if (!keyword) {
    ElMessage.warning('请输入搜索关键词')
    return
  }

  batchAssignSearching.value = true
  try {
    const response = await api.get('/admin/users', {
      params: {
        keyword: keyword,
        role: 'user',
        page: 1,
        page_size: 50,
      },
    })

    if (response.data && response.data.data) {
      batchAssignSearchedUsers.value = response.data.data
    } else if (Array.isArray(response.data)) {
      batchAssignSearchedUsers.value = response.data
    } else {
      batchAssignSearchedUsers.value = []
    }

    if (batchAssignSearchedUsers.value.length === 0) {
      ElMessage.info('未找到匹配的用户')
    }
  } catch (error) {
    console.error('Failed to search users:', error)
    ElMessage.error('搜索用户失败')
    batchAssignSearchedUsers.value = []
  } finally {
    batchAssignSearching.value = false
  }
}

const handleBatchAssign = async () => {
  if (selectedAccountIds.value.length === 0) {
    ElMessage.warning('请至少选择一个淘宝账号')
    return
  }

  if (!batchAssignSelectedUserId.value) {
    ElMessage.warning('请选择一个用户')
    return
  }

  batchAssigning.value = true
  try {
    await api.post('/admin/taobao-accounts/assign', {
      user_id: batchAssignSelectedUserId.value,
      taobao_account_ids: selectedAccountIds.value,
    })
    ElMessage.success(`成功将 ${selectedAccountIds.value.length} 个淘宝账号分配给用户`)
    batchAssignDialogVisible.value = false
    selectedAccountIds.value = []
    fetchAccounts()
  } catch (error: any) {
    console.error('Failed to batch assign:', error)
    ElMessage.error(error.response?.data?.error || '批量分配失败')
  } finally {
    batchAssigning.value = false
  }
}
</script>

<style scoped>
.taobao-accounts-page {
  padding: 0;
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
  margin: 0;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>

