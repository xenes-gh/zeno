<script setup lang="ts">
import { computed, ref } from 'vue'
import type { Habit } from '@/entities/habit'
import type { WidgetInstance } from '@/entities/workspace'
import { useWorkspaceStore } from '@/features/workspace/workspaceStore'
import { getWeekDateKeys, toDateKey, WEEK_DAY_LABELS } from '@/shared/lib/date'

defineProps<{ widget: WidgetInstance }>()

const store = useWorkspaceStore()

const weekDateKeys = computed(() => getWeekDateKeys())
const today = computed(() => toDateKey(new Date()))

const draftTitle = ref('')
const draftTarget = ref(5)

function isCompleted(habit: Habit, dateKey: string): boolean {
  return habit.completedDates.includes(dateKey)
}

function completedThisWeek(habit: Habit): number {
  return weekDateKeys.value.filter((dateKey) => isCompleted(habit, dateKey)).length
}

function addHabit(): void {
  if (draftTitle.value.trim() === '') return

  store.addHabit(draftTitle.value, draftTarget.value)
  draftTitle.value = ''
  draftTarget.value = 5
}
</script>

<template>
  <div class="habits">
    <form class="habit-form" @submit.prevent="addHabit">
      <input v-model="draftTitle" class="habit-input" type="text" placeholder="Новая привычка" />
      <select v-model.number="draftTarget" class="habit-target" aria-label="Цель в неделю">
        <option v-for="target in 7" :key="target" :value="target">{{ target }}×</option>
      </select>
      <button class="habit-add" type="submit">+</button>
    </form>

    <div v-for="habit in store.habits" :key="habit.id" class="habit-row">
      <div class="habit-top">
        <span class="habit-title">{{ habit.title }}</span>
        <span class="habit-progress">
          {{ completedThisWeek(habit) }} / {{ habit.targetPerWeek }}
        </span>
        <button
          class="habit-remove"
          type="button"
          title="Удалить привычку"
          @click="store.removeHabit(habit.id)"
        >
          ×
        </button>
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

    <p v-if="store.habits.length === 0" class="habits-empty">Привычек пока нет — добавь первую.</p>

  </div>
</template>

<style scoped>
.habits {
  display: flex;
  flex-direction: column;
  gap: 12px;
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
  gap: 8px;
}

.habit-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  font-size: 13px;
  font-weight: 650;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.habit-progress {
  font-size: 12px;
  font-weight: 700;
  color: var(--accent-ink);
}

.habit-remove {
  width: 20px;
  height: 20px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--text-muted);
  font-size: 14px;
  line-height: 1;
}

.habit-remove:hover {
  background: #fee2e2;
  color: #b91c1c;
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

.habit-form {
  display: grid;
  grid-template-columns: 1fr auto auto;
  gap: 6px;
  flex-shrink: 0;
}

.habit-input,
.habit-target {
  min-height: 34px;
  padding: 0 8px;
  border: 1px solid var(--line-soft);
  border-radius: 9px;
  background: var(--surface-2);
  font-size: 12px;
}

.habit-input:focus,
.habit-target:focus {
  outline: none;
  border-color: var(--workspace-accent);
  background: #fff;
  box-shadow: 0 0 0 3px var(--accent-soft);
}

.habit-add {
  width: 34px;
  border: none;
  border-radius: 9px;
  background: var(--workspace-accent);
  color: #fff;
  font-size: 16px;
  font-weight: 700;
}

.habits-empty {
  margin: 0;
  font-size: 13px;
  color: var(--text-muted);
}
</style>
