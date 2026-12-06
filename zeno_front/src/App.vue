<script setup lang="ts">
import { onMounted, watch } from 'vue'
import AuthView from '@/features/auth/AuthView.vue'
import { useSessionStore } from '@/features/auth/sessionStore'
import WorkspaceView from '@/features/workspace/WorkspaceView.vue'
import { useWorkspaceStore } from '@/features/workspace/workspaceStore'

const session = useSessionStore()
const workspace = useWorkspaceStore()

onMounted(async () => {
  await session.refresh()

  if (session.user !== null) {
    await workspace.loadWorkspace()
  }
})

// После входа и выхода состояние пространства перезагружается:
// у нового пользователя свои данные, а у гостя их быть не должно.
watch(
  () => session.user,
  async (user) => {
    if (user === null) {
      workspace.clear()
      return
    }

    await workspace.loadWorkspace()
  },
)
</script>

<template>
  <div v-if="session.isChecking" class="app-boot">Загрузка…</div>
  <AuthView v-else-if="session.user === null" />
  <WorkspaceView v-else />
</template>

<style scoped>
.app-boot {
  display: grid;
  place-items: center;
  height: 100%;
  color: var(--text-muted);
  font-size: 14px;
}
</style>
