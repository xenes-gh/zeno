/**
 * Привычка.
 *
 * В Blazor-версии кроме `CompletedDates` было поле `Days[7]`, которое всегда
 * обнулялось и нигде не читалось. Здесь его нет: история хранится один раз,
 * списком дат в формате 'YYYY-MM-DD'.
 */
export interface Habit {
  id: string
  title: string
  targetPerWeek: number
  completedDates: string[]
}
