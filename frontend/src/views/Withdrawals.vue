<template>
  <div class="withdrawals-page">
    <el-card>
      <template #header>
        <div class="header-actions">
          <h3>提现管理</h3>
          <el-button type="primary" @click="showWithdrawalDialog = true">
            <el-icon><Money /></el-icon>
            申请提现
          </el-button>
        </div>
      </template>

      <el-table :data="withdrawals" style="width: 100%" v-loading="loading">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="points" label="积分" />
        <el-table-column prop="amount" label="金额">
          <template #default="scope">
            ¥{{ scope.row.amount.toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态">
          <template #default="scope">
            <div>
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
              <div v-if="scope.row.status === 'rejected' && scope.row.reject_reason" style="margin-top: 8px; color: #f56c6c; font-size: 12px;">
                <el-icon><Warning /></el-icon>
                拒绝理由：{{ scope.row.reject_reason }}
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="申请时间">
          <template #default="scope">
            {{ formatDateTime(scope.row.created_at) }}
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- Withdrawal Dialog -->
    <el-dialog v-model="showWithdrawalDialog" title="申请提现" width="600px">
      <el-form :model="withdrawalForm" label-width="120px">
        <el-form-item label="当前积分">
          <span>{{ wallet?.balance || 0 }} 积分</span>
        </el-form-item>
        <el-form-item label="可提现金额">
          <span>¥{{ ((wallet?.balance || 0) * 0.01).toFixed(2) }}</span>
          <el-alert
            v-if="((wallet?.balance || 0) * 0.01) < 30"
            type="warning"
            :closable="false"
            style="margin-top: 10px;"
          >
            <template #title>
              <span>最低提现金额为¥30（3000积分），当前可提现金额不足</span>
            </template>
          </el-alert>
        </el-form-item>
        <el-form-item label="提现积分" required>
          <el-input-number
            v-model="withdrawalForm.points"
            :min="1"
            :max="wallet?.balance || 0"
            placeholder="请输入要提现的积分"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="提现金额">
          <span>¥{{ (withdrawalForm.points * 0.01).toFixed(2) }}</span>
          <span style="color: #909399; margin-left: 10px">
            (10积分 = ¥0.1, 100积分 = ¥1)
          </span>
          <el-alert
            v-if="(withdrawalForm.points * 0.01) < 30 && withdrawalForm.points > 0"
            type="error"
            :closable="false"
            style="margin-top: 10px;"
          >
            <template #title>
              <span>最低提现金额为¥30（3000积分），请至少提现3000积分</span>
            </template>
          </el-alert>
        </el-form-item>
        <el-divider />
        <el-form-item label="真实姓名" required>
          <el-input v-model="withdrawalForm.real_name" placeholder="请输入真实姓名" />
        </el-form-item>
        <el-form-item label="支付宝账号" required>
          <el-input
            v-model="withdrawalForm.payment_account"
            placeholder="请输入支付宝账号"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showWithdrawalDialog = false">取消</el-button>
        <el-button
          type="primary"
          @click="handleWithdrawal"
          :loading="submitting"
        >
          提交申请
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Money, Warning } from '@element-plus/icons-vue'
import api from '../api'
import { formatDateTime } from '../utils/date'

interface Wallet {
  balance: number
  total_earn: number
  real_name?: string
  alipay_account?: string
  alipay_qr_code?: string
  wechat_account?: string
  wechat_qr_code?: string
}

interface Withdrawal {
  id: number
  points: number
  amount: number
  status: string
  reject_reason?: string
  created_at: string
}

const withdrawals = ref<Withdrawal[]>([])
const wallet = ref<Wallet | null>(null)
const loading = ref(false)
const showWithdrawalDialog = ref(false)
const submitting = ref(false)

const withdrawalForm = ref({
  points: 0,
  real_name: '',
  payment_method: 'alipay',
  payment_account: '',
})

onMounted(() => {
  fetchWallet()
  fetchWithdrawals()
})

// 监听对话框打开，默认填充全部积分
watch(showWithdrawalDialog, async (newVal) => {
  if (newVal) {
    // 打开对话框时，确保钱包数据是最新的
    if (!wallet.value) {
      await fetchWallet()
    }
    // 确保支付方式为支付宝
    withdrawalForm.value.payment_method = 'alipay'
    // 默认填充全部可用积分（如果满足最低提现金额要求）
    const balance = wallet.value?.balance || 0
    const amount = balance * 0.01
    if (amount >= 30) {
      // 如果可提现金额达到30元，默认填充全部积分
      withdrawalForm.value.points = balance
    } else {
      // 如果不足30元，填充0，让用户知道需要更多积分
      withdrawalForm.value.points = 0
    }
  }
})

const fetchWallet = async () => {
  try {
    const response = await api.get('/wallet')
    wallet.value = response.data
    // 自动填充支付信息
    if (response.data.real_name) {
      withdrawalForm.value.real_name = response.data.real_name
    }
    if (response.data.alipay_account) {
      withdrawalForm.value.payment_account = response.data.alipay_account
    }
  } catch (error) {
    console.error('Failed to fetch wallet:', error)
  }
}

const fetchWithdrawals = async () => {
  loading.value = true
  try {
    const response = await api.get('/withdrawals/my')
    withdrawals.value = response.data
  } catch (error) {
    ElMessage.error('获取提现记录失败')
  } finally {
    loading.value = false
  }
}

const handleWithdrawal = async () => {
  if (!withdrawalForm.value.points || withdrawalForm.value.points < 1) {
    ElMessage.warning('请输入有效的积分数量')
    return
  }

  if (withdrawalForm.value.points > (wallet.value?.balance || 0)) {
    ElMessage.warning('积分不足')
    return
  }

  // 检查最低提现金额（30元 = 3000积分）
  const amount = withdrawalForm.value.points * 0.01
  if (amount < 30) {
    ElMessage.warning('最低提现金额为¥30（3000积分），请至少提现3000积分')
    return
  }

  if (!withdrawalForm.value.real_name) {
    ElMessage.warning('请输入真实姓名')
    return
  }

  if (!withdrawalForm.value.payment_account) {
    ElMessage.warning('请输入支付宝账号')
    return
  }

  submitting.value = true
  try {
    // 确保支付方式为支付宝
    const submitData = {
      ...withdrawalForm.value,
      payment_method: 'alipay',
    }
    await api.post('/withdraw', submitData)
    ElMessage.success('提现申请已提交')
    showWithdrawalDialog.value = false
    withdrawalForm.value.points = 0
    fetchWallet()
    fetchWithdrawals()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error || '提现申请失败')
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.withdrawals-page {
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

