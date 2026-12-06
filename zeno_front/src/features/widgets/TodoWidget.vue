<script setup lang="ts">
import { computed, ref } from 'vue'
import { TASK_PRIORITIES, TASK_PRIORITY_LABELS } from '@/entities/task'
import type { TaskPriority } from '@/entities/task'
import type { WidgetInstance } from '@/entities/workspace'
import { useWorkspaceStore } from '@/features/workspace/workspaceStore'
import { formatDateKeyShort } from '@/shared/lib/date'

// Виджет знает, какой список показывает, — задача это его часть конфигурации,
// а не глобальное состояние приложения.
const props = defineProps<{ widget: WidgetInstance }>()

const store = useWorkspaceStore()

const draftTitle = ref('')
const draftPriority = ref<TaskPriority>('medium')
const draftDueDate = ref('')
const errorMessage = ref('')

const listId = computed(() => props.widget.listId)
const listTitle = computed(
  () => store.lists.find((list) => list.id === listId.value)?.title ?? 'Список',
)
const listTasks = computed(() =>
  listId.value === null ? [] : store.tasks.filter((task) => task.listId === listId.value),
)
const sortedTasks = computed(() =>
  [...listTasks.value].sort((left, right) => Number(left.isDone) - Number(right.isDone)),
)
const doneCount = computed(() => listTasks.value.filter((task) => task.isDone).length)
const openCount = computed(() => listTasks.value.length - doneCount.value)

async function submitTask(): Promise<void> {
  if (listId.value === null || draftTitle.value.trim() === '') return

  errorMessage.value = ''
  try {
    await store.addTask({
      listId: listId.value,
      title: draftTitle.value,
      priority: draftPriority.value,
      dueDate: draftDueDate.value === '' ? null : draftDueDate.value,
    })
  } catch {
    errorMessage.value = 'Не удалось сохранить задачу'
    return
  }

  draftTitle.value = ''
  draftDueDate.value = ''
}

async function toggle(taskId: string): Promise<void> {
  try {
    await store.toggleTask(taskId)
  } catch {
    errorMessage.value = 'Не удалось обновить задачу'
  }
}

async function remove(taskId: string): Promise<void> {
  try {
    await store.removeTask(taskId)
  } catch {
    errorMessage.value = 'Не удалось удалить задачу'
  }
}
</script>

<template>
  <div class="todo">
    <p class="todo-summary">
      {{ listTitle }} · {{ openCount }} в работе · {{ doneCount }} готово
    </p>

    <form class="todo-form" @submit.prevent="submitTask">
      <input v-model="draftTitle" class="todo-input" type="text" placeholder="Что нужно сделать?" />
      <div class="todo-form-row">
        <select v-model="draftPriority" class="todo-select" aria-label="Приоритет">
          <option v-for="priority in TASK_PRIORITIES" :key="priority" :value="priority">
            {{ TASK_PRIORITY_LABELS[priority] }}
          </option>
        </select>
        <input v-model="draftDueDate" class="todo-date" type="date" aria-label="Срок" />
        <button class="todo-add" type="submit">Добавить</button>
      </div>
    </form>

    <ul class="todo-list">
      <li v-for="task in sortedTasks" :key="task.id" class="todo-item" :class="{ done: task.isDone }">
        <label class="todo-check">
          <input type="checkbox" :checked="task.isDone" @change="toggle(task.id)" />
          <span class="todo-title">{{ task.title }}</span>
        </label>

        <div class="todo-meta">
          <span class="todo-priority" :class="`priority-${task.priority}`">
            {{ TASK_PRIORITY_LABELS[task.priority] }}
          </span>
          <span v-if="task.dueDate" class="todo-due">до {{ formatDateKeyShort(task.dueDate) }}</span>
          <button class="todo-remove" type="button" title="Удалить" @click="remove(task.id)">
            ×
          </button>
        </div>
      </li>
    </ul>

    <p v-if="errorMessage !== ''" class="todo-error">{{ errorMessage }}</p>

    <p v-if="listTasks.length === 0" class="todo-empty">Пока пусто — добавь первую задачу.</p>
  </div>
</template>

<style scoped>
.todo {
  display: flex;
  flex-direction: column;
  gap: 12px;
  height: 100%;
}

.todo-summary {
  margin: 0;
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  color: var(--text-kicker);
}

.todo-form {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.todo-input,
.todo-select,
.todo-date {
  min-height: 36px;
  padding: 0 10px;
  border: 1px solid var(--line-soft);
  border-radius: 10px;
  background: var(--surface-2);
  font-size: 13px;
  color: var(--text-strong);
}

.todo-input:focus,
.todo-select:focus,
.todo-date:focus {
  outline: none;
  border-color: var(--workspace-accent);
  box-shadow: 0 0 0 3px var(--accent-soft);
}

.todo-form-row {
  display: grid;
  grid-template-columns: 1fr auto auto;
  gap: 8px;
}

.todo-add {
  min-height: 36px;
  padding: 0 14px;
  border: none;
  border-radius: 10px;
  background: var(--workspace-accent);
  color: #fff;
  font-size: 13px;
  font-weight: 700;
}

.todo-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin: 0;
  padding: 0;
  overflow-y: auto;
  list-style: none;
}

.todo-item {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 8px 10px;
  border: 1px solid var(--line-soft);
  border-radius: 10px;
  background: var(--surface-2);
}

.todo-item.done .todo-title {
  color: var(--text-muted);
  text-decoration: line-through;
}

.todo-check {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  cursor: pointer;
}

.todo-title {
  font-size: 13px;
  font-weight: 600;
  line-height: 1.35;
}

.todo-meta {
  display: flex;
  align-items: center;
  gap: 6px;
  padding-left: 22px;
}

.todo-priority {
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 700;
}

.priority-high {
  background: #fee2e2;
  color: #b91c1c;
}

.priority-medium {
  background: #fef3c7;
  color: #b45309;
}

.priority-low {
  background: #e0f2fe;
  color: #0369a1;
}

.todo-due {
  font-size: 11px;
  color: var(--text-muted);
}

.todo-remove {
  margin-left: auto;
  border: none;
  background: transparent;
  color: var(--text-muted);
  font-size: 16px;
  line-height: 1;
}

.todo-remove:hover {
  color: #b91c1c;
}

.todo-error {
  margin: 0;
  padding: 6px 8px;
  border-radius: 8px;
  background: #fee2e2;
  color: #b91c1c;
  font-size: 11px;
}

.todo-empty {
  margin: 0;
  font-size: 13px;
  color: var(--text-muted);
}
</style>
