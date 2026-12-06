/**
 * Тип виджета. Закрытый список — не ограничение, а точка расширения:
 * новый виджет = новый файл + одна строка в реестре (см. widgetRegistry.ts).
 */
export type WidgetType = 'todo' | 'habits' | 'calendar' | 'notes' | 'stats' | 'timer'

export interface Rect {
  x: number
  y: number
  width: number
  height: number
}

export interface WidgetInstance {
  id: string
  type: WidgetType
  rect: Rect
  zIndex: number
  /**
   * Для виджета «Список дел» — какой список он показывает.
   * null означает «виджету список не нужен» (заметки, привычки, календарь).
   */
  listId: string | null
}

export interface Workspace {
  id: string
  name: string
  description: string
  accentColor: string
}
