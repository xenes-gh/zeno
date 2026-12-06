<script setup lang="ts">
import { computed } from 'vue'
import { useSessionStore } from '@/features/auth/sessionStore'
import { useWorkspaceStore } from '@/features/workspace/workspaceStore'

const store = useWorkspaceStore()
const session = useSessionStore()

const today = new Date()
const weekdayLabel = capitalize(today.toLocaleDateString('ru-RU', { weekday: 'long' }))
const dateLabel = today.toLocaleDateString('ru-RU', { day: 'numeric', month: 'long' })
const todayLabel = `${weekdayLabel}, ${dateLabel}`

const workspaceName = computed(() => store.workspace?.name ?? 'Пространство')
const workspaceDescription = computed(() => store.workspace?.description ?? '')

function capitalize(text: string): string {
  if (text === '') return text

  return text.charAt(0).toUpperCase() + text.slice(1)
}

async function logout(): Promise<void> {
  await session.logout()
}
</script>

<template>
  <header class="toolbar">
    <div class="toolbar-title">
      <h1>{{ workspaceName }}</h1>
      <p v-if="workspaceDescription !== ''">{{ workspaceDescription }}</p>
    </div>

    <div class="toolbar-meta">
      <span class="toolbar-date">{{ todayLabel }}</span>
      <span class="toolbar-pill">{{ store.openTasksCount }} задач в работе</span>

      <span v-if="store.syncError !== null" class="toolbar-sync-error" :title="store.syncError">
        не сохранено
      </span>

      <div class="toolbar-account">
        <span class="toolbar-account-name">{{ session.user?.name }}</span>
        <button class="toolbar-logout" type="button" @click="logout">Выйти</button>
      </div>
    </div>
  </header>
</template>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 16px 22px;
}

.toolbar-title h1 {
  font-size: 20px;
  font-weight: 750;
  letter-spacing: -0.01em;
}

.toolbar-title p {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--text-muted);
}

.toolbar-meta {
  display: flex;
  align-items: center;
  gap: 10px;
}

.toolbar-date {
  font-size: 12px;
  color: var(--text-muted);
}

.toolbar-pill {
  padding: 8px 12px;
  border-radius: 999px;
  background: var(--accent-soft);
  color: var(--accent-ink);
  font-size: 12px;
  font-weight: 700;
}

.toolbar-sync-error {
  padding: 6px 10px;
  border-radius: 999px;
  background: #fee2e2;
  color: #b91c1c;
  font-size: 11px;
  font-weight: 700;
}

.toolbar-account {
  display: flex;
  align-items: center;
  gap: 8px;
  padding-left: 6px;
  border-left: 1px solid var(--line-soft);
}

.toolbar-account-name {
  font-size: 12px;
  font-weight: 600;
  color: var(--text-muted);
}

.toolbar-logout {
  min-height: 30px;
  padding: 0 10px;
  border: 1px solid var(--line-soft);
  border-radius: 9px;
  background: var(--surface-2);
  color: var(--text-muted);
  font-size: 12px;
  font-weight: 600;
}

.toolbar-logout:hover {
  border-color: var(--workspace-accent);
  color: var(--accent-ink);
}
</style>
