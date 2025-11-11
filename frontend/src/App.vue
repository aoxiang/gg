<template>
  <div id="app">
    <router-view />
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore } from './store/user'

const router = useRouter()
const userStore = useUserStore()

onMounted(async () => {
  const token = localStorage.getItem('token')
  const currentPath = router.currentRoute.value.path
  
  // 如果是登录/注册页面，不要尝试获取用户信息
  const isAuthPage = currentPath === '/login' || currentPath === '/register' || currentPath === '/admin/login'
  
  if (token && !userStore.user && !isAuthPage) {
    await userStore.fetchProfile()
  }
})
</script>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

#app {
  height: 100vh;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
}
</style>

