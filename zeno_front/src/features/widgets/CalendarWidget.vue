<script setup lang="ts">
import { computed } from 'vue'
import type { WidgetInstance } from '@/entities/workspace'
import type { CalendarEvent } from '@/entities/calendar'
import { useWorkspaceStore } from '@/features/workspace/workspaceStore'

// Проп объявлен, чтобы конфигурация виджета приходила единообразно;
// этому виджету она пока не нужна.
defineProps<{ widget: WidgetInstance }>()
import { formatDayLabel, formatTime } from '@/shared/lib/date'

const store = useWorkspaceStore()

const upcomingEvents = computed(() =>
  [...store.events].sort(
    (left, right) => new Date(left.startsAt).getTime() - new Date(right.startsAt).getTime(),
  ),
)

function dayLabel(event: CalendarEvent): string {
  return formatDayLabel(event.startsAt)
}
</script>

<template>
  <div class="events">
    <article v-for="event in upcomingEvents" :key="event.id" class="event">
      <div class="event-time">
        <span class="event-day">{{ dayLabel(event) }}</span>
        <span v-if="!event.isAllDay" class="event-clock">{{ formatTime(event.startsAt) }}</span>
      </div>
      <div class="event-main">
        <span class="event-title">{{ event.title }}</span>
        <span class="event-duration">{{ event.durationMinutes }} мин</span>
      </div>
    </article>

    <p v-if="upcomingEvents.length === 0" class="events-empty">Событий пока нет.</p>
  </div>
</template>

<style scoped>
.events {
  display: flex;
  flex-direction: column;
  gap: 8px;
  height: 100%;
  overflow-y: auto;
}

.event {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 9px 10px;
  border: 1px solid var(--line-soft);
  border-radius: 12px;
  background: var(--surface-2);
}

.event-time {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  flex-shrink: 0;
  min-width: 52px;
  padding-right: 8px;
  border-right: 1px solid var(--line-soft);
}

.event-day {
  font-size: 11px;
  font-weight: 700;
  color: var(--accent-ink);
}

.event-clock {
  font-size: 12px;
  color: var(--text-muted);
}

.event-main {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.event-title {
  overflow: hidden;
  font-size: 13px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.event-duration {
  font-size: 11px;
  color: var(--text-muted);
}

.events-empty {
  margin: 0;
  font-size: 13px;
  color: var(--text-muted);
}
</style>
