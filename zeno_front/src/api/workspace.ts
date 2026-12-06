import type { Task } from '@/entities/task'
import type { TaskList } from '@/entities/taskList'
import type { WidgetInstance, Workspace } from '@/entities/workspace'

/** Ответ `GET /api/v1/workspace` — ровно то, что хранится на сервере. */
export interface WorkspaceResponse {
  workspace: Workspace
  lists: TaskList[]
  tasks: Task[]
  widgets: WidgetInstance[]
  layoutVersion: number
  zIndexSeed: number
}

export interface AccountUser {
  id: string
  name: string
  email: string
}

export interface NewTaskPayload {
  title: string
  notes?: string
  priority: Task['priority']
  dueDate: string | null
}
