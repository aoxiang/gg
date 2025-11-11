<template>
  <div class="users-page">
    <el-card>
      <template #header>
        <div class="header-actions">
          <h3>{{ pageTitle }}</h3>
          <div class="header-right">
            <div v-if="userStore.isSuperAdmin" class="filter-tabs">
              <el-radio-group v-model="roleFilter" size="small" @change="handleRoleFilterChange">
                <el-radio-button label="all">全部用户</el-radio-button>
                <el-radio-button label="admin">管理员</el-radio-button>
                <el-radio-button label="user">普通用户</el-radio-button>
              </el-radio-group>
            </div>
            <el-tag v-else type="info">
              仅显示普通用户
            </el-tag>
          </div>
        </div>
      </template>

      <!-- 搜索栏 -->
      <div class="search-bar">
        <el-input
          v-model="searchKeyword"
          placeholder="搜索用户名或邮箱"
          clearable
          style="width: 300px; margin-right: 10px;"
          @clear="handleSearch"
          @keyup.enter="handleSearch"
        >
          <template #prefix>
            <el-icon><Search /></el-icon>
          </template>
        </el-input>
        <el-button type="primary" @click="handleSearch">搜索</el-button>
        <el-button @click="handleReset">重置</el-button>
      </div>

      <!-- 批量操作栏（仅超级管理员可见） -->
      <div v-if="userStore.isSuperAdmin && roleFilter === 'user'" style="margin-bottom: 15px;">
        <el-button 
          type="primary" 
          :disabled="selectedUserIds.length === 0"
          @click="showBatchAssignDialog"
        >
          批量分配管理员 (已选择 {{ selectedUserIds.length }} 个)
        </el-button>
        <el-button 
          type="warning" 
          :disabled="selectedUserIds.length === 0"
          @click="handleBatchUnassign"
          style="margin-left: 10px;"
        >
          批量取消分配 (已选择 {{ selectedUserIds.length }} 个)
        </el-button>
      </div>

      <el-table 
        :data="users" 
        v-loading="loading" 
        style="margin-top: 20px;"
        @selection-change="handleSelectionChange"
      >
        <el-table-column 
          v-if="userStore.isSuperAdmin && roleFilter === 'user'"
          type="selection" 
          width="55" 
        />
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="username" label="用户名" />
        <el-table-column prop="role" label="角色">
          <template #default="scope">
            <el-tag
              :type="
                scope.row.role === 'super_admin'
                  ? 'danger'
                  : scope.row.role === 'admin'
                  ? 'warning'
                  : 'info'
              "
            >
              {{
                scope.row.role === 'super_admin'
                  ? '超级管理员'
                  : scope.row.role === 'admin'
                  ? '管理员'
                  : '普通用户'
              }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="level.name" label="层级" />
        <el-table-column 
          v-if="userStore.isSuperAdmin && roleFilter === 'user'"
          label="所属管理员" 
          width="150"
        >
          <template #default="scope">
            <span v-if="scope.row.admin_user">
              {{ scope.row.admin_user.username }}
            </span>
            <el-tag v-else type="info" size="small">未分配</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="wallet.balance" label="剩余积分" width="120">
          <template #default="scope">
            <span style="font-weight: bold; color: #409eff;">
              {{ scope.row.wallet?.balance || 0 }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="注册时间">
          <template #default="scope">
            {{ formatDateTime(scope.row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" :width="userStore.isSuperAdmin && roleFilter === 'user' ? 450 : userStore.isSuperAdmin ? 350 : 150">
          <template #default="scope">
            <el-button
              type="primary"
              size="small"
              @click="showEditDialog(scope.row)"
            >
              编辑
            </el-button>
            <el-button
              v-if="userStore.isSuperAdmin && scope.row.role === 'user'"
              type="warning"
              size="small"
              @click="showAssignAdminDialog(scope.row)"
              style="margin-left: 8px;"
            >
              {{ scope.row.admin_user ? '更换管理员' : '分配管理员' }}
            </el-button>
            <el-button
              v-if="userStore.isSuperAdmin && scope.row.role === 'user' && scope.row.admin_user"
              type="info"
              size="small"
              @click="handleUnassignAdmin(scope.row)"
              style="margin-left: 8px;"
            >
              取消分配
            </el-button>
            <el-button
              v-if="userStore.isSuperAdmin"
              type="success"
              size="small"
              @click="showAddPointsDialog(scope.row)"
              style="margin-left: 8px;"
            >
              添加积分
            </el-button>
            <el-button
              v-if="userStore.isSuperAdmin"
              type="danger"
              size="small"
              @click="showDeductPointsDialog(scope.row)"
              style="margin-left: 8px;"
            >
              扣除积分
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

    <!-- 编辑用户对话框 -->
    <el-dialog 
      v-model="editDialogVisible" 
      :title="userStore.isSuperAdmin ? '编辑管理员' : '编辑用户'" 
      width="500px"
    >
      <el-form :model="editForm" label-width="100px">
        <el-form-item label="用户名">
          <el-input v-model="editForm.username" disabled />
        </el-form-item>
        
        <!-- 超级管理员：可以设置所有角色 -->
        <el-form-item v-if="userStore.isSuperAdmin" label="角色" required>
          <el-select v-model="editForm.role" placeholder="请选择角色">
            <el-option label="普通用户" value="user">
              <div style="display: flex; flex-direction: column;">
                <span>普通用户</span>
                <span style="font-size: 12px; color: #909399;">只能使用基础功能</span>
              </div>
            </el-option>
            <el-option label="管理员" value="admin">
              <div style="display: flex; flex-direction: column;">
                <span>管理员</span>
                <span style="font-size: 12px; color: #909399;">可以审核视频和提现，管理普通用户</span>
              </div>
            </el-option>
            <el-option label="超级管理员" value="super_admin">
              <div style="display: flex; flex-direction: column;">
                <span>超级管理员</span>
                <span style="font-size: 12px; color: #909399;">拥有所有权限</span>
              </div>
            </el-option>
          </el-select>
        </el-form-item>
        
        <!-- 普通管理员：只能设置层级 -->
        <el-form-item label="层级" required>
          <el-select v-model="editForm.level_id" placeholder="请选择层级">
            <el-option
              v-for="level in levels"
              :key="level.id"
              :label="`${level.name} (审核通过${level.approval_points}分)`"
              :value="level.id"
            />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="updateUser">保存</el-button>
      </template>
    </el-dialog>

    <!-- 添加积分对话框 -->
    <el-dialog 
      v-model="addPointsDialogVisible" 
      title="添加积分" 
      width="500px"
    >
      <el-form :model="addPointsForm" :rules="addPointsRules" ref="addPointsFormRef" label-width="100px">
        <el-form-item label="用户名">
          <el-input v-model="addPointsForm.username" disabled />
        </el-form-item>
        <el-form-item label="积分数量" prop="points">
          <el-input-number
            v-model="addPointsForm.points"
            :min="1"
            :max="100000"
            :precision="0"
            style="width: 100%;"
            placeholder="请输入要添加的积分数量"
          />
        </el-form-item>
        <el-form-item label="备注说明" prop="description">
          <el-input
            v-model="addPointsForm.description"
            type="textarea"
            :rows="4"
            placeholder="请输入添加积分的原因或说明（必填）"
            maxlength="500"
            show-word-limit
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="addPointsDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleAddPoints" :loading="addingPoints">确认添加</el-button>
      </template>
    </el-dialog>

    <!-- 扣除积分对话框 -->
    <el-dialog 
      v-model="deductPointsDialogVisible" 
      title="扣除积分" 
      width="500px"
    >
      <el-form :model="deductPointsForm" :rules="deductPointsRules" ref="deductPointsFormRef" label-width="100px">
        <el-form-item label="用户名">
          <el-input v-model="deductPointsForm.username" disabled />
        </el-form-item>
        <el-form-item label="当前余额">
          <el-input :value="deductPointsForm.current_balance || 0" disabled />
        </el-form-item>
        <el-form-item label="扣除数量" prop="points">
          <el-input-number
            v-model="deductPointsForm.points"
            :min="1"
            :max="deductPointsForm.current_balance || 100000"
            :precision="0"
            style="width: 100%;"
            placeholder="请输入要扣除的积分数量"
          />
        </el-form-item>
        <el-form-item label="备注说明" prop="description">
          <el-input
            v-model="deductPointsForm.description"
            type="textarea"
            :rows="4"
            placeholder="请输入扣除积分的原因或说明（必填）"
            maxlength="500"
            show-word-limit
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="deductPointsDialogVisible = false">取消</el-button>
        <el-button type="danger" @click="handleDeductPoints" :loading="deductingPoints">确认扣除</el-button>
      </template>
    </el-dialog>

    <!-- 分配管理员对话框 -->
    <el-dialog 
      v-model="assignAdminDialogVisible" 
      :title="assignAdminForm.user_id ? '分配管理员' : '批量分配管理员'" 
      width="500px"
    >
      <el-form :model="assignAdminForm" label-width="100px">
        <el-form-item v-if="assignAdminForm.user_id" label="用户名">
          <el-input :value="assignAdminForm.username" disabled />
        </el-form-item>
        <el-form-item v-else label="已选用户">
          <div style="max-height: 150px; overflow-y: auto; border: 1px solid #dcdfe6; border-radius: 4px; padding: 10px;">
            <el-tag
              v-for="userId in selectedUserIds"
              :key="userId"
              style="margin: 5px;"
            >
              {{ getUserNameById(userId) }}
            </el-tag>
          </div>
        </el-form-item>
        <el-form-item label="选择管理员" required>
          <el-select 
            v-model="assignAdminForm.admin_user_id" 
            placeholder="请选择管理员"
            style="width: 100%;"
            filterable
          >
            <el-option
              v-for="admin in adminUsers"
              :key="admin.id"
              :label="`${admin.username} (${admin.role === 'super_admin' ? '超级管理员' : '管理员'})`"
              :value="admin.id"
            />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="assignAdminDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleAssignAdmin" :loading="assigningAdmin">确定</el-button>
      </template>
    </el-dialog>

  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Search } from '@element-plus/icons-vue'
import { useUserStore } from '../../store/user'
import api from '../../api'
import { formatDateTime } from '../../utils/date'

const userStore = useUserStore()

interface User {
  id: number
  username: string
  role: string
  level_id: number
  level?: {
    name: string
  }
  admin_user?: {
    id: number
    username: string
  }
  wallet?: {
    balance: number
    total_earn: number
  }
  created_at: string
}

interface Level {
  id: number
  name: string
  level: number
  upload_points: number
  approval_points: number
}

interface PaginationResponse {
  total: number
  page: number
  page_size: number
  data: User[]
}

const users = ref<User[]>([])
const levels = ref<Level[]>([])
const adminUsers = ref<User[]>([]) // 管理员列表
const loading = ref(false)
const editDialogVisible = ref(false)
const roleFilter = ref('all') // 角色筛选：all, admin, user
const searchKeyword = ref('')
const selectedUserIds = ref<number[]>([]) // 选中的用户ID列表
const pagination = ref({
  page: 1,
  pageSize: 10,
  total: 0,
})
const editForm = ref({
  user_id: 0,
  username: '',
  role: 'user',
  level_id: 1,
})

const addPointsDialogVisible = ref(false)
const addPointsFormRef = ref()
const addingPoints = ref(false)
const addPointsForm = ref({
  user_id: 0,
  username: '',
  points: 0,
  description: '',
})

const addPointsRules = {
  points: [
    { required: true, message: '请输入积分数量', trigger: 'blur' },
    { type: 'number', min: 1, message: '积分数量必须大于0', trigger: 'blur' },
  ],
  description: [
    { required: true, message: '请输入备注说明', trigger: 'blur' },
    { min: 1, max: 500, message: '备注说明长度在1到500个字符之间', trigger: 'blur' },
  ],
}

const deductPointsDialogVisible = ref(false)
const deductPointsFormRef = ref()
const deductingPoints = ref(false)
const deductPointsForm = ref({
  user_id: 0,
  username: '',
  current_balance: 0,
  points: 0,
  description: '',
})

const deductPointsRules = {
  points: [
    { required: true, message: '请输入扣除积分数量', trigger: 'blur' },
    { type: 'number', min: 1, message: '扣除积分数量必须大于0', trigger: 'blur' },
  ],
  description: [
    { required: true, message: '请输入备注说明', trigger: 'blur' },
    { min: 1, max: 500, message: '备注说明长度在1到500个字符之间', trigger: 'blur' },
  ],
}

const assignAdminDialogVisible = ref(false)
const assigningAdmin = ref(false)
const assignAdminForm = ref({
  user_id: 0 as number | null,
  username: '',
  admin_user_id: null as number | null,
})

// 计算页面标题
const pageTitle = computed(() => {
  if (!userStore.isSuperAdmin) {
    return '用户管理'
  }
  
  // 根据筛选条件和搜索关键词动态显示标题
  if (searchKeyword.value) {
    // 有搜索关键词时，显示搜索相关标题
    if (roleFilter.value === 'admin') {
      return '管理员搜索'
    } else if (roleFilter.value === 'user') {
      return '普通用户搜索'
    } else {
      return '用户搜索'
    }
  } else {
    // 没有搜索关键词时，根据筛选条件显示
    if (roleFilter.value === 'admin') {
      return '管理员管理'
    } else if (roleFilter.value === 'user') {
      return '普通用户管理'
    } else {
      return '全部用户管理'
    }
  }
})

onMounted(async () => {
  // 确保用户信息已加载
  if (!userStore.user) {
    try {
      await userStore.fetchProfile()
    } catch (error) {
      console.error('获取用户信息失败:', error)
    }
  }
  fetchUsers()
  fetchLevels()
  if (userStore.isSuperAdmin) {
    fetchAdminUsers()
  }
})

// 监听角色筛选变化
watch(roleFilter, () => {
  pagination.value.page = 1 // 重置到第一页
  fetchUsers()
})

const fetchUsers = async () => {
  loading.value = true
  try {
    const params: any = {
      page: pagination.value.page,
      page_size: pagination.value.pageSize,
    }
    
    // 添加搜索关键词（去除首尾空格）
    const keyword = searchKeyword.value?.trim()
    if (keyword) {
      params.keyword = keyword
    }
    
    // 添加角色筛选（只有超级管理员可以使用）
    if (userStore.isSuperAdmin && roleFilter.value !== 'all') {
      params.role = roleFilter.value
    }

    console.log('搜索参数:', JSON.stringify(params, null, 2)) // 调试日志
    console.log('搜索关键词:', keyword || '(空)') // 调试日志
    const response = await api.get('/admin/users', { params })
    
    console.log('完整响应对象:', response) // 调试日志
    console.log('响应状态:', response.status) // 调试日志
    console.log('响应数据:', response.data) // 调试日志
    console.log('响应数据类型:', typeof response.data) // 调试日志
    
    // 检查响应数据结构
    if (response.data && typeof response.data === 'object') {
      // 如果返回的是分页结构
      if ('data' in response.data) {
        const data: PaginationResponse = response.data
        users.value = data.data || []
        pagination.value.total = data.total || 0
        console.log('返回用户数量:', users.value.length, '总数:', data.total) // 调试日志
      } else if (Array.isArray(response.data)) {
        // 如果返回的是数组（兼容旧格式）
        users.value = response.data
        pagination.value.total = response.data.length
      } else {
        users.value = []
        pagination.value.total = 0
      }
    } else {
      users.value = []
      pagination.value.total = 0
    }
    
    // 如果是普通管理员，后端已经只返回普通用户，这里不需要再过滤
  } catch (error: any) {
    console.error('获取用户列表失败 - 完整错误:', error)
    console.error('错误响应:', error.response)
    console.error('错误状态:', error.response?.status)
    console.error('错误数据:', error.response?.data)
    ElMessage.error(error.response?.data?.error || error.message || '获取用户列表失败')
    users.value = []
    pagination.value.total = 0
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.value.page = 1 // 重置到第一页
  fetchUsers()
}

const handleReset = () => {
  searchKeyword.value = ''
  roleFilter.value = 'all'
  pagination.value.page = 1
  fetchUsers()
}

const handleRoleFilterChange = () => {
  pagination.value.page = 1
  fetchUsers()
}

const handlePageChange = (page: number) => {
  pagination.value.page = page
  fetchUsers()
}

const handleSizeChange = (size: number) => {
  pagination.value.pageSize = size
  pagination.value.page = 1
  fetchUsers()
}

const fetchLevels = async () => {
  try {
    const response = await api.get('/admin/levels')
    levels.value = response.data || []
  } catch (error) {
    console.error('Failed to fetch levels:', error)
  }
}

const showEditDialog = (user: User) => {
  editForm.value = {
    user_id: user.id,
    username: user.username,
    role: user.role,
    level_id: user.level_id,
  }
  editDialogVisible.value = true
}

const updateUser = async () => {
  try {
    await api.post('/admin/users/role-level', editForm.value)
    ElMessage.success('用户信息更新成功')
    editDialogVisible.value = false
    fetchUsers() // 刷新列表
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error || '更新失败')
  }
}

const showAddPointsDialog = (user: User) => {
  addPointsForm.value = {
    user_id: user.id,
    username: user.username,
    points: 0,
    description: '',
  }
  addPointsDialogVisible.value = true
}

const handleAddPoints = async () => {
  if (!addPointsFormRef.value) return
  
  await addPointsFormRef.value.validate(async (valid: boolean) => {
    if (!valid) return

    addingPoints.value = true
    try {
      await api.post('/super-admin/users/add-points', {
        user_id: addPointsForm.value.user_id,
        points: addPointsForm.value.points,
        description: addPointsForm.value.description,
      })
      
      ElMessage.success(`成功给用户 ${addPointsForm.value.username} 添加 ${addPointsForm.value.points} 积分`)
      addPointsDialogVisible.value = false
      // 刷新用户列表以显示最新余额
      fetchUsers()
    } catch (error: any) {
      ElMessage.error(error.response?.data?.error || '添加积分失败')
    } finally {
      addingPoints.value = false
    }
  })
}

const showDeductPointsDialog = async (user: User) => {
  // 获取用户钱包余额
  try {
    const response = await api.get('/admin/users/wallet', {
      params: { user_id: user.id }
    })
    deductPointsForm.value = {
      user_id: user.id,
      username: user.username,
      current_balance: response.data?.balance || 0,
      points: 0,
      description: '',
    }
  } catch (error: any) {
    // 如果无法获取余额，设置为0
    deductPointsForm.value = {
      user_id: user.id,
      username: user.username,
      current_balance: 0,
      points: 0,
      description: '',
    }
    ElMessage.warning('无法获取用户余额，请手动确认')
  }
  deductPointsDialogVisible.value = true
}

const handleDeductPoints = async () => {
  if (!deductPointsFormRef.value) return
  
  await deductPointsFormRef.value.validate(async (valid: boolean) => {
    if (!valid) return

    // 验证扣除数量不超过余额
    if (deductPointsForm.value.points > deductPointsForm.value.current_balance) {
      ElMessage.warning(`扣除积分不能超过当前余额（${deductPointsForm.value.current_balance}）`)
      return
    }

    deductingPoints.value = true
    try {
      await api.post('/super-admin/users/deduct-points', {
        user_id: deductPointsForm.value.user_id,
        points: deductPointsForm.value.points,
        description: deductPointsForm.value.description,
      })
      
      ElMessage.success(`成功扣除用户 ${deductPointsForm.value.username} ${deductPointsForm.value.points} 积分`)
      deductPointsDialogVisible.value = false
      // 刷新用户列表以显示最新余额
      fetchUsers()
    } catch (error: any) {
      ElMessage.error(error.response?.data?.error || '扣除积分失败')
    } finally {
      deductingPoints.value = false
    }
  })
}

// 获取管理员列表
const fetchAdminUsers = async () => {
  try {
    const response = await api.get('/admin/users', {
      params: {
        role: 'admin',
        page: 1,
        page_size: 1000, // 获取所有管理员
      },
    })
    
    if (response.data && response.data.data) {
      adminUsers.value = response.data.data
    } else if (Array.isArray(response.data)) {
      adminUsers.value = response.data
    }
  } catch (error) {
    console.error('获取管理员列表失败:', error)
  }
}

// 表格选择变化
const handleSelectionChange = (selection: User[]) => {
  selectedUserIds.value = selection.map(user => user.id)
}

// 显示分配管理员对话框（单个用户）
const showAssignAdminDialog = (user: User) => {
  assignAdminForm.value = {
    user_id: user.id,
    username: user.username,
    admin_user_id: user.admin_user?.id || null,
  }
  assignAdminDialogVisible.value = true
}

// 显示批量分配管理员对话框
const showBatchAssignDialog = () => {
  if (selectedUserIds.value.length === 0) {
    ElMessage.warning('请至少选择一个用户')
    return
  }
  assignAdminForm.value = {
    user_id: null,
    username: '',
    admin_user_id: null,
  }
  assignAdminDialogVisible.value = true
}

// 分配管理员
const handleAssignAdmin = async () => {
  if (!assignAdminForm.value.admin_user_id) {
    ElMessage.warning('请选择管理员')
    return
  }

  assigningAdmin.value = true
  try {
    const userIds = assignAdminForm.value.user_id 
      ? [assignAdminForm.value.user_id] 
      : selectedUserIds.value

    const response = await api.post('/super-admin/users/assign-to-admin', {
      user_ids: userIds,
      admin_user_id: assignAdminForm.value.admin_user_id,
    })

    ElMessage.success(response.data?.message || '分配成功')
    assignAdminDialogVisible.value = false
    selectedUserIds.value = [] // 清空选择
    fetchUsers() // 刷新列表
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error || '分配失败')
  } finally {
    assigningAdmin.value = false
  }
}

// 取消分配管理员（单个用户）
const handleUnassignAdmin = async (user: User) => {
  try {
    await ElMessageBox.confirm(
      `确定要取消用户 "${user.username}" 的管理员分配吗？`,
      '确认取消分配',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      }
    )

    const response = await api.post('/super-admin/users/unassign-from-admin', {
      user_ids: [user.id],
    })

    ElMessage.success(response.data?.message || '取消分配成功')
    fetchUsers() // 刷新列表
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.response?.data?.error || '取消分配失败')
    }
  }
}

// 批量取消分配
const handleBatchUnassign = async () => {
  if (selectedUserIds.value.length === 0) {
    ElMessage.warning('请至少选择一个用户')
    return
  }

  try {
    await ElMessageBox.confirm(
      `确定要取消 ${selectedUserIds.value.length} 个用户的管理员分配吗？`,
      '确认批量取消分配',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      }
    )

    const response = await api.post('/super-admin/users/unassign-from-admin', {
      user_ids: selectedUserIds.value,
    })

    ElMessage.success(response.data?.message || '取消分配成功')
    selectedUserIds.value = [] // 清空选择
    fetchUsers() // 刷新列表
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.response?.data?.error || '取消分配失败')
    }
  }
}

// 根据用户ID获取用户名
const getUserNameById = (userId: number) => {
  const user = users.value.find(u => u.id === userId)
  return user ? user.username : `用户 #${userId}`
}

</script>

<style scoped>
.users-page {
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

.header-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 10px;
}

.filter-tabs {
  display: flex;
  align-items: center;
  gap: 10px;
}

.search-bar {
  display: flex;
  align-items: center;
  margin-bottom: 20px;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>

