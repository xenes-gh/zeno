import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { api } from '@/api/client'
import type { AccountUser } from '@/api/workspace'

/**
 * Состояние входа.
 *
 * Токен в JavaScript не хранится вообще: сервер выдаёт httpOnly-cookie,
 * браузер отправляет её сам. Поэтому здесь только «кто вошёл» и «проверяем».
 */
export const useSessionStore = defineStore('session', () => {
  const user = ref<AccountUser | null>(null)
  const isChecking = ref(true)

  const isAuthenticated = computed(() => user.value !== null)

  async function refresh(): Promise<void> {
    try {
      user.value = await api.get<AccountUser>('/auth/me')
    } catch {
      user.value = null
    } finally {
      isChecking.value = false
    }
  }

  async function login(email: string, password: string): Promise<void> {
    user.value = await api.post<AccountUser>('/auth/login', { email, password })
  }

  async function register(name: string, email: string, password: string): Promise<void> {
    user.value = await api.post<AccountUser>('/auth/register', { name, email, password })
  }

  async function logout(): Promise<void> {
    await api.post<void>('/auth/logout')
    user.value = null
  }

  return { user, isChecking, isAuthenticated, refresh, login, register, logout }
})
