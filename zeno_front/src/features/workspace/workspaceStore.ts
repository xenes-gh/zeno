import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { ApiError, api } from '@/api/client'
import type { WorkspaceResponse } from '@/api/workspace'
import type { CalendarEvent } from '@/entities/calendar'
import {
  MAX_SESSION_MINUTES,
  MIN_SESSION_MINUTES,
  type FocusSession,
  type FocusSessionKind,
  type TimerState,
} from '@/entities/focus'
import type { Habit } from '@/entities/habit'
import type { Note } from '@/entities/note'
import type { Task, TaskPriority } from '@/entities/task'
import type { TaskList } from '@/entities/taskList'
import type { Rect, WidgetInstance, WidgetType } from '@/entities/workspace'
import { getWidgetCatalogEntry } from '@/features/widgets/widgetCatalog'
import { snapRect } from '@/shared/lib/grid'
import { createId } from '@/shared/lib/id'
import { createDefaultTimer, loadExtras, saveExtras } from '@/shared/storage/localExtras'

const LAYOUT_SAVE_DELAY_MS = 600
const PLACEMENT_MARGIN = 60
const PLACEMENT_STEP = 40
const PLACEMENT_GAP = 20
const PLACEMENT_MAX_LEFT = 960
const PLACEMENT_MAX_TOP = 3000

interface NewTaskInput {
  listId: string
  title: string
  priority: TaskPriority
  dueDate: string | null
}

/**
 * Состояние рабочего пространства.
 *
 * Ядро (списки задач, задачи, раскладка канваса) живёт на сервере:
 * каждое действие — отдельный запрос. Привычки, события и заметки
 * пока локальные — это осознанное ограничение, см. localExtras.ts.
 */
export const useWorkspaceStore = defineStore('workspace', () => {
  const workspace = ref<WorkspaceResponse['workspace'] | null>(null)
  const lists = ref<TaskList[]>([])
  const tasks = ref<Task[]>([])
  const widgets = ref<WidgetInstance[]>([])
  const layoutVersion = ref(0)
  const zIndexSeed = ref(10)

  const habits = ref<Habit[]>([])
  const events = ref<CalendarEvent[]>([])
  const notes = ref<Note[]>([])
  const focusSessions = ref<FocusSession[]>([])
  const timer = ref<TimerState>(createDefaultTimer())

  const isLoaded = ref(false)
  const syncError = ref<string | null>(null)
  const lastAddedWidgetId = ref<string | null>(null)

  const openTasksCount = computed(() => tasks.value.filter((task) => !task.isDone).length)

  function applyState(state: WorkspaceResponse): void {
    workspace.value = state.workspace
    lists.value = state.lists
    tasks.value = state.tasks
    widgets.value = state.widgets
    layoutVersion.value = state.layoutVersion
    zIndexSeed.value = state.zIndexSeed
  }

  async function loadWorkspace(): Promise<void> {
    const state = await api.get<WorkspaceResponse>('/workspace')
    applyState(state)

    const extras = loadExtras()
    habits.value = extras.habits
    events.value = extras.events
    notes.value = extras.notes
    focusSessions.value = extras.focusSessions
    timer.value = extras.timer

    isLoaded.value = true
  }

  function clear(): void {
    workspace.value = null
    lists.value = []
    tasks.value = []
    widgets.value = []
    layoutVersion.value = 0
    zIndexSeed.value = 10
    isLoaded.value = false
    syncError.value = null
  }

  // ---------- раскладка канваса ----------

  let layoutTimer: ReturnType<typeof setTimeout> | undefined

  function scheduleLayoutSave(): void {
    clearTimeout(layoutTimer)
    layoutTimer = setTimeout(() => void saveLayout(), LAYOUT_SAVE_DELAY_MS)
  }

  async function saveLayout(): Promise<void> {
    try {
      const response = await api.put<{ layoutVersion: number }>('/workspace/layout', {
        widgets: widgets.value,
        zIndexSeed: zIndexSeed.value,
        layoutVersion: layoutVersion.value,
      })
      layoutVersion.value = response.layoutVersion
      syncError.value = null
    } catch (error) {
      if (error instanceof ApiError && error.code === 'layout_version_conflict') {
        // Другая вкладка сохранила раскладку раньше — принимаем её версию.
        await loadWorkspace()
        syncError.value = 'Раскладка была изменена в другой вкладке'
        return
      }

      syncError.value = 'Не удалось сохранить раскладку'
    }
  }

  function findFreePosition(width: number, height: number): Pick<Rect, 'x' | 'y'> {
    for (let top = PLACEMENT_MARGIN; top <= PLACEMENT_MAX_TOP; top += PLACEMENT_STEP) {
      for (let left = PLACEMENT_MARGIN; left <= PLACEMENT_MAX_LEFT; left += PLACEMENT_STEP) {
        const candidate: Rect = { x: left, y: top, width, height }
        const isFree = widgets.value.every((widget) => !overlaps(widget.rect, candidate))

        if (isFree) {
          return { x: left, y: top }
        }
      }
    }

    return { x: PLACEMENT_MARGIN, y: PLACEMENT_MARGIN }
  }

  function overlaps(existing: Rect, candidate: Rect): boolean {
    const left = existing.x - PLACEMENT_GAP
    const right = existing.x + existing.width + PLACEMENT_GAP
    const top = existing.y - PLACEMENT_GAP
    const bottom = existing.y + existing.height + PLACEMENT_GAP

    return (
      candidate.x < right &&
      candidate.x + candidate.width > left &&
      candidate.y < bottom &&
      candidate.y + candidate.height > top
    )
  }

  async function addWidget(type: WidgetType): Promise<void> {
    const { defaultSize } = getWidgetCatalogEntry(type)

    let listId: string | null = null
    if (type === 'todo') {
      const list = await api.post<TaskList>('/workspace/lists', {
        title: `Список ${lists.value.length + 1}`,
      })
      lists.value = [...lists.value, list]
      listId = list.id
    }

    const widget: WidgetInstance = {
      id: createId(),
      type,
      rect: { ...findFreePosition(defaultSize.width, defaultSize.height), ...defaultSize },
      zIndex: zIndexSeed.value,
      listId,
    }

    widgets.value = [...widgets.value, widget]
    zIndexSeed.value += 1
    lastAddedWidgetId.value = widget.id
    scheduleLayoutSave()
  }

  function updateWidgetRect(widgetId: string, rect: Rect): void {
    widgets.value = widgets.value.map((widget) =>
      widget.id === widgetId ? { ...widget, rect: snapRect(rect) } : widget,
    )
    scheduleLayoutSave()
  }

  function bringToFront(widgetId: string): void {
    const topZIndex = widgets.value.reduce((max, widget) => Math.max(max, widget.zIndex), 0)
    const target = widgets.value.find((widget) => widget.id === widgetId)
    if (target === undefined || target.zIndex === topZIndex) return

    widgets.value = widgets.value.map((widget) =>
      widget.id === widgetId ? { ...widget, zIndex: zIndexSeed.value } : widget,
    )
    zIndexSeed.value += 1
    scheduleLayoutSave()
  }

  function removeWidget(widgetId: string): void {
    widgets.value = widgets.value.filter((widget) => widget.id !== widgetId)
    scheduleLayoutSave()
  }

  function findWidget(widgetId: string): WidgetInstance | undefined {
    return widgets.value.find((widget) => widget.id === widgetId)
  }

  // ---------- задачи ----------

  async function addTask(input: NewTaskInput): Promise<void> {
    const task = await api.post<Task>(`/lists/${input.listId}/tasks`, {
      title: input.title,
      notes: '',
      priority: input.priority,
      dueDate: input.dueDate,
    })

    tasks.value = [task, ...tasks.value]
  }

  async function toggleTask(taskId: string): Promise<void> {
    const current = tasks.value.find((task) => task.id === taskId)
    if (current === undefined) return

    const updated = await api.patch<Task>(`/tasks/${taskId}`, { isDone: !current.isDone })
    tasks.value = tasks.value.map((task) => (task.id === taskId ? updated : task))
  }

  async function removeTask(taskId: string): Promise<void> {
    await api.delete(`/tasks/${taskId}`)
    tasks.value = tasks.value.filter((task) => task.id !== taskId)
  }

  // ---------- локальные виджеты ----------

  function persistLocal(): void {
    saveExtras({
      habits: habits.value,
      events: events.value,
      notes: notes.value,
      focusSessions: focusSessions.value,
      timer: timer.value,
    })
  }

  function addHabit(title: string, targetPerWeek: number): void {
    const cleanTitle = title.trim()
    if (cleanTitle === '') return

    const target = Math.min(7, Math.max(1, Math.round(targetPerWeek)))
    habits.value = [
      ...habits.value,
      { id: createId(), title: cleanTitle, targetPerWeek: target, completedDates: [] },
    ]
    persistLocal()
  }

  function removeHabit(habitId: string): void {
    habits.value = habits.value.filter((habit) => habit.id !== habitId)
    persistLocal()
  }

  function toggleHabitDate(habitId: string, dateKey: string): void {
    habits.value = habits.value.map((habit) => {
      if (habit.id !== habitId) return habit

      const isCompleted = habit.completedDates.includes(dateKey)
      return {
        ...habit,
        completedDates: isCompleted
          ? habit.completedDates.filter((date) => date !== dateKey)
          : [...habit.completedDates, dateKey],
      }
    })
    persistLocal()
  }

  function addNote(title: string): void {
    const cleanTitle = title.trim()
    if (cleanTitle === '') return

    notes.value = [
      { id: createId(), title: cleanTitle, text: '', updatedAt: new Date().toISOString() },
      ...notes.value,
    ]
    persistLocal()
  }

  function updateNote(noteId: string, changes: { title?: string; text?: string }): void {
    notes.value = notes.value.map((note) => {
      if (note.id !== noteId) return note

      return {
        ...note,
        title: changes.title ?? note.title,
        text: changes.text ?? note.text,
        updatedAt: new Date().toISOString(),
      }
    })
    persistLocal()
  }

  function removeNote(noteId: string): void {
    notes.value = notes.value.filter((note) => note.id !== noteId)
    persistLocal()
  }

  // ---------- события календаря ----------

  function addEvent(input: {
    title: string
    startsAt: string
    durationMinutes: number
    isAllDay: boolean
  }): void {
    const cleanTitle = input.title.trim()
    if (cleanTitle === '') return

    const event: CalendarEvent = {
      id: createId(),
      title: cleanTitle,
      startsAt: input.startsAt,
      durationMinutes: input.durationMinutes,
      isAllDay: input.isAllDay,
    }

    events.value = [...events.value, event]
    persistLocal()
  }

  function removeEvent(eventId: string): void {
    events.value = events.value.filter((event) => event.id !== eventId)
    persistLocal()
  }

  // ---------- таймер фокуса ----------

  function sessionMinutes(state: TimerState, kind: FocusSessionKind): number {
    return kind === 'break' ? state.breakMinutes : state.focusMinutes
  }

  function setTimerKind(kind: FocusSessionKind): void {
    if (timer.value.isRunning) return

    const minutes = sessionMinutes(timer.value, kind)
    timer.value = { ...timer.value, sessionKind: kind, remainingSeconds: minutes * 60 }
    persistLocal()
  }

  function setTimerMinutes(kind: FocusSessionKind, minutes: number): void {
    const clamped = Math.min(MAX_SESSION_MINUTES, Math.max(MIN_SESSION_MINUTES, Math.round(minutes)))

    timer.value =
      kind === 'break'
        ? { ...timer.value, breakMinutes: clamped }
        : { ...timer.value, focusMinutes: clamped }

    // Длительность на паузе подхватывает новое значение сразу.
    if (!timer.value.isRunning && timer.value.sessionKind === kind) {
      timer.value = { ...timer.value, remainingSeconds: clamped * 60 }
    }

    persistLocal()
  }

  function startTimer(): void {
    if (timer.value.isRunning) return

    const remaining =
      timer.value.remainingSeconds > 0
        ? timer.value.remainingSeconds
        : sessionMinutes(timer.value, timer.value.sessionKind) * 60

    timer.value = {
      ...timer.value,
      isRunning: true,
      remainingSeconds: remaining,
      endsAt: new Date(Date.now() + remaining * 1000).toISOString(),
    }
    persistLocal()
  }

  function pauseTimer(): void {
    if (!timer.value.isRunning || timer.value.endsAt === null) return

    const remaining = Math.max(
      0,
      Math.round((new Date(timer.value.endsAt).getTime() - Date.now()) / 1000),
    )

    timer.value = { ...timer.value, isRunning: false, endsAt: null, remainingSeconds: remaining }
    persistLocal()
  }

  function resetTimer(): void {
    const minutes = sessionMinutes(timer.value, timer.value.sessionKind)
    timer.value = { ...timer.value, isRunning: false, endsAt: null, remainingSeconds: minutes * 60 }
    persistLocal()
  }

  /** Завершает текущую сессию, пишет её в историю и переключает на следующую. */
  function finishSession(): void {
    const kind = timer.value.sessionKind
    const minutes = sessionMinutes(timer.value, kind)
    const nextKind: FocusSessionKind = kind === 'focus' ? 'break' : 'focus'
    const nextMinutes = sessionMinutes(timer.value, nextKind)

    const session: FocusSession = {
      id: createId(),
      startedAt: new Date(Date.now() - minutes * 60_000).toISOString(),
      durationMinutes: minutes,
      kind,
      taskTitle: null,
    }

    focusSessions.value = [session, ...focusSessions.value]
    timer.value = {
      ...timer.value,
      sessionKind: nextKind,
      isRunning: false,
      endsAt: null,
      remainingSeconds: nextMinutes * 60,
    }
    persistLocal()
  }

  return {
    workspace,
    lists,
    tasks,
    widgets,
    habits,
    events,
    notes,
    focusSessions,
    timer,
    layoutVersion,
    zIndexSeed,
    isLoaded,
    syncError,
    lastAddedWidgetId,
    openTasksCount,
    loadWorkspace,
    clear,
    addWidget,
    updateWidgetRect,
    bringToFront,
    removeWidget,
    findWidget,
    addTask,
    toggleTask,
    removeTask,
    addHabit,
    removeHabit,
    toggleHabitDate,
    addEvent,
    removeEvent,
    setTimerKind,
    setTimerMinutes,
    startTimer,
    pauseTimer,
    resetTimer,
    finishSession,
    addNote,
    updateNote,
    removeNote,
  }
})
