<script setup lang="ts">
import { computed } from 'vue'
import type { WidgetInstance } from '@/entities/workspace'
import { useWorkspaceStore } from '@/features/workspace/workspaceStore'

// Проп объявлен, чтобы конфигурация виджета приходила единообразно;
// этому виджету она пока не нужна.
defineProps<{ widget: WidgetInstance }>()
import { formatDayLabel } from '@/shared/lib/date'

const store = useWorkspaceStore()

const notes = computed(() => store.notes)

/** Общий читатель значения для input и textarea: браузер отдаёт Event, тип уточняем сами. */
function readValue(event: Event): string {
  return (event.target as HTMLInputElement | HTMLTextAreaElement).value
}

function addNote(): void {
  store.addNote('Новая заметка')
}
</script>

<template>
  <div class="notes">
    <div class="notes-toolbar">
      <span class="notes-count">Заметок: {{ notes.length }}</span>
      <button class="notes-add" type="button" @click="addNote">+ Заметка</button>
    </div>

    <article v-for="note in notes" :key="note.id" class="note">
      <div class="note-head">
        <input
          class="note-title"
          type="text"
          :value="note.title"
          aria-label="Заголовок заметки"
          @input="store.updateNote(note.id, { title: readValue($event) })"
        />
        <button class="note-remove" type="button" title="Удалить заметку" @click="store.removeNote(note.id)">
          ×
        </button>
      </div>

      <textarea
        class="note-text"
        rows="3"
        :value="note.text"
        placeholder="Текст заметки…"
        @input="store.updateNote(note.id, { text: readValue($event) })"
      />

      <span class="note-date">{{ formatDayLabel(note.updatedAt) }}</span>
    </article>

    <p v-if="notes.length === 0" class="notes-empty">Пока пусто — нажми «+ Заметка».</p>
  </div>
</template>

<style scoped>
.notes {
  display: flex;
  flex-direction: column;
  gap: 10px;
  height: 100%;
  overflow-y: auto;
}

.notes-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.notes-count {
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  color: var(--text-kicker);
}

.notes-add {
  min-height: 28px;
  padding: 0 10px;
  border: 1px solid var(--line-soft);
  border-radius: 8px;
  background: var(--surface-2);
  color: var(--accent-ink);
  font-size: 12px;
  font-weight: 700;
}

.notes-add:hover {
  border-color: var(--workspace-accent);
  background: var(--accent-soft);
}

.note {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 9px 10px;
  border: 1px solid var(--line-soft);
  border-radius: 12px;
  background: var(--surface-2);
}

.note-head {
  display: flex;
  align-items: center;
  gap: 6px;
}

.note-title {
  flex: 1;
  min-width: 0;
  padding: 2px 4px;
  border: 1px solid transparent;
  border-radius: 6px;
  background: transparent;
  color: var(--text-strong);
  font-size: 13px;
  font-weight: 700;
}

.note-title:hover,
.note-text:hover {
  border-color: var(--line-soft);
  background: #fff;
}

.note-title:focus,
.note-text:focus {
  outline: none;
  border-color: var(--workspace-accent);
  background: #fff;
  box-shadow: 0 0 0 3px var(--accent-soft);
}

.note-text {
  min-height: 54px;
  padding: 6px;
  border: 1px solid transparent;
  border-radius: 8px;
  background: transparent;
  color: var(--text-muted);
  font-family: inherit;
  font-size: 12px;
  line-height: 1.45;
  resize: vertical;
}

.note-remove {
  width: 22px;
  height: 22px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--text-muted);
  font-size: 15px;
  line-height: 1;
}

.note-remove:hover {
  background: #fee2e2;
  color: #b91c1c;
}

.note-date {
  font-size: 10px;
  color: var(--text-muted);
  text-align: right;
}

.notes-empty {
  margin: 0;
  font-size: 13px;
  color: var(--text-muted);
}
</style>
