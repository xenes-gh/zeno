import type { WidgetType } from '@/entities/workspace'

export interface WidgetCatalogEntry {
  type: WidgetType
  title: string
  description: string
  defaultSize: { width: number; height: number }
}

/**
 * Каталог виджетов: только метаданные, без компонентов.
 * Стора и раскладка используют каталог, рендер — реестр компонентов.
 */
export const widgetCatalog: WidgetCatalogEntry[] = [
  {
    type: 'todo',
    title: 'Список дел',
    description: 'Задачи и сроки',
    defaultSize: { width: 360, height: 360 },
  },
  {
    type: 'habits',
    title: 'Трекер привычек',
    description: 'Отметки по дням',
    defaultSize: { width: 380, height: 320 },
  },
  {
    type: 'calendar',
    title: 'Ближайшие события',
    description: 'Встречи и дедлайны',
    defaultSize: { width: 360, height: 280 },
  },
  {
    type: 'notes',
    title: 'Заметки',
    description: 'Идеи и быстрые записи',
    defaultSize: { width: 360, height: 340 },
  },
]

export function getWidgetCatalogEntry(type: WidgetType): WidgetCatalogEntry {
  const entry = widgetCatalog.find((item) => item.type === type)
  if (entry === undefined) {
    throw new Error(`Виджет с типом "${type}" не найден в каталоге`)
  }
  return entry
}
