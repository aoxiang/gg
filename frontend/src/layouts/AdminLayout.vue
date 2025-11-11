<template>
  <div class="admin-layout">
    <el-container>
      <el-header>
        <div class="header-content">
          <h2>{{ userStore.isSuperAdmin ? '超级管理员后台' : '管理员后台' }}</h2>
          <div class="header-right">
            <el-tag v-if="adminWallet" type="success" style="margin-right: 10px;">
              积分余额: {{ adminWallet.balance }}
            </el-tag>
            <el-tag :type="userStore.isSuperAdmin ? 'danger' : 'warning'">
              {{ userStore.isSuperAdmin ? '超级管理员' : '管理员' }}
            </el-tag>
            <span class="username">{{ userStore.user?.username }}</span>
            <el-button @click="handleLogout" type="danger" size="small">
              退出登录
            </el-button>
          </div>
        </div>
      </el-header>

      <el-container>
        <el-aside width="200px">
          <el-menu
            :default-active="$route.path"
            router
            background-color="#304156"
            text-color="#bfcbd9"
            active-text-color="#409EFF"
          >
            <el-menu-item index="/admin/dashboard">
              <el-icon><DataAnalysis /></el-icon>
              <span>数据概览</span>
            </el-menu-item>
            
            <el-menu-item index="/admin/videos">
              <el-icon><VideoCamera /></el-icon>
              <span>审核管理</span>
            </el-menu-item>
            
            <el-menu-item index="/admin/users">
              <el-icon><User /></el-icon>
              <span>{{ userStore.isSuperAdmin ? '全部用户' : '用户管理' }}</span>
            </el-menu-item>
            
            <el-menu-item v-if="userStore.isSuperAdmin" index="/admin/levels">
              <el-icon><Trophy /></el-icon>
              <span>层级管理</span>
            </el-menu-item>
            
            <el-menu-item index="/admin/announcements">
              <el-icon><Bell /></el-icon>
              <span>公告管理</span>
            </el-menu-item>
            
            <el-menu-item index="/admin/taobao-accounts">
              <el-icon><ShoppingBag /></el-icon>
              <span>淘宝账号管理</span>
            </el-menu-item>
            
            <el-menu-item index="/admin/wallet">
              <el-icon><Money /></el-icon>
              <span>积分管理</span>
            </el-menu-item>
            
            <el-menu-item v-if="userStore.isSuperAdmin" index="/admin/waiting-payment">
              <el-icon><Money /></el-icon>
              <span>提现管理</span>
            </el-menu-item>
          </el-menu>
        </el-aside>

        <el-main>
          <router-view />
        </el-main>
      </el-container>
    </el-container>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore } from '../store/user'
import { DataAnalysis, VideoCamera, Money, User, Trophy, Bell, ShoppingBag } from '@element-plus/icons-vue'
import api from '../api'

const router = useRouter()
const userStore = useUserStore()

interface Wallet {
  balance: number
  total_earn: number
}

const adminWallet = ref<Wallet | null>(null)

// 确保用户信息已加载
onMounted(async () => {
  if (!userStore.user) {
    try {
      await userStore.fetchProfile()
    } catch (error) {
      console.error('获取用户信息失败:', error)
    }
  }
  await fetchAdminWallet()
})

const fetchAdminWallet = async () => {
  try {
    const response = await api.get('/admin/wallet')
    adminWallet.value = response.data
  } catch (error) {
    console.error('获取管理员钱包失败:', error)
  }
}

const handleLogout = () => {
  userStore.logout()
  router.push('/login')
}
</script>

<style scoped>
.admin-layout {
  height: 100vh;
}

.el-container {
  height: 100%;
}

.el-header {
  background-color: #fff;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  align-items: center;
  padding: 0 20px;
}

.header-content {
  width: 100%;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-content h2 {
  margin: 0;
  color: #303133;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 15px;
}

.username {
  color: #606266;
  font-weight: 500;
}

.el-aside {
  background-color: #304156;
  overflow-x: hidden;
}

.el-main {
  background-color: #f0f2f5;
  padding: 20px;
}
</style>

