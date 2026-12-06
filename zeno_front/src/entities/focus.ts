/**
 * Фокус-сессия и состояние таймера.
 *
 * Завершённые сессии — это история: по ней статистика считает минуты фокуса.
 * Таймер хранит момент окончания (`endsAt`), а не тикающее число: если вкладку
 * закрыть и открыть снова, оставшееся время посчитается правильно.
 */
export type FocusSessionKind = 'focus' | 'break'

export interface FocusSession {
  id: string
  /** ISO-момент начала сессии. */
  startedAt: string
  durationMinutes: number
  kind: FocusSessionKind
  /** Название задачи, если сессия была привязана к задаче. */
  taskTitle: string | null
}

export interface TimerState {
  sessionKind: FocusSessionKind
  focusMinutes: number
  breakMinutes: number
  /** ISO-момент окончания текущей сессии; null, если таймер на паузе. */
  endsAt: string | null
  /** Сколько осталось на паузе (в секундах). */
  remainingSeconds: number
  isRunning: boolean
}

export const DEFAULT_FOCUS_MINUTES = 25
export const DEFAULT_BREAK_MINUTES = 5
export const MIN_SESSION_MINUTES = 1
export const MAX_SESSION_MINUTES = 180
