import type { CalendarEvent } from '@/entities/calendar'
import {
  DEFAULT_BREAK_MINUTES,
  DEFAULT_FOCUS_MINUTES,
  type FocusSession,
  type TimerState,
} from '@/entities/focus'
import type { Habit } from '@/entities/habit'
import type { Note } from '@/entities/note'
import { toDateKey, todayKey } from '@/shared/lib/date'
import { createId } from '@/shared/lib/id'

/**
 * Данные, которые пока живут только в браузере: привычки, события, заметки.
 *
 * Ядро (список дел и канвас) уже на сервере. Эти три виджета — следующие
 * на очереди: для них нужны таблицы и ручки, поэтому до тех пор они
 * сохраняются локально, а не теряются вовсе.
 */
export interface LocalExtras {
  habits: Habit[]
  events: CalendarEvent[]
  notes: Note[]
  focusSessions: FocusSession[]
  timer: TimerState
}

const STORAGE_KEY = 'zeno.extras.v1'
const ONE_DAY_IN_MS = 24 * 60 * 60 * 1000

export function loadExtras(): LocalExtras {
  const raw = localStorage.getItem(STORAGE_KEY)
  if (raw !== null) {
    try {
      return normalize(JSON.parse(raw) as Partial<LocalExtras>)
    } catch {
      // Битый JSON — не повод падать: показываем стартовые данные.
    }
  }

  return createSeedExtras()
}

export function saveExtras(extras: LocalExtras): void {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(extras))
}

function normalize(value: Partial<LocalExtras>): LocalExtras {
  return {
    habits: value.habits ?? [],
    events: value.events ?? [],
    notes: value.notes ?? [],
    focusSessions: value.focusSessions ?? [],
    timer: normalizeTimer(value.timer),
  }
}

function normalizeTimer(value: Partial<TimerState> | undefined): TimerState {
  const focusMinutes = value?.focusMinutes ?? DEFAULT_FOCUS_MINUTES
  const breakMinutes = value?.breakMinutes ?? DEFAULT_BREAK_MINUTES

	// Незавершённый таймер после перезагрузки не продолжаем: непонятно,
	// сколько времени реально прошло, пока вкладка была закрыта.
  return {
    sessionKind: value?.sessionKind === 'break' ? 'break' : 'focus',
    focusMinutes,
    breakMinutes,
    endsAt: null,
    remainingSeconds: focusMinutes * 60,
    isRunning: false,
  }
}

export function createDefaultTimer(): TimerState {
  return normalizeTimer(undefined)
}

function createSeedExtras(): LocalExtras {
  const today = todayKey()
  const yesterday = toDateKey(new Date(Date.now() - ONE_DAY_IN_MS))

  const todayAt = (hours: number): string => {
    const date = new Date()
    date.setHours(hours, 0, 0, 0)
    return date.toISOString()
  }

  const tomorrowAt = (hours: number): string => {
    const date = new Date()
    date.setDate(date.getDate() + 1)
    date.setHours(hours, 0, 0, 0)
    return date.toISOString()
  }

  return {
    habits: [
      { id: createId(), title: 'Вода', targetPerWeek: 6, completedDates: [yesterday, today] },
      { id: createId(), title: 'Учёба 30 минут', targetPerWeek: 5, completedDates: [yesterday] },
    ],
    events: [
      {
        id: createId(),
        title: 'Созвон по дипломному проекту',
        startsAt: todayAt(11),
        durationMinutes: 60,
        isAllDay: false,
      },
      {
        id: createId(),
        title: 'Подготовка к защите',
        startsAt: tomorrowAt(15),
        durationMinutes: 60,
        isAllDay: false,
      },
    ],
    notes: [
      { id: createId(), title: 'Заметка 1', text: 'Купить корм Луи', updatedAt: new Date().toISOString() },
    ],
    focusSessions: [],
    timer: createDefaultTimer(),
  }
}
