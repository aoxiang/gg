import { createRouter, createWebHistory } from 'vue-router'
import { useUserStore } from '../store/user'
import AdminLayout from '../layouts/AdminLayout.vue'
import UserLayout from '../layouts/UserLayout.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    // 默认重定向
    {
      path: '/',
      redirect: (to) => {
        const token = localStorage.getItem('token')
        if (!token) return '/login'
        
        const userStore = useUserStore()
        const user = userStore.user
        
        // 根据角色重定向到不同页面
        if (user && (user.role === 'admin' || user.role === 'super_admin')) {
          return '/admin/dashboard'
        }
        return '/dashboard'
      },
    },
    
    // 普通用户登录和注册
    {
      path: '/login',
      name: 'Login',
      component: () => import('../views/Login.vue'),
      meta: { requiresAuth: false, layout: 'none' },
    },
    {
      path: '/register',
      name: 'Register',
      component: () => import('../views/Register.vue'),
      meta: { requiresAuth: false, layout: 'none' },
    },

    // 管理员登录
    {
      path: '/admin/login',
      name: 'AdminLogin',
      component: () => import('../views/admin/AdminLogin.vue'),
      meta: { requiresAuth: false, layout: 'none' },
    },

    // 普通用户路由（使用UserLayout）
    {
      path: '/',
      component: UserLayout,
      meta: { requiresAuth: true, requiresUser: true },
      children: [
        {
          path: 'dashboard',
          name: 'Dashboard',
          component: () => import('../views/Dashboard.vue'),
        },
        {
          path: 'my-taobao-accounts',
          name: 'MyTaobaoAccounts',
          component: () => import('../views/MyTaobaoAccounts.vue'),
        },
        {
          path: 'videos',
          name: 'Videos',
          component: () => import('../views/Videos.vue'),
        },
        {
          path: 'wallet',
          name: 'Wallet',
          component: () => import('../views/Wallet.vue'),
        },
        {
          path: 'points-records',
          name: 'PointsRecords',
          component: () => import('../views/PointsRecords.vue'),
        },
        {
          path: 'withdrawals',
          name: 'Withdrawals',
          component: () => import('../views/Withdrawals.vue'),
        },
        {
          path: 'profile',
          name: 'Profile',
          component: () => import('../views/Profile.vue'),
        },
        {
          path: 'announcements',
          name: 'Announcements',
          component: () => import('../views/Announcements.vue'),
        },
      ],
    },

    // 管理员路由（使用AdminLayout）
    {
      path: '/admin',
      component: AdminLayout,
      meta: { requiresAuth: true, requiresAdmin: true },
      children: [
        {
          path: 'dashboard',
          name: 'AdminDashboard',
          component: () => import('../views/admin/AdminDashboard.vue'),
        },
        {
          path: 'videos',
          name: 'AdminVideos',
          component: () => import('../views/Admin.vue'),
        },
        {
          path: 'withdrawals',
          name: 'AdminWithdrawals',
          component: () => import('../views/Admin.vue'),
        },
        {
          path: 'users',
          name: 'AdminUsers',
          component: () => import('../views/admin/Users.vue'),
        },
        {
          path: 'levels',
          name: 'AdminLevels',
          component: () => import('../views/admin/Levels.vue'),
        },
        {
          path: 'announcements',
          name: 'AdminAnnouncements',
          component: () => import('../views/admin/Announcements.vue'),
        },
        {
          path: 'taobao-accounts',
          name: 'AdminTaobaoAccounts',
          component: () => import('../views/admin/TaobaoAccounts.vue'),
        },
        {
          path: 'wallet',
          name: 'AdminWallet',
          component: () => import('../views/admin/AdminWallet.vue'),
        },
        {
          path: 'waiting-payment',
          name: 'WaitingPayment',
          component: () => import('../views/admin/WaitingPayment.vue'),
        },
      ],
    },
  ],
})

router.beforeEach(async (to, from, next) => {
  const userStore = useUserStore()
  const token = localStorage.getItem('token')

  // 如果需要登录但没有token
  if (to.meta.requiresAuth && !token) {
    // 管理员路由跳转到管理员登录
    if (to.path.startsWith('/admin')) {
      return next('/admin/login')
    }
    return next('/login')
  }

  // 已登录的用户访问登录页，根据角色重定向
  if ((to.path === '/login' || to.path === '/register' || to.path === '/admin/login') && token) {
    // 确保用户信息已加载
    if (!userStore.user) {
      await userStore.fetchProfile()
    }
    
    const user = userStore.user
    if (user && (user.role === 'super_admin' || user.role === 'admin')) {
      return next('/admin/dashboard')
    }
    return next('/dashboard')
  }

  // 检查管理员权限
  if (to.meta.requiresAdmin) {
    if (!userStore.user) {
      await userStore.fetchProfile()
    }
    
    const user = userStore.user
    if (user && (user.role === 'super_admin' || user.role === 'admin')) {
      return next()
    }
    // 不是管理员，跳转到普通用户首页
    return next('/dashboard')
  }

  // 检查普通用户权限（防止管理员访问普通用户页面）
  if (to.meta.requiresUser) {
    if (!userStore.user) {
      await userStore.fetchProfile()
    }
    
    const user = userStore.user
    if (user && user.role === 'user') {
      return next()
    }
    // 是管理员，跳转到管理员首页
    if (user && (user.role === 'super_admin' || user.role === 'admin')) {
      return next('/admin/dashboard')
    }
  }

  next()
})

export default router

