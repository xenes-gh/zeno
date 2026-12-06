<script setup lang="ts">
import { computed, ref } from 'vue'
import type { Rect, WidgetInstance } from '@/entities/workspace'
import { getWidgetCatalogEntry } from '@/features/widgets/widgetCatalog'
import { resolveWidgetComponent } from '@/features/widgets/widgetRegistry'
import WidgetGlyph from '@/features/widgets/WidgetGlyph.vue'
import { clampSize, snapRect } from '@/shared/lib/grid'

type GestureMode = 'move' | 'resize'

const props = defineProps<{ widget: WidgetInstance }>()

const emit = defineEmits<{
  updateRect: [widgetId: string, rect: Rect]
  focus: [widgetId: string]
  remove: [widgetId: string]
}>()

const catalogEntry = computed(() => getWidgetCatalogEntry(props.widget.type))
const widgetComponent = computed(() => resolveWidgetComponent(props.widget.type))

/** Прямоугольник «на время жеста»: канвас перерисовывается только по отпусканию. */
const draftRect = ref<Rect | null>(null)
const activeRect = computed<Rect>(() => draftRect.value ?? props.widget.rect)
const isGesturing = computed(() => draftRect.value !== null)

const frameStyle = computed(() => ({
  left: `${activeRect.value.x}px`,
  top: `${activeRect.value.y}px`,
  width: `${activeRect.value.width}px`,
  height: `${activeRect.value.height}px`,
  zIndex: props.widget.zIndex,
}))

function beginGesture(event: PointerEvent, mode: GestureMode): void {
  if (event.button !== 0) return

  event.preventDefault()
  emit('focus', props.widget.id)

  const origin = { ...props.widget.rect }
  const startX = event.clientX
  const startY = event.clientY
  draftRect.value = origin

  const handlePointerMove = (moveEvent: PointerEvent): void => {
    const deltaX = moveEvent.clientX - startX
    const deltaY = moveEvent.clientY - startY

    draftRect.value =
      mode === 'move'
        ? { ...origin, x: Math.max(0, origin.x + deltaX), y: Math.max(0, origin.y + deltaY) }
        : clampSize({ ...origin, width: origin.width + deltaX, height: origin.height + deltaY })
  }

  const handlePointerUp = (): void => {
    window.removeEventListener('pointermove', handlePointerMove)
    window.removeEventListener('pointerup', handlePointerUp)

    if (draftRect.value !== null) {
      emit('updateRect', props.widget.id, snapRect(clampSize(draftRect.value)))
    }

    draftRect.value = null
  }

  window.addEventListener('pointermove', handlePointerMove)
  window.addEventListener('pointerup', handlePointerUp)
}
</script>

<template>
  <article
    class="widget-frame"
    :class="{ 'is-gesturing': isGesturing }"
    :style="frameStyle"
    @pointerdown="emit('focus', widget.id)"
  >
    <header class="widget-header" @pointerdown.stop="beginGesture($event, 'move')">
      <div class="widget-heading">
        <span class="widget-icon">
          <WidgetGlyph :type="widget.type" />
        </span>
        <div class="widget-titles">
          <h2>{{ catalogEntry.title }}</h2>
          <p>{{ catalogEntry.description }}</p>
        </div>
      </div>
      <button
        class="widget-remove"
        type="button"
        title="Убрать виджет с канваса"
        @pointerdown.stop
        @click.stop="emit('remove', widget.id)"
      >
        ×
      </button>
    </header>

    <div class="widget-body">
      <component :is="widgetComponent" :widget="widget" />
    </div>

    <span
      class="widget-resize"
      title="Изменить размер"
      @pointerdown.stop="beginGesture($event, 'resize')"
    />
  </article>
</template>

<style scoped>
.widget-frame {
  position: absolute;
  display: flex;
  flex-direction: column;
  border: 1px solid rgba(226, 230, 238, 0.9);
  border-radius: var(--radius-lg);
  background: var(--surface-1);
  box-shadow: var(--shadow-soft);
  backdrop-filter: blur(14px);
  transition: box-shadow 0.18s ease;
}

.widget-frame:hover,
.widget-frame.is-gesturing {
  box-shadow: var(--shadow-panel);
}

.widget-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
  padding: 14px 14px 10px;
  cursor: grab;
  user-select: none;
}

.widget-frame.is-gesturing .widget-header {
  cursor: grabbing;
}

.widget-heading {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  min-width: 0;
}

.widget-icon {
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  flex-shrink: 0;
  border-radius: 10px;
  background: var(--accent-soft);
  color: var(--accent-ink);
}

.widget-titles h2 {
  font-size: 14px;
  font-weight: 700;
  color: var(--text-strong);
}

.widget-titles p {
  margin: 2px 0 0;
  font-size: 11px;
  color: var(--text-muted);
}

.widget-remove {
  width: 26px;
  height: 26px;
  flex-shrink: 0;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: var(--text-muted);
  font-size: 16px;
  line-height: 1;
}

.widget-remove:hover {
  background: #fee2e2;
  color: #b91c1c;
}

.widget-body {
  flex: 1;
  min-height: 0;
  padding: 0 14px 14px;
  overflow: hidden;
}

.widget-resize {
  position: absolute;
  right: 4px;
  bottom: 4px;
  width: 18px;
  height: 18px;
  border-radius: 6px;
  cursor: nwse-resize;
  background:
    linear-gradient(135deg, transparent 45%, var(--text-muted) 45%, var(--text-muted) 55%, transparent 55%),
    linear-gradient(135deg, transparent 65%, var(--text-muted) 65%, var(--text-muted) 75%, transparent 75%);
  opacity: 0.45;
}

.widget-resize:hover {
  opacity: 0.9;
}
</style>
