import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { User } from '@/types'
import { userApi } from '@/api/user'

export const useUserStore = defineStore('user', () => {
  const token = ref<string | null>(localStorage.getItem('token'))
  const user = ref<User | null>(null)

  const isLoggedIn = computed(() => !!token.value)
  const isAdmin = computed(() => user.value?.is_admin ?? false)
  const isGroupAdmin = computed(() => user.value?.is_group_admin ?? false)

  async function login(username: string, password: string) {
    const response = await userApi.login({ username, password })
    // response 现在是解包后的数据，包含 token 和 user 属性
    token.value = response.token
    user.value = response.user
    localStorage.setItem('token', response.token)
  }

  async function fetchUser() {
    if (!token.value) return
    try {
      const userData = await userApi.getCurrentUser()
      user.value = userData
    } catch {
      logout()
    }
  }

  function logout() {
    token.value = null
    user.value = null
    localStorage.removeItem('token')
  }

  return {
    token,
    user,
    isLoggedIn,
    isAdmin,
    isGroupAdmin,
    login,
    fetchUser,
    logout,
  }
})