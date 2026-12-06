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
    defaultSize: { width: 380, height: 380 },
  },
  {
    type: 'calendar',
    title: 'Ближайшие события',
    description: 'Месяц и события дня',
    defaultSize: { width: 400, height: 500 },
  },
  {
    type: 'notes',
    title: 'Заметки',
    description: 'Идеи и быстрые записи',
    defaultSize: { width: 360, height: 340 },
  },
  {
    type: 'timer',
    title: 'Фокус-таймер',
    description: 'Сессии фокуса и перерывы',
    defaultSize: { width: 320, height: 320 },
  },
  {
    type: 'stats',
    title: 'Статистика',
    description: 'Задачи, привычки и фокус',
    defaultSize: { width: 380, height: 420 },
  },
]

export function getWidgetCatalogEntry(type: WidgetType): WidgetCatalogEntry {
  const entry = widgetCatalog.find((item) => item.type === type)
  if (entry === undefined) {
    throw new Error(`Виджет с типом "${type}" не найден в каталоге`)
  }
  return entry
}
