/**
 * Задача списка дел.
 *
 * В Blazor-версии у задачи было два источника правды: `Done` и `Status`
 * ("todo"/"doing"/"done"), и их синхронизировали вручную в трёх местах.
 * Здесь статус — вычисляемое свойство от `isDone`, поэтому рассинхронизироваться
 * физически нечему.
 */
export type TaskPriority = 'high' | 'medium' | 'low'

export interface Subtask {
  id: string
  title: string
  isDone: boolean
}

export interface Task {
  id: string
  /** Список, которому принадлежит задача. Без него задача ничья. */
  listId: string
  title: string
  notes: string
  priority: TaskPriority
  /** Дата в формате 'YYYY-MM-DD' или null, если срок не задан. */
  dueDate: string | null
  isDone: boolean
  /** ISO-строка: сервер и клиент должны договориться об одном формате. */
  createdAt: string
  subtasks: Subtask[]
}

export const TASK_PRIORITY_LABELS: Record<TaskPriority, string> = {
  high: 'Высокий',
  medium: 'Средний',
  low: 'Низкий',
}

export const TASK_PRIORITIES: TaskPriority[] = ['high', 'medium', 'low']
