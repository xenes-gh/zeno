export interface CalendarEvent {
  id: string
  title: string
  /** ISO-строка момента начала. */
  startsAt: string
  durationMinutes: number
  isAllDay: boolean
}
