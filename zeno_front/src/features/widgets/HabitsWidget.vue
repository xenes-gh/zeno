<script setup lang="ts">
import { computed } from 'vue'
import type { WidgetInstance } from '@/entities/workspace'
import type { Habit } from '@/entities/habit'
import { useWorkspaceStore } from '@/features/workspace/workspaceStore'

// Проп объявлен, чтобы конфигурация виджета приходила единообразно;
// этому виджету она пока не нужна.
defineProps<{ widget: WidgetInstance }>()
import { getWeekDateKeys, toDateKey, WEEK_DAY_LABELS } from '@/shared/lib/date'

const store = useWorkspaceStore()

const weekDateKeys = computed(() => getWeekDateKeys())
const today = computed(() => toDateKey(new Date()))

function isCompleted(habit: Habit, dateKey: string): boolean {
  return habit.completedDates.includes(dateKey)
}

function completedThisWeek(habit: Habit): number {
  return weekDateKeys.value.filter((dateKey) => isCompleted(habit, dateKey)).length
}
</script>

<template>
  <div class="habits">
    <div v-for="habit in store.habits" :key="habit.id" class="habit-row">
      <div class="habit-top">
        <span class="habit-title">{{ habit.title }}</span>
        <span class="habit-progress">
          {{ completedThisWeek(habit) }} / {{ habit.targetPerWeek }}
        </span>
      </div>

      <div class="habit-days">
        <button
          v-for="(dateKey, index) in weekDateKeys"
          :key="dateKey"
          type="button"
          class="habit-day"
          :class="{
            done: isCompleted(habit, dateKey),
            today: dateKey === today,
          }"
          :title="dateKey"
          @click="store.toggleHabitDate(habit.id, dateKey)"
        >
          <span class="habit-day-label">{{ WEEK_DAY_LABELS[index] }}</span>
        </button>
      </div>
    </div>

    <p v-if="store.habits.length === 0" class="habits-empty">Привычек пока нет.</p>
  </div>
</template>

<style scoped>
.habits {
  display: flex;
  flex-direction: column;
  gap: 14px;
  height: 100%;
  overflow-y: auto;
}

.habit-row {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 10px;
  border: 1px solid var(--line-soft);
  border-radius: 12px;
  background: var(--surface-2);
}

.habit-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.habit-title {
  font-size: 13px;
  font-weight: 650;
}

.habit-progress {
  font-size: 12px;
  font-weight: 700;
  color: var(--accent-ink);
}

.habit-days {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  gap: 6px;
}

.habit-day {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 34px;
  border: 1px solid var(--line-soft);
  border-radius: 9px;
  background: #fff;
  color: var(--text-muted);
  font-size: 11px;
  font-weight: 700;
  transition:
    background-color 0.15s ease,
    border-color 0.15s ease,
    color 0.15s ease;
}

.habit-day:hover {
  border-color: var(--workspace-accent);
}

.habit-day.today {
  border-color: var(--workspace-accent);
  color: var(--accent-ink);
  box-shadow: 0 0 0 2px var(--accent-soft);
}

.habit-day.done {
  border-color: transparent;
  background: var(--workspace-accent);
  color: #fff;
}

.habits-empty {
  margin: 0;
  font-size: 13px;
  color: var(--text-muted);
}
</style>
