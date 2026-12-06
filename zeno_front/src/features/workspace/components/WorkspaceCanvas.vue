<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { Rect } from '@/entities/workspace'
import { useWorkspaceStore } from '@/features/workspace/workspaceStore'
import WidgetFrame from '@/features/workspace/components/WidgetFrame.vue'

const store = useWorkspaceStore()

const CANVAS_PADDING = 80
/** Отступ при прокрутке к новому виджету, чтобы он не прилипал к краю. */
const SCROLL_MARGIN = 40

/** Канвас должен прокручиваться до последнего виджета, даже если он далеко. */
const contentSize = computed(() => {
  const rightEdge = store.widgets.reduce(
    (max, widget) => Math.max(max, widget.rect.x + widget.rect.width),
    0,
  )
  const bottomEdge = store.widgets.reduce(
    (max, widget) => Math.max(max, widget.rect.y + widget.rect.height),
    0,
  )

  return {
    width: `${rightEdge + CANVAS_PADDING}px`,
    height: `${bottomEdge + CANVAS_PADDING}px`,
  }
})

const canvasElement = ref<HTMLElement | null>(null)

// Новый виджет может появиться ниже видимой области — доводим до него взгляд.
watch(
  () => store.lastAddedWidgetId,
  (widgetId) => {
    if (widgetId === null || canvasElement.value === null) return

    const widget = store.findWidget(widgetId)
    if (widget === undefined) return

    canvasElement.value.scrollTo({
      left: Math.max(0, widget.rect.x - SCROLL_MARGIN),
      top: Math.max(0, widget.rect.y - SCROLL_MARGIN),
      behavior: 'smooth',
    })
  },
)

function updateRect(widgetId: string, rect: Rect): void {
  store.updateWidgetRect(widgetId, rect)
}
</script>

<template>
  <main ref="canvasElement" class="canvas">
    <div class="canvas-surface" :style="contentSize">
      <WidgetFrame
        v-for="widget in store.widgets"
        :key="widget.id"
        :widget="widget"
        @update-rect="updateRect"
        @focus="store.bringToFront"
        @remove="store.removeWidget"
      />

      <div v-if="store.widgets.length === 0" class="canvas-empty">
        <h3>Канвас пуст</h3>
        <p>Выбери виджет в библиотеке слева — он появится здесь.</p>
      </div>
    </div>
  </main>
</template>

<style scoped>
.canvas {
  position: relative;
  flex: 1;
  min-height: 0;
  overflow: auto;
  border-top: 1px solid var(--line-soft);
  background-image: radial-gradient(rgba(120, 137, 163, 0.28) 1px, transparent 1px);
  background-size: var(--grid-size) var(--grid-size);
}

.canvas-surface {
  position: relative;
  min-width: 100%;
  min-height: 100%;
}

.canvas-empty {
  position: absolute;
  top: 50%;
  left: 50%;
  padding: 18px 22px;
  border: 1px dashed var(--line-soft);
  border-radius: var(--radius-md);
  background: rgba(255, 255, 255, 0.72);
  text-align: center;
  transform: translate(-50%, -50%);
}

.canvas-empty h3 {
  font-size: 15px;
  font-weight: 700;
}

.canvas-empty p {
  margin: 6px 0 0;
  font-size: 13px;
  color: var(--text-muted);
}
</style>
