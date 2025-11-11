<template>
  <div class="announcements-page">
    <el-card>
      <template #header>
        <div class="header-actions">
          <h3>公告管理</h3>
          <el-button type="primary" @click="showCreateDialog">
            <el-icon><Plus /></el-icon>
            创建公告
          </el-button>
        </div>
      </template>

      <!-- 搜索栏 -->
      <div class="search-bar">
        <el-select
          v-model="statusFilter"
          placeholder="筛选状态"
          clearable
          style="width: 150px; margin-right: 10px;"
          @change="handleSearch"
        >
          <el-option label="全部" value="" />
          <el-option label="草稿" value="draft" />
          <el-option label="已发布" value="published" />
          <el-option label="已归档" value="archived" />
        </el-select>
        <el-button type="primary" @click="handleSearch">搜索</el-button>
        <el-button @click="handleReset">重置</el-button>
      </div>

      <el-table :data="announcements" v-loading="loading" style="margin-top: 20px;">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="title" label="标题" min-width="200" />
        <el-table-column prop="content" label="内容" min-width="300" show-overflow-tooltip />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="scope">
            <el-tag
              :type="
                scope.row.status === 'published'
                  ? 'success'
                  : scope.row.status === 'draft'
                  ? 'info'
                  : 'warning'
              "
            >
              {{
                scope.row.status === 'published'
                  ? '已发布'
                  : scope.row.status === 'draft'
                  ? '草稿'
                  : '已归档'
              }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="priority" label="优先级" width="100" />
        <el-table-column prop="creator" label="创建者" width="120">
          <template #default="scope">
            {{ scope.row.creator?.username || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="published_at" label="发布时间" width="180">
          <template #default="scope">
            {{ formatDateTime(scope.row.published_at) || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="180">
          <template #default="scope">
            {{ formatDateTime(scope.row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="scope">
            <el-button type="primary" size="small" @click="showEditDialog(scope.row)">
              编辑
            </el-button>
            <el-button type="danger" size="small" @click="deleteAnnouncement(scope.row.id)">
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <el-pagination
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.pageSize"
        :total="pagination.total"
        :page-sizes="[10, 20, 50, 100]"
        layout="total, sizes, prev, pager, next, jumper"
        style="margin-top: 20px; justify-content: flex-end;"
        @size-change="handleSizeChange"
        @current-change="handlePageChange"
      />
    </el-card>

    <!-- 创建/编辑公告对话框 -->
    <el-dialog
      v-model="editDialogVisible"
      :title="editForm.id ? '编辑公告' : '创建公告'"
      width="800px"
    >
      <el-form :model="editForm" :rules="rules" ref="editFormRef" label-width="100px">
        <el-form-item label="标题" prop="title">
          <el-input v-model="editForm.title" placeholder="请输入公告标题" maxlength="200" show-word-limit />
        </el-form-item>
        <el-form-item label="内容" prop="content">
          <el-input
            v-model="editForm.content"
            type="textarea"
            :rows="10"
            placeholder="请输入公告内容"
          />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-radio-group v-model="editForm.status">
            <el-radio label="draft">草稿</el-radio>
            <el-radio label="published">已发布</el-radio>
            <el-radio label="archived">已归档</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="优先级">
          <el-input-number
            v-model="editForm.priority"
            :min="0"
            :max="100"
            placeholder="数字越大优先级越高"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitting">
          确定
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import api from '../../api'
import { formatDateTime } from '../../utils/date'

interface Announcement {
  id: number
  title: string
  content: string
  status: 'draft' | 'published' | 'archived'
  priority: number
  created_by: number
  creator?: {
    username: string
  }
  published_at?: string
  created_at: string
  updated_at: string
}

interface PaginationResponse {
  total: number
  page: number
  page_size: number
  data: Announcement[]
}

const announcements = ref<Announcement[]>([])
const loading = ref(false)
const editDialogVisible = ref(false)
const submitting = ref(false)
const statusFilter = ref('')
const editFormRef = ref<FormInstance>()

const pagination = ref({
  page: 1,
  pageSize: 20,
  total: 0,
})

const editForm = ref({
  id: 0,
  title: '',
  content: '',
  status: 'draft' as 'draft' | 'published' | 'archived',
  priority: 0,
})

const rules = {
  title: [{ required: true, message: '请输入公告标题', trigger: 'blur' }],
  content: [{ required: true, message: '请输入公告内容', trigger: 'blur' }],
  status: [{ required: true, message: '请选择公告状态', trigger: 'change' }],
}

onMounted(() => {
  fetchAnnouncements()
})

const fetchAnnouncements = async () => {
  loading.value = true
  try {
    const params: any = {
      page: pagination.value.page,
      page_size: pagination.value.pageSize,
    }
    if (statusFilter.value) {
      params.status = statusFilter.value
    }

    const response = await api.get('/admin/announcements', { params })
    const data = response.data as PaginationResponse
    announcements.value = data.data
    pagination.value.total = data.total
  } catch (error: any) {
    console.error('Failed to fetch announcements:', error)
    ElMessage.error('获取公告列表失败')
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  pagination.value.page = 1
  fetchAnnouncements()
}

const handleReset = () => {
  statusFilter.value = ''
  pagination.value.page = 1
  fetchAnnouncements()
}

const handlePageChange = () => {
  fetchAnnouncements()
}

const handleSizeChange = () => {
  pagination.value.page = 1
  fetchAnnouncements()
}

const showCreateDialog = () => {
  editForm.value = {
    id: 0,
    title: '',
    content: '',
    status: 'draft',
    priority: 0,
  }
  editDialogVisible.value = true
}

const showEditDialog = (announcement: Announcement) => {
  editForm.value = {
    id: announcement.id,
    title: announcement.title,
    content: announcement.content,
    status: announcement.status,
    priority: announcement.priority,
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
        await api.put(`/admin/announcements/${editForm.value.id}`, {
          title: editForm.value.title,
          content: editForm.value.content,
          status: editForm.value.status,
          priority: editForm.value.priority,
        })
        ElMessage.success('公告更新成功')
      } else {
        // 创建
        await api.post('/admin/announcements', {
          title: editForm.value.title,
          content: editForm.value.content,
          status: editForm.value.status,
          priority: editForm.value.priority,
        })
        ElMessage.success('公告创建成功')
      }
      editDialogVisible.value = false
      fetchAnnouncements()
    } catch (error: any) {
      console.error('Failed to save announcement:', error)
      ElMessage.error(error.response?.data?.error || '保存失败')
    } finally {
      submitting.value = false
    }
  })
}

const deleteAnnouncement = async (id: number) => {
  try {
    await ElMessageBox.confirm('确定要删除这条公告吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    })

    await api.delete(`/admin/announcements/${id}`)
    ElMessage.success('删除成功')
    fetchAnnouncements()
  } catch (error: any) {
    if (error !== 'cancel') {
      console.error('Failed to delete announcement:', error)
      ElMessage.error('删除失败')
    }
  }
}
</script>

<style scoped>
.announcements-page {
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
  display: flex;
  align-items: center;
  margin-bottom: 20px;
}
</style>

