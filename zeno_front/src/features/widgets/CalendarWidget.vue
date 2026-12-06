<script setup lang="ts">
import { computed, ref } from 'vue'
import type { CalendarEvent } from '@/entities/calendar'
import type { WidgetInstance } from '@/entities/workspace'
import { useWorkspaceStore } from '@/features/workspace/workspaceStore'
import { formatTime, toDateKey, WEEK_DAY_LABELS } from '@/shared/lib/date'

defineProps<{ widget: WidgetInstance }>()

const store = useWorkspaceStore()

const today = new Date()
const todayKey = toDateKey(today)
const visibleMonth = ref(new Date(today.getFullYear(), today.getMonth(), 1))
const selectedDateKey = ref(todayKey)
const draftTitle = ref('')
const draftTime = ref('09:00')

const DAYS_IN_GRID = 42
const DEFAULT_EVENT_MINUTES = 60

const monthLabel = computed(() =>
  visibleMonth.value.toLocaleDateString('ru-RU', { month: 'long', year: 'numeric' }),
)

/** События, разложенные по датам — чтобы сетка не фильтровала список 42 раза. */
const eventsByDate = computed(() => {
  const map = new Map<string, CalendarEvent[]>()
  for (const event of store.events) {
    const key = toDateKey(new Date(event.startsAt))
    map.set(key, [...(map.get(key) ?? []), event])
  }
  return map
})

interface CalendarCell {
  dateKey: string
  dayNumber: number
  isCurrentMonth: boolean
  isToday: boolean
  events: CalendarEvent[]
}

const cells = computed<CalendarCell[]>(() => {
  const firstDay = new Date(visibleMonth.value.getFullYear(), visibleMonth.value.getMonth(), 1)
  const daysSinceMonday = (firstDay.getDay() + 6) % 7
  const gridStart = new Date(firstDay)
  gridStart.setDate(firstDay.getDate() - daysSinceMonday)

  return Array.from({ length: DAYS_IN_GRID }, (_, index) => {
    const date = new Date(gridStart)
    date.setDate(gridStart.getDate() + index)

    const dateKey = toDateKey(date)
    return {
      dateKey,
      dayNumber: date.getDate(),
      isCurrentMonth: date.getMonth() === visibleMonth.value.getMonth(),
      isToday: dateKey === todayKey,
      events: eventsByDate.value.get(dateKey) ?? [],
    }
  })
})

const selectedEvents = computed(() => eventsByDate.value.get(selectedDateKey.value) ?? [])

function shiftMonth(delta: number): void {
  visibleMonth.value = new Date(
    visibleMonth.value.getFullYear(),
    visibleMonth.value.getMonth() + delta,
    1,
  )
}

function goToToday(): void {
  visibleMonth.value = new Date(today.getFullYear(), today.getMonth(), 1)
  selectedDateKey.value = todayKey
}

function addEvent(): void {
  const title = draftTitle.value.trim()
  if (title === '') return

  const [hours, minutes] = draftTime.value.split(':').map(Number)
  const startsAt = new Date(`${selectedDateKey.value}T00:00:00`)
  startsAt.setHours(hours, minutes, 0, 0)

  store.addEvent({
    title,
    startsAt: startsAt.toISOString(),
    durationMinutes: DEFAULT_EVENT_MINUTES,
    isAllDay: false,
  })

  draftTitle.value = ''
}

function formatSelectedDay(): string {
  return new Date(`${selectedDateKey.value}T00:00:00`).toLocaleDateString('ru-RU', {
    day: 'numeric',
    month: 'long',
  })
}

const MAX_VISIBLE_EVENTS = 2
</script>

<template>
  <div class="calendar">
    <header class="calendar-head">
      <button class="calendar-nav" type="button" title="Предыдущий месяц" @click="shiftMonth(-1)">
        ‹
      </button>
      <button class="calendar-month" type="button" title="К текущему месяцу" @click="goToToday">
        {{ monthLabel }}
      </button>
      <button class="calendar-nav" type="button" title="Следующий месяц" @click="shiftMonth(1)">
        ›
      </button>
    </header>

    <div class="calendar-grid">
      <span v-for="day in WEEK_DAY_LABELS" :key="day" class="calendar-weekday">{{ day }}</span>

      <button
        v-for="cell in cells"
        :key="cell.dateKey"
        type="button"
        class="calendar-cell"
        :class="{
          outside: !cell.isCurrentMonth,
          today: cell.isToday,
          selected: cell.dateKey === selectedDateKey,
        }"
        @click="selectedDateKey = cell.dateKey"
      >
        <span class="calendar-day">{{ cell.dayNumber }}</span>
        <span class="calendar-events">
          <span
            v-for="event in cell.events.slice(0, MAX_VISIBLE_EVENTS)"
            :key="event.id"
            class="calendar-dot"
            :title="event.title"
          />
          <span v-if="cell.events.length > MAX_VISIBLE_EVENTS" class="calendar-more">
            +{{ cell.events.length - MAX_VISIBLE_EVENTS }}
          </span>
        </span>
      </button>
    </div>

    <div class="calendar-day-panel">
      <span class="calendar-day-title">{{ formatSelectedDay() }}</span>

      <div v-if="selectedEvents.length > 0" class="calendar-day-events">
        <div v-for="event in selectedEvents" :key="event.id" class="calendar-day-event">
          <span class="calendar-day-time">{{ formatTime(event.startsAt) }}</span>
          <span class="calendar-day-name">{{ event.title }}</span>
          <button class="calendar-day-remove" type="button" @click="store.removeEvent(event.id)">
            ×
          </button>
        </div>
      </div>
      <p v-else class="calendar-empty">Событий нет</p>

      <form class="calendar-form" @submit.prevent="addEvent">
        <input v-model="draftTitle" class="calendar-input" type="text" placeholder="Событие" />
        <input v-model="draftTime" class="calendar-time" type="time" aria-label="Время" />
        <button class="calendar-add" type="submit">Добавить</button>
      </form>
    </div>
  </div>
</template>

<style scoped>
.calendar {
  display: flex;
  flex-direction: column;
  gap: 8px;
  height: 100%;
  overflow-y: auto;
}

.calendar-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
}

.calendar-nav {
  width: 26px;
  height: 26px;
  border: 1px solid var(--line-soft);
  border-radius: 8px;
  background: var(--surface-2);
  color: var(--text-muted);
  font-size: 14px;
  line-height: 1;
}

.calendar-nav:hover {
  border-color: var(--workspace-accent);
  color: var(--accent-ink);
}

.calendar-month {
  flex: 1;
  border: none;
  background: transparent;
  color: var(--text-strong);
  font-size: 13px;
  font-weight: 700;
  text-transform: capitalize;
}

.calendar-grid {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  gap: 6px 4px;
  flex-shrink: 0;
}

.calendar-weekday {
  font-size: 10px;
  font-weight: 800;
  color: var(--text-kicker);
  text-align: center;
  text-transform: uppercase;
}

.calendar-cell {
  display: flex;
  flex-direction: column;
  gap: 1px;
  min-height: 26px;
  padding: 1px 3px;
  border: 1px solid transparent;
  border-radius: 8px;
  background: var(--surface-2);
  text-align: left;
}

.calendar-cell:hover {
  border-color: var(--line-soft);
  background: #fff;
}

.calendar-cell.outside {
  opacity: 0.45;
}

.calendar-cell.today .calendar-day {
  color: #fff;
  background: var(--workspace-accent);
  border-radius: 6px;
}

.calendar-cell.selected {
  border-color: var(--workspace-accent);
  background: var(--accent-soft);
}

.calendar-day {
  display: inline-block;
  min-width: 16px;
  padding: 0 3px;
  font-size: 11px;
  font-weight: 700;
  text-align: center;
}

.calendar-events {
  display: flex;
  align-items: center;
  gap: 2px;
  min-height: 6px;
  overflow: hidden;
}

.calendar-dot {
  width: 4px;
  height: 4px;
  flex-shrink: 0;
  border-radius: 999px;
  background: var(--workspace-accent);
}

.calendar-more {
  font-size: 9px;
  color: var(--text-muted);
}

.calendar-day-panel {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding-top: 6px;
  border-top: 1px solid var(--line-soft);
}

.calendar-day-title {
  font-size: 11px;
  font-weight: 800;
  letter-spacing: 0.04em;
  color: var(--text-kicker);
  text-transform: uppercase;
}

.calendar-day-events {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.calendar-day-event {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 6px;
  border-radius: 7px;
  background: var(--surface-2);
  font-size: 11px;
}

.calendar-day-time {
  font-weight: 700;
  color: var(--accent-ink);
}

.calendar-day-name {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.calendar-day-remove {
  width: 16px;
  border: none;
  background: transparent;
  color: var(--text-muted);
  font-size: 12px;
  line-height: 1;
}

.calendar-day-remove:hover {
  color: #b91c1c;
}

.calendar-empty {
  margin: 0;
  font-size: 11px;
  color: var(--text-muted);
}

.calendar-form {
  display: grid;
  grid-template-columns: 1fr auto auto;
  gap: 4px;
}

.calendar-input,
.calendar-time {
  min-height: 28px;
  padding: 0 6px;
  border: 1px solid var(--line-soft);
  border-radius: 7px;
  background: var(--surface-2);
  font-size: 11px;
}

.calendar-input:focus,
.calendar-time:focus {
  outline: none;
  border-color: var(--workspace-accent);
  background: #fff;
}

.calendar-add {
  min-height: 28px;
  padding: 0 8px;
  border: none;
  border-radius: 7px;
  background: var(--workspace-accent);
  color: #fff;
  font-size: 11px;
  font-weight: 700;
}
</style>
