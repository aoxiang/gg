<template>
  <el-container>
    <el-header class="header-container">
      <el-menu
        mode="horizontal"
        :default-active="activeIndex"
        router
        class="header-menu"
      >
        <el-menu-item index="/dashboard">首页</el-menu-item>
        <el-menu-item index="/my-taobao-accounts">上传视频</el-menu-item>
        <el-menu-item index="/videos">我的视频</el-menu-item>
        <el-menu-item index="/wallet">钱包</el-menu-item>
        <el-menu-item index="/points-records">积分明细</el-menu-item>
        <el-menu-item index="/withdrawals">提现</el-menu-item>
        <el-menu-item index="/announcements">公告</el-menu-item>
      </el-menu>
      <div class="user-info-right">
        <el-dropdown trigger="click" @command="handleCommand">
          <span class="user-info">
            <el-avatar 
              :size="32" 
              :src="getAvatarUrl(userStore.user?.avatar) || 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png'"
              style="margin-right: 8px;"
            />
            <span class="username">{{ userStore.user?.username }}</span>
            <el-icon class="dropdown-icon"><ArrowDown /></el-icon>
          </span>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="profile">
                <el-icon><User /></el-icon>
                用户设置
              </el-dropdown-item>
              <el-dropdown-item divided command="logout">
                <el-icon><SwitchButton /></el-icon>
                退出登录
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
    </el-header>
    <el-main>
      <router-view />
    </el-main>
  </el-container>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useUserStore } from '../store/user'
import { ArrowDown, User, SwitchButton } from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const activeIndex = computed(() => route.path)

const getAvatarUrl = (url?: string) => {
  if (!url) return ''
  // 如果是相对路径，添加API基础URL
  if (url.startsWith('/uploads/')) {
    return `/api${url}`
  }
  return url
}

const handleCommand = (command: string) => {
  if (command === 'profile') {
    router.push('/profile')
  } else if (command === 'logout') {
    handleLogout()
  }
}

const handleLogout = () => {
  userStore.logout()
  router.push('/login')
}
</script>

<style scoped>
.header-container {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0;
  background-color: #fff;
  border-bottom: 1px solid #e6e6e6;
}

.header-menu {
  flex: 1;
  border-bottom: none;
}

.user-info-right {
  display: flex;
  align-items: center;
  padding-right: 20px;
  height: 100%;
}

.user-info {
  display: flex;
  align-items: center;
  cursor: pointer;
  padding: 8px 12px;
  border-radius: 4px;
  transition: background-color 0.3s;
}

.user-info:hover {
  background-color: #f5f7fa;
}

.username {
  margin-right: 8px;
  color: #303133;
  font-size: 14px;
}

.dropdown-icon {
  color: #909399;
  font-size: 12px;
  transition: transform 0.3s;
}

.user-info:hover .dropdown-icon {
  color: #409eff;
}
</style>

