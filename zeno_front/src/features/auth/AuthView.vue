<script setup lang="ts">
import { ref } from 'vue'
import { ApiError } from '@/api/client'
import { useSessionStore } from '@/features/auth/sessionStore'

const session = useSessionStore()

const mode = ref<'login' | 'register'>('login')
const name = ref('')
const email = ref('')
const password = ref('')
const errorMessage = ref('')
const isSubmitting = ref(false)

const MIN_PASSWORD_LENGTH = 8

function switchMode(next: 'login' | 'register'): void {
  mode.value = next
  errorMessage.value = ''
}

async function submit(): Promise<void> {
  errorMessage.value = ''

  if (mode.value === 'register' && password.value.length < MIN_PASSWORD_LENGTH) {
    errorMessage.value = 'Пароль должен быть не короче восьми символов'
    return
  }

  isSubmitting.value = true
  try {
    if (mode.value === 'login') {
      await session.login(email.value.trim(), password.value)
    } else {
      await session.register(name.value.trim(), email.value.trim(), password.value)
    }
  } catch (error) {
    errorMessage.value = error instanceof ApiError ? error.message : 'Сервер недоступен'
  } finally {
    isSubmitting.value = false
  }
}
</script>

<template>
  <main class="auth-page">
    <section class="auth-card">
      <div class="auth-brand">
        <span class="auth-mark" />
        <div>
          <strong>Zeno</strong>
          <span>life planner</span>
        </div>
      </div>

      <div class="auth-tabs">
        <button
          type="button"
          class="auth-tab"
          :class="{ active: mode === 'login' }"
          @click="switchMode('login')"
        >
          Вход
        </button>
        <button
          type="button"
          class="auth-tab"
          :class="{ active: mode === 'register' }"
          @click="switchMode('register')"
        >
          Регистрация
        </button>
      </div>

      <form class="auth-form" @submit.prevent="submit">
        <label v-if="mode === 'register'" class="auth-field">
          <span>Имя</span>
          <input v-model="name" type="text" autocomplete="name" placeholder="Как к тебе обращаться" />
        </label>

        <label class="auth-field">
          <span>Почта</span>
          <input v-model="email" type="email" autocomplete="email" placeholder="you@example.com" />
        </label>

        <label class="auth-field">
          <span>Пароль</span>
          <input
            v-model="password"
            type="password"
            :autocomplete="mode === 'login' ? 'current-password' : 'new-password'"
            placeholder="Не короче 8 символов"
          />
        </label>

        <p v-if="errorMessage" class="auth-error">{{ errorMessage }}</p>

        <button class="auth-submit" type="submit" :disabled="isSubmitting">
          {{ isSubmitting ? 'Секунду…' : mode === 'login' ? 'Войти' : 'Создать аккаунт' }}
        </button>
      </form>

      <p class="auth-hint">
        Задачи, списки и раскладка канваса хранятся в PostgreSQL на сервере.
        Пароль защищён Argon2id, вход — httpOnly-cookie.
      </p>
    </section>
  </main>
</template>

<style scoped>
.auth-page {
  display: grid;
  place-items: center;
  height: 100%;
  padding: 24px;
}

.auth-card {
  display: flex;
  flex-direction: column;
  gap: 18px;
  width: min(420px, 100%);
  padding: 26px;
  border: 1px solid var(--line-soft);
  border-radius: var(--radius-lg);
  background: var(--surface-1);
  box-shadow: var(--shadow-panel);
}

.auth-brand {
  display: flex;
  align-items: center;
  gap: 10px;
}

.auth-mark {
  width: 30px;
  height: 30px;
  border-radius: 10px;
  background: linear-gradient(135deg, #3d8cff, #7c5cff);
}

.auth-brand strong {
  display: block;
  font-size: 15px;
}

.auth-brand span {
  font-size: 11px;
  color: var(--text-muted);
}

.auth-tabs {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 6px;
  padding: 4px;
  border-radius: 12px;
  background: var(--surface-3);
}

.auth-tab {
  min-height: 34px;
  border: none;
  border-radius: 9px;
  background: transparent;
  color: var(--text-muted);
  font-size: 13px;
  font-weight: 700;
}

.auth-tab.active {
  background: #fff;
  color: var(--text-strong);
  box-shadow: 0 2px 8px rgba(15, 23, 42, 0.08);
}

.auth-form {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.auth-field {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.auth-field span {
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: var(--text-kicker);
}

.auth-field input {
  min-height: 42px;
  padding: 0 12px;
  border: 1px solid var(--line-soft);
  border-radius: 12px;
  background: var(--surface-2);
  font-size: 14px;
}

.auth-field input:focus {
  outline: none;
  border-color: #3d8cff;
  box-shadow: 0 0 0 4px rgba(61, 140, 255, 0.12);
  background: #fff;
}

.auth-error {
  margin: 0;
  padding: 8px 10px;
  border-radius: 10px;
  background: #fee2e2;
  color: #b91c1c;
  font-size: 12px;
}

.auth-submit {
  min-height: 44px;
  border: none;
  border-radius: 12px;
  background: #3d8cff;
  color: #fff;
  font-size: 14px;
  font-weight: 700;
}

.auth-submit:disabled {
  opacity: 0.6;
  cursor: default;
}

.auth-hint {
  margin: 0;
  font-size: 11px;
  line-height: 1.55;
  color: var(--text-muted);
}
</style>
