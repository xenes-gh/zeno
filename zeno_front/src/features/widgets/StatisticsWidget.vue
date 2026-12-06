<script setup lang="ts">
import { computed } from 'vue'
import { DEFAULT_FOCUS_MINUTES } from '@/entities/focus'
import type { WidgetInstance } from '@/entities/workspace'
import { useWorkspaceStore } from '@/features/workspace/workspaceStore'
import { getWeekDateKeys, toDateKey, WEEK_DAY_LABELS } from '@/shared/lib/date'

defineProps<{ widget: WidgetInstance }>()

const store = useWorkspaceStore()

const BAR_MAX_HEIGHT = 56
const HABIT_LIST_LIMIT = 3
const PERCENT = 100

const weekKeys = computed(() => getWeekDateKeys())
const todayKey = computed(() => toDateKey(new Date()))

const completedTasks = computed(() => store.tasks.filter((task) => task.isDone).length)
const totalTasks = computed(() => store.tasks.length)

const habitChecks = computed(() =>
  store.habits.reduce(
    (sum, habit) => sum + weekKeys.value.filter((key) => habit.completedDates.includes(key)).length,
    0,
  ),
)

const weekEvents = computed(
  () =>
    store.events.filter((event) => weekKeys.value.includes(toDateKey(new Date(event.startsAt))))
      .length,
)

/** Минуты фокуса по дням недели: Пн..Вс. */
const focusMinutesByDay = computed(() =>
  weekKeys.value.map((key) =>
    store.focusSessions
      .filter((session) => toDateKey(new Date(session.startedAt)) === key)
      .reduce((sum, session) => sum + session.durationMinutes, 0),
  ),
)

const weekFocusMinutes = computed(() => focusMinutesByDay.value.reduce((sum, value) => sum + value, 0))
const peakFocusMinutes = computed(() => Math.max(1, ...focusMinutesByDay.value))

const focusBars = computed(() =>
  focusMinutesByDay.value.map((minutes, index) => ({
    height: Math.max(4, Math.round((minutes / peakFocusMinutes.value) * BAR_MAX_HEIGHT)),
    isToday: weekKeys.value[index] === todayKey.value,
    minutes,
  })),
)

const bestDayLabel = computed(() => {
  const peak = Math.max(...focusMinutesByDay.value)
  if (peak === 0) return '—'

  return WEEK_DAY_LABELS[focusMinutesByDay.value.indexOf(peak)] ?? '—'
})

/**
 * Индекс ритма: задачи (40%), привычки (30%), фокус (30%).
 * Простая и объяснимая формула — лучше, чем «магическое» число из ниоткуда.
 */
const rhythmScore = computed(() => {
  const taskShare = totalTasks.value === 0 ? 0 : completedTasks.value / totalTasks.value

  const habitShare =
    store.habits.length === 0
      ? 0
      : store.habits.reduce((sum, habit) => {
          const completed = weekKeys.value.filter((key) =>
            habit.completedDates.includes(key),
          ).length
          return sum + Math.min(1, completed / Math.max(1, habit.targetPerWeek))
        }, 0) / store.habits.length

  const focusShare = Math.min(1, weekFocusMinutes.value / (7 * DEFAULT_FOCUS_MINUTES))

  return Math.round((taskShare * 0.4 + habitShare * 0.3 + focusShare * 0.3) * PERCENT)
})

const rhythmState = computed(() => {
  if (rhythmScore.value >= 75) return 'высокий'
  if (rhythmScore.value >= 45) return 'ровный'
  return 'низкий'
})

const habitRows = computed(() =>
  store.habits.slice(0, HABIT_LIST_LIMIT).map((habit) => {
    const completed = weekKeys.value.filter((key) => habit.completedDates.includes(key)).length
    return {
      id: habit.id,
      title: habit.title,
      completed,
      target: habit.targetPerWeek,
      percent: Math.min(100, Math.round((completed / Math.max(1, habit.targetPerWeek)) * PERCENT)),
    }
  }),
)

const hasData = computed(
  () => totalTasks.value > 0 || store.habits.length > 0 || weekFocusMinutes.value > 0,
)
</script>

<template>
  <div class="stats">
    <div class="stats-cards">
      <div class="stats-card">
        <span class="stats-label">Выполнено</span>
        <strong>{{ completedTasks }} / {{ totalTasks }}</strong>
      </div>
      <div class="stats-card">
        <span class="stats-label">Отметки привычек</span>
        <strong>{{ habitChecks }}</strong>
      </div>
      <div class="stats-card">
        <span class="stats-label">Событий на неделе</span>
        <strong>{{ weekEvents }}</strong>
      </div>
      <div class="stats-card">
        <span class="stats-label">Фокус за неделю</span>
        <strong>{{ weekFocusMinutes }} мин</strong>
      </div>
    </div>

    <div class="stats-rhythm">
      <div>
        <span class="stats-label">Индекс ритма</span>
        <strong class="stats-score">{{ rhythmScore }}%</strong>
      </div>
      <span class="stats-state">{{ rhythmState }}</span>
    </div>

    <div class="stats-focus">
      <span class="stats-label">Фокус по дням</span>
      <div class="stats-bars">
        <div
          v-for="(bar, index) in focusBars"
          :key="index"
          class="stats-bar"
          :class="{ today: bar.isToday }"
          :style="{ height: `${bar.height}px` }"
          :title="`${bar.minutes} мин`"
        />
      </div>
      <div class="stats-bar-labels">
        <span v-for="day in WEEK_DAY_LABELS" :key="day">{{ day }}</span>
      </div>
      <div class="stats-best">
        <span>Лучший день</span>
        <strong>{{ bestDayLabel }}</strong>
      </div>
    </div>

    <div v-if="habitRows.length > 0" class="stats-habits">
      <div v-for="habit in habitRows" :key="habit.id" class="stats-habit">
        <div class="stats-habit-top">
          <span>{{ habit.title }}</span>
          <span>{{ habit.completed }} / {{ habit.target }}</span>
        </div>
        <div class="stats-habit-track">
          <div class="stats-habit-fill" :style="{ width: `${habit.percent}%` }" />
        </div>
      </div>
    </div>

    <p v-if="!hasData" class="stats-empty">
      Статистика оживает, когда есть задачи, привычки и сессии фокуса.
    </p>
  </div>
</template>

<style scoped>
.stats {
  display: flex;
  flex-direction: column;
  gap: 10px;
  height: 100%;
  overflow-y: auto;
}

.stats-cards {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 6px;
}

.stats-card {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 8px 10px;
  border: 1px solid var(--line-soft);
  border-radius: 10px;
  background: var(--surface-2);
}

.stats-label {
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 0.05em;
  color: var(--text-kicker);
  text-transform: uppercase;
}

.stats-card strong {
  font-size: 15px;
  font-weight: 750;
}

.stats-rhythm {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 10px;
  border-radius: 10px;
  background: var(--accent-soft);
}

.stats-score {
  display: block;
  font-size: 18px;
  color: var(--accent-ink);
}

.stats-state {
  font-size: 11px;
  font-weight: 700;
  color: var(--accent-ink);
}

.stats-focus {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.stats-bars {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  align-items: end;
  gap: 4px;
  height: 56px;
}

.stats-bar {
  border-radius: 4px 4px 2px 2px;
  background: color-mix(in srgb, var(--workspace-accent) 45%, white);
}

.stats-bar.today {
  background: var(--workspace-accent);
}

.stats-bar-labels {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  gap: 4px;
  font-size: 9px;
  color: var(--text-muted);
  text-align: center;
}

.stats-best {
  display: flex;
  justify-content: space-between;
  font-size: 11px;
  color: var(--text-muted);
}

.stats-habits {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.stats-habit-top {
  display: flex;
  justify-content: space-between;
  font-size: 11px;
}

.stats-habit-track {
  height: 5px;
  margin-top: 3px;
  border-radius: 999px;
  background: var(--surface-3);
}

.stats-habit-fill {
  height: 100%;
  border-radius: 999px;
  background: var(--workspace-accent);
}

.stats-empty {
  margin: 0;
  font-size: 11px;
  line-height: 1.5;
  color: var(--text-muted);
}
</style>
