<template>
  <div class="levels-page">
    <el-card>
      <template #header>
        <div class="header-actions">
          <h3>层级管理</h3>
          <el-button
            v-if="userStore.isSuperAdmin"
            type="primary"
            @click="showCreateDialog"
          >
            创建层级
          </el-button>
        </div>
      </template>

      <el-table :data="levels" v-loading="loading">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="level" label="等级" width="100" />
        <el-table-column prop="name" label="名称" />
        <el-table-column prop="approval_points" label="审核通过积分" />
        <el-table-column prop="description" label="描述" />
        <el-table-column label="操作" width="200">
          <template #default="scope">
            <el-button
              v-if="userStore.isSuperAdmin"
              type="primary"
              size="small"
              @click="showEditDialog(scope.row)"
            >
              编辑
            </el-button>
            <el-button
              v-if="userStore.isSuperAdmin"
              type="danger"
              size="small"
              @click="deleteLevel(scope.row.id)"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 创建/编辑层级对话框 -->
    <el-dialog
      v-model="dialogVisible"
      :title="isEdit ? '编辑层级' : '创建层级'"
      width="500px"
    >
      <el-form :model="form" label-width="120px">
        <el-form-item label="等级" required>
          <el-input-number
            v-model="form.level"
            :min="1"
            placeholder="请输入等级数字"
          />
        </el-form-item>
        <el-form-item label="名称" required>
          <el-input v-model="form.name" placeholder="请输入层级名称" />
        </el-form-item>
        <el-form-item label="审核通过积分" required>
          <el-input-number
            v-model="form.approval_points"
            :min="0"
            placeholder="视频审核通过获得的积分"
          />
        </el-form-item>
        <el-form-item label="描述">
          <el-input
            v-model="form.description"
            type="textarea"
            :rows="3"
            placeholder="请输入层级描述"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitForm">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useUserStore } from '../../store/user'
import api from '../../api'

const userStore = useUserStore()

interface Level {
  id: number
  name: string
  level: number
  upload_points: number
  approval_points: number
  description: string
}

const levels = ref<Level[]>([])
const loading = ref(false)
const dialogVisible = ref(false)
const isEdit = ref(false)
const form = ref({
  id: 0,
  name: '',
  level: 1,
  upload_points: 0, // 不再使用，但保留字段以兼容后端
  approval_points: 1,
  description: '',
})

onMounted(() => {
  fetchLevels()
})

const fetchLevels = async () => {
  loading.value = true
  try {
    const response = await api.get('/admin/levels')
    levels.value = response.data || []
  } catch (error) {
    ElMessage.error('获取层级列表失败')
  } finally {
    loading.value = false
  }
}

const showCreateDialog = () => {
  isEdit.value = false
  form.value = {
    id: 0,
    name: '',
    level: 1,
    upload_points: 0, // 不再使用，但保留字段以兼容后端
    approval_points: 1,
    description: '',
  }
  dialogVisible.value = true
}

const showEditDialog = (level: Level) => {
  isEdit.value = true
  form.value = {
    id: level.id,
    name: level.name,
    level: level.level,
    upload_points: level.upload_points,
    approval_points: level.approval_points,
    description: level.description,
  }
  dialogVisible.value = true
}

const submitForm = async () => {
  if (!form.value.name) {
    ElMessage.warning('请输入层级名称')
    return
  }

  try {
    if (isEdit.value) {
      await api.put(`/admin/levels/${form.value.id}`, form.value)
      ElMessage.success('层级更新成功')
    } else {
      await api.post('/admin/levels', form.value)
      ElMessage.success('层级创建成功')
    }
    dialogVisible.value = false
    fetchLevels()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error || '操作失败')
  }
}

const deleteLevel = async (id: number) => {
  try {
    await ElMessageBox.confirm('确定要删除此层级吗？', '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    })

    await api.delete(`/admin/levels/${id}`)
    ElMessage.success('层级删除成功')
    fetchLevels()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.response?.data?.error || '删除失败')
    }
  }
}
</script>

<style scoped>
.levels-page {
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
</style>

