<script setup lang="ts">
import type { WidgetType } from '@/entities/workspace'

defineProps<{ type: WidgetType }>()
</script>

<template>
  <svg class="widget-glyph" viewBox="0 0 24 24" fill="none" aria-hidden="true">
    <template v-if="type === 'todo'">
      <path d="M9 7h10M9 12h10M9 17h10" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" />
      <circle cx="5" cy="7" r="1.2" fill="currentColor" />
      <circle cx="5" cy="12" r="1.2" fill="currentColor" />
      <circle cx="5" cy="17" r="1.2" fill="currentColor" />
    </template>
    <template v-else-if="type === 'habits'">
      <rect x="3.5" y="4.5" width="17" height="15" rx="3.5" stroke="currentColor" stroke-width="1.6" />
      <path d="M8 3v3M16 3v3M7.5 12l2.5 2.5L16 9.5" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" />
    </template>
    <template v-else-if="type === 'notes'">
      <path d="M6 3.5h7.5L19 9v11.5H6z" stroke="currentColor" stroke-width="1.6" stroke-linejoin="round" />
      <path d="M13.5 3.5V9H19" stroke="currentColor" stroke-width="1.6" stroke-linejoin="round" />
      <path d="M9 13h6M9 16.5h4" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" />
    </template>
    <template v-else-if="type === 'timer'">
      <circle cx="12" cy="13.5" r="8" stroke="currentColor" stroke-width="1.6" />
      <path d="M12 9.5v4l2.5 2" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" />
      <path d="M9.5 3h5" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" />
    </template>
    <template v-else-if="type === 'stats'">
      <path d="M4 19.5h16" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" />
      <rect x="5.5" y="12" width="3" height="6" rx="1" stroke="currentColor" stroke-width="1.5" />
      <rect x="10.5" y="7" width="3" height="11" rx="1" stroke="currentColor" stroke-width="1.5" />
      <rect x="15.5" y="10" width="3" height="8" rx="1" stroke="currentColor" stroke-width="1.5" />
    </template>
    <template v-else>
      <rect x="3.5" y="5.5" width="17" height="14" rx="3.5" stroke="currentColor" stroke-width="1.6" />
      <path d="M3.5 10h17M8 3.5v3M16 3.5v3" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" />
      <circle cx="9" cy="14" r="1.2" fill="currentColor" />
      <circle cx="13" cy="14" r="1.2" fill="currentColor" />
    </template>
  </svg>
</template>

<style scoped>
.widget-glyph {
  width: 20px;
  height: 20px;
}
</style>
