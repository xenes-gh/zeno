import type { Component } from 'vue'
import type { WidgetType } from '@/entities/workspace'
import CalendarWidget from '@/features/widgets/CalendarWidget.vue'
import FocusTimerWidget from '@/features/widgets/FocusTimerWidget.vue'
import StatisticsWidget from '@/features/widgets/StatisticsWidget.vue'
import HabitsWidget from '@/features/widgets/HabitsWidget.vue'
import NotesWidget from '@/features/widgets/NotesWidget.vue'
import TodoWidget from '@/features/widgets/TodoWidget.vue'

/**
 * Реестр: тип виджета → его компонент.
 *
 * В Blazor-версии это был один `@switch` на 15 ветвей внутри WidgetRenderer.razor,
 * который приходилось править при каждом новом виджете. Здесь канвас вообще
 * не знает про конкретные виджеты: новый тип = новый файл + строка ниже.
 */
const widgetComponents: Record<WidgetType, Component> = {
  todo: TodoWidget,
  habits: HabitsWidget,
  calendar: CalendarWidget,
  notes: NotesWidget,
  timer: FocusTimerWidget,
  stats: StatisticsWidget,
}

export function resolveWidgetComponent(type: WidgetType): Component {
  return widgetComponents[type]
}
