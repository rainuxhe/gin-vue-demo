import { createRouter, createWebHistory } from 'vue-router'
import { useUserStore } from '@/stores/user'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/login',
      name: 'Login',
      component: () => import('@/views/Login.vue'),
      meta: { requiresAuth: false },
    },
    {
      path: '/',
      component: () => import('@/layouts/MainLayout.vue'),
      meta: { requiresAuth: true },
      children: [
        {
          path: '',
          name: 'Dashboard',
          component: () => import('@/views/Dashboard.vue'),
        },
        {
          path: 'links',
          name: 'ShortLinks',
          component: () => import('@/views/ShortLinks.vue'),
        },
        {
          path: 'stats',
          name: 'Stats',
          component: () => import('@/views/Stats.vue'),
        },
        {
          path: 'profile',
          name: 'Profile',
          component: () => import('@/views/Profile.vue'),
        },
        {
          path: 'admin',
          name: 'Admin',
          component: () => import('@/views/admin/Index.vue'),
          meta: { requiresAdmin: true },
          children: [
            {
              path: 'users',
              name: 'AdminUsers',
              component: () => import('@/views/admin/Users.vue'),
            },
            {
              path: 'groups',
              name: 'AdminGroups',
              component: () => import('@/views/admin/Groups.vue'),
            },
            {
              path: 'domains',
              name: 'AdminDomains',
              component: () => import('@/views/admin/Domains.vue'),
            },
          ],
        },
        {
          path: 'group-admin',
          name: 'GroupAdmin',
          component: () => import('@/views/group-admin/Index.vue'),
          meta: { requiresGroupAdmin: true },
          children: [
            {
              path: 'users',
              name: 'GroupAdminUsers',
              component: () => import('@/views/group-admin/Users.vue'),
            },
            {
              path: 'links',
              name: 'GroupAdminLinks',
              component: () => import('@/views/group-admin/Links.vue'),
            },
          ],
        },
      ],
    },
  ],
})

router.beforeEach(async (to, _from, next) => {
  const userStore = useUserStore()

  if (to.meta.requiresAuth !== false && !userStore.isLoggedIn) {
    next({ name: 'Login', query: { redirect: to.fullPath } })
    return
  }

  if (to.meta.requiresAdmin && !userStore.isAdmin) {
    next({ name: 'Dashboard' })
    return
  }

  if (to.meta.requiresGroupAdmin && !userStore.isGroupAdmin) {
    next({ name: 'Dashboard' })
    return
  }

  next()
})

export default router