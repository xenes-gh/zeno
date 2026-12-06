<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { MAX_SESSION_MINUTES, MIN_SESSION_MINUTES } from '@/entities/focus'
import type { WidgetInstance } from '@/entities/workspace'
import { useWorkspaceStore } from '@/features/workspace/workspaceStore'
import { toDateKey } from '@/shared/lib/date'

defineProps<{ widget: WidgetInstance }>()

const store = useWorkspaceStore()

const RECENT_SESSIONS_LIMIT = 3
const SECONDS_IN_MINUTE = 60
const MILLISECONDS_IN_SECOND = 1000

const now = ref(Date.now())
let ticker: ReturnType<typeof setInterval> | undefined

const timer = computed(() => store.timer)
const isBreak = computed(() => timer.value.sessionKind === 'break')

/** Остаток считается от момента окончания: перезагрузка страницы не сбивает счёт. */
const remainingSeconds = computed(() => {
  if (!timer.value.isRunning || timer.value.endsAt === null) {
    return timer.value.remainingSeconds
  }

  return Math.max(
    0,
    Math.round((new Date(timer.value.endsAt).getTime() - now.value) / MILLISECONDS_IN_SECOND),
  )
})

const displayTime = computed(() => {
  const minutes = Math.floor(remainingSeconds.value / SECONDS_IN_MINUTE)
  const seconds = remainingSeconds.value % SECONDS_IN_MINUTE
  return `${String(minutes).padStart(2, '0')}:${String(seconds).padStart(2, '0')}`
})

const todayKey = computed(() => toDateKey(new Date()))
const todaySessions = computed(() =>
  store.focusSessions.filter((session) => toDateKey(new Date(session.startedAt)) === todayKey.value),
)
const todayFocusMinutes = computed(() =>
  todaySessions.value
    .filter((session) => session.kind === 'focus')
    .reduce((sum, session) => sum + session.durationMinutes, 0),
)

const recentSessions = computed(() => store.focusSessions.slice(0, RECENT_SESSIONS_LIMIT))

onMounted(() => {
  ticker = setInterval(() => {
    now.value = Date.now()

    if (
      timer.value.isRunning &&
      timer.value.endsAt !== null &&
      new Date(timer.value.endsAt).getTime() <= now.value
    ) {
      store.finishSession()
    }
  }, MILLISECONDS_IN_SECOND)
})

onUnmounted(() => clearInterval(ticker))

function toggleTimer(): void {
  if (timer.value.isRunning) {
    store.pauseTimer()
    return
  }

  store.startTimer()
}
</script>

<template>
  <div class="timer" :class="{ running: timer.isRunning, break: isBreak }">
    <div class="timer-kinds">
      <button
        type="button"
        class="timer-kind"
        :class="{ active: !isBreak }"
        :disabled="timer.isRunning"
        @click="store.setTimerKind('focus')"
      >
        Фокус
      </button>
      <button
        type="button"
        class="timer-kind"
        :class="{ active: isBreak }"
        :disabled="timer.isRunning"
        @click="store.setTimerKind('break')"
      >
        Перерыв
      </button>
    </div>

    <div class="timer-display">
      <span class="timer-value">{{ displayTime }}</span>
      <span class="timer-hint">
        {{ isBreak ? 'перерыв' : 'фокус' }} · сегодня {{ todayFocusMinutes }} мин
      </span>
    </div>

    <div class="timer-settings">
      <label class="timer-field">
        <span>Фокус</span>
        <input
          type="number"
          :min="MIN_SESSION_MINUTES"
          :max="MAX_SESSION_MINUTES"
          :value="timer.focusMinutes"
          :disabled="timer.isRunning"
          @change="store.setTimerMinutes('focus', Number(($event.target as HTMLInputElement).value))"
        />
      </label>
      <label class="timer-field">
        <span>Перерыв</span>
        <input
          type="number"
          :min="MIN_SESSION_MINUTES"
          :max="MAX_SESSION_MINUTES"
          :value="timer.breakMinutes"
          :disabled="timer.isRunning"
          @change="store.setTimerMinutes('break', Number(($event.target as HTMLInputElement).value))"
        />
      </label>
    </div>

    <div class="timer-actions">
      <button class="timer-primary" type="button" @click="toggleTimer">
        {{ timer.isRunning ? 'Пауза' : 'Старт' }}
      </button>
      <button class="timer-secondary" type="button" @click="store.resetTimer()">Сброс</button>
    </div>

    <div v-if="recentSessions.length > 0" class="timer-sessions">
      <span class="timer-sessions-title">Последние сессии</span>
      <div v-for="session in recentSessions" :key="session.id" class="timer-session">
        <span :class="session.kind === 'break' ? 'timer-session-break' : 'timer-session-focus'">
          {{ session.kind === 'break' ? 'Перерыв' : 'Фокус' }}
        </span>
        <span class="timer-session-minutes">{{ session.durationMinutes }} мин</span>
      </div>
    </div>

    <p v-else class="timer-empty">Сессий ещё нет — нажми «Старт».</p>
  </div>
</template>

<style scoped>
.timer {
  display: flex;
  flex-direction: column;
  gap: 10px;
  height: 100%;
}

.timer-kinds {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 4px;
  padding: 3px;
  border-radius: 10px;
  background: var(--surface-3);
}

.timer-kind {
  min-height: 28px;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: var(--text-muted);
  font-size: 12px;
  font-weight: 700;
}

.timer-kind.active {
  background: #fff;
  color: var(--text-strong);
  box-shadow: 0 2px 6px rgba(15, 23, 42, 0.08);
}

.timer-kind:disabled {
  cursor: default;
  opacity: 0.6;
}

.timer-display {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 2px;
  padding: 10px 0;
  border-radius: 14px;
  background: var(--accent-soft);
}

.timer.running .timer-display {
  background: var(--workspace-accent);
  color: #fff;
}

.timer.break .timer-display {
  background: color-mix(in srgb, #23b26d 14%, white);
  color: #146c43;
}

.timer-value {
  font-size: 30px;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  letter-spacing: 0.02em;
}

.timer-hint {
  font-size: 10px;
  opacity: 0.8;
}

.timer-settings {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 6px;
}

.timer-field {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  font-size: 11px;
  color: var(--text-muted);
}

.timer-field input {
  width: 52px;
  min-height: 26px;
  padding: 0 6px;
  border: 1px solid var(--line-soft);
  border-radius: 7px;
  background: var(--surface-2);
  font-size: 11px;
  text-align: center;
}

.timer-actions {
  display: grid;
  grid-template-columns: 1fr auto;
  gap: 6px;
}

.timer-primary {
  min-height: 34px;
  border: none;
  border-radius: 10px;
  background: var(--workspace-accent);
  color: #fff;
  font-size: 13px;
  font-weight: 700;
}

.timer-secondary {
  min-height: 34px;
  padding: 0 12px;
  border: 1px solid var(--line-soft);
  border-radius: 10px;
  background: var(--surface-2);
  color: var(--text-muted);
  font-size: 12px;
  font-weight: 600;
}

.timer-sessions {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.timer-sessions-title {
  font-size: 10px;
  font-weight: 800;
  letter-spacing: 0.05em;
  color: var(--text-kicker);
  text-transform: uppercase;
}

.timer-session {
  display: flex;
  justify-content: space-between;
  font-size: 11px;
}

.timer-session-focus {
  color: var(--accent-ink);
  font-weight: 600;
}

.timer-session-break {
  color: #146c43;
  font-weight: 600;
}

.timer-session-minutes {
  color: var(--text-muted);
}

.timer-empty {
  margin: 0;
  font-size: 11px;
  color: var(--text-muted);
}
</style>
