<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import { useWorkspaceStore } from '@/features/workspace/workspaceStore'
import WidgetLibrary from '@/features/workspace/components/WidgetLibrary.vue'
import WorkspaceCanvas from '@/features/workspace/components/WorkspaceCanvas.vue'
import WorkspaceToolbar from '@/features/workspace/components/WorkspaceToolbar.vue'

const store = useWorkspaceStore()

const DEFAULT_ACCENT = '#3d8cff'

/**
 * Канвас сохраняется с задержкой после последнего движения мышью.
 * Закрытие вкладки не должно съедать последние правки.
 */
function handleBeforeUnload(event: BeforeUnloadEvent): void {
  if (store.syncError === null) return

  event.preventDefault()
  event.returnValue = ''
}

onMounted(() => {
  window.addEventListener('beforeunload', handleBeforeUnload)
})

onUnmounted(() => {
  window.removeEventListener('beforeunload', handleBeforeUnload)
})
</script>

<template>
  <div
    class="workspace-shell"
    :style="{ '--workspace-accent': store.workspace?.accentColor ?? DEFAULT_ACCENT }"
  >
    <WidgetLibrary />

    <section class="workspace-main">
      <WorkspaceToolbar />
      <WorkspaceCanvas />
    </section>
  </div>
</template>

<style scoped>
.workspace-shell {
  display: flex;
  height: 100%;
  min-height: 0;
}

.workspace-main {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
  min-height: 0;
}
</style>
