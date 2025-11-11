<template>
  <div class="wallet-page">
    <el-row :gutter="20">
      <el-col :span="12">
        <el-card>
          <template #header>
            <h3>钱包信息</h3>
          </template>
          <div class="wallet-info">
            <div class="info-item">
              <span class="label">当前积分：</span>
              <span class="value">{{ wallet?.balance || 0 }} 分</span>
            </div>
            <div class="info-item">
              <span class="label">可提现金额：</span>
              <span class="value">¥{{ ((wallet?.balance || 0) * 0.01).toFixed(2) }}</span>
            </div>
            <div class="info-item">
              <span class="label">累计收益：</span>
              <span class="value">¥{{ (wallet?.total_earn || 0).toFixed(2) }}</span>
            </div>
            <div class="info-item">
              <span class="label">兑换比例：</span>
              <span class="value">10 积分 = ¥0.1 (100积分 = ¥1)</span>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="12">
        <el-card>
          <template #header>
            <h3>支付信息设置</h3>
          </template>
          <el-form :model="paymentForm" label-width="120px">
            <el-form-item label="真实姓名">
              <el-input v-model="paymentForm.real_name" placeholder="请输入真实姓名" />
            </el-form-item>
            <el-form-item label="支付宝账号">
              <el-input v-model="paymentForm.alipay_account" placeholder="请输入支付宝账号" />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="updatePaymentInfo">保存支付信息</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-col>
    </el-row>

    <el-card style="margin-top: 20px">
      <template #header>
        <h3>积分说明</h3>
      </template>
      <ul class="points-rules">
        <li>上传视频并审核通过：获得 10 积分</li>
        <li>10 积分 = ¥0.1</li>
        <li>100 积分 = ¥1</li>
        <li>积分可用于提现</li>
      </ul>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import api from '../api'

interface Wallet {
  balance: number
  total_earn: number
  real_name?: string
  alipay_account?: string
  alipay_qr_code?: string
  wechat_account?: string
  wechat_qr_code?: string
}

const wallet = ref<Wallet | null>(null)
const paymentForm = ref({
  real_name: '',
  alipay_account: '',
})

onMounted(() => {
  fetchWallet()
})

const fetchWallet = async () => {
  try {
    const response = await api.get('/wallet')
    wallet.value = response.data
    // 填充支付信息表单
    paymentForm.value = {
      real_name: response.data.real_name || '',
      alipay_account: response.data.alipay_account || '',
    }
  } catch (error) {
    console.error('Failed to fetch wallet:', error)
  }
}


const updatePaymentInfo = async () => {
  try {
    await api.put('/wallet/payment-info', paymentForm.value)
    ElMessage.success('支付信息更新成功')
    await fetchWallet()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error || '更新失败')
  }
}
</script>

<style scoped>
.wallet-page {
  padding: 20px;
}

.wallet-info {
  padding: 20px;
}

.info-item {
  margin-bottom: 15px;
  font-size: 16px;
}

.label {
  color: #909399;
}

.value {
  color: #409eff;
  font-weight: bold;
  margin-left: 10px;
}

.points-rules {
  padding-left: 20px;
}

.points-rules li {
  margin-bottom: 10px;
  color: #606266;
}
</style>

