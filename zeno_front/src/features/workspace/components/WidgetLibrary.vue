<script setup lang="ts">
import { ref } from 'vue'
import type { WidgetType } from '@/entities/workspace'
import { useWorkspaceStore } from '@/features/workspace/workspaceStore'
import { widgetCatalog } from '@/features/widgets/widgetCatalog'
import WidgetGlyph from '@/features/widgets/WidgetGlyph.vue'

const store = useWorkspaceStore()

const errorMessage = ref('')

async function addWidget(type: WidgetType): Promise<void> {
  errorMessage.value = ''
  try {
    await store.addWidget(type)
  } catch {
    errorMessage.value = 'Не удалось добавить виджет'
  }
}
</script>

<template>
  <aside class="library">
    <div class="library-brand">
      <span class="library-mark" />
      <div>
        <strong>Zeno</strong>
        <span>life planner</span>
      </div>
    </div>

    <p class="library-kicker">Библиотека</p>

    <button
      v-for="entry in widgetCatalog"
      :key="entry.type"
      type="button"
      class="library-item"
      @click="addWidget(entry.type)"
    >
      <span class="library-icon">
        <WidgetGlyph :type="entry.type" />
      </span>
      <span class="library-text">
        <span class="library-title">{{ entry.title }}</span>
        <span class="library-description">{{ entry.description }}</span>
      </span>
      <span class="library-plus">+</span>
    </button>

    <p v-if="errorMessage !== ''" class="library-error">{{ errorMessage }}</p>

    <p class="library-hint">Нажми на виджет — он появится на канвасе справа.</p>
  </aside>
</template>

<style scoped>
.library {
  display: flex;
  flex-direction: column;
  gap: 10px;
  width: 260px;
  flex-shrink: 0;
  padding: 18px 14px;
  border-right: 1px solid var(--line-soft);
  background: rgba(255, 255, 255, 0.72);
  backdrop-filter: blur(14px);
}

.library-brand {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 4px 6px 12px;
}

.library-mark {
  width: 26px;
  height: 26px;
  border-radius: 9px;
  background: linear-gradient(135deg, var(--workspace-accent), #7c5cff);
}

.library-brand strong {
  display: block;
  font-size: 14px;
  letter-spacing: 0.02em;
}

.library-brand span {
  font-size: 11px;
  color: var(--text-muted);
}

.library-kicker {
  margin: 4px 6px 2px;
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--text-kicker);
}

.library-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px;
  border: 1px solid transparent;
  border-radius: var(--radius-md);
  background: transparent;
  text-align: left;
}

.library-item:hover {
  border-color: var(--line-soft);
  background: var(--surface-2);
  box-shadow: var(--shadow-soft);
}

.library-icon {
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  flex-shrink: 0;
  border-radius: 10px;
  background: var(--accent-soft);
  color: var(--accent-ink);
}

.library-text {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.library-title {
  font-size: 13px;
  font-weight: 700;
}

.library-description {
  overflow: hidden;
  font-size: 11px;
  color: var(--text-muted);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.library-plus {
  margin-left: auto;
  color: var(--text-muted);
  font-size: 16px;
}

.library-error {
  margin: 0 6px;
  padding: 6px 8px;
  border-radius: 8px;
  background: #fee2e2;
  color: #b91c1c;
  font-size: 11px;
}

.library-hint {
  margin: auto 6px 4px;
  font-size: 11px;
  line-height: 1.5;
  color: var(--text-muted);
}
</style>
