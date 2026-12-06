/** Дата в формате 'YYYY-MM-DD' в локальной зоне браузера. */
export function toDateKey(date: Date): string {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

export function todayKey(): string {
  return toDateKey(new Date())
}

/** Понедельник..воскресенье недели, в которую попадает reference. */
export function getWeekDateKeys(reference: Date = new Date()): string[] {
  const monday = new Date(reference)
  const daysSinceMonday = (monday.getDay() + 6) % 7
  monday.setDate(monday.getDate() - daysSinceMonday)

  return Array.from({ length: 7 }, (_, offset) => {
    const day = new Date(monday)
    day.setDate(monday.getDate() + offset)
    return toDateKey(day)
  })
}

export const WEEK_DAY_LABELS = ['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Вс']

export function formatTime(isoDate: string): string {
  return new Date(isoDate).toLocaleTimeString('ru-RU', {
    hour: '2-digit',
    minute: '2-digit',
  })
}

/** «15.11» из 'YYYY-MM-DD'. Разбор строки, а не Date: дата не должна сдвигаться часовым поясом. */
export function formatDateKeyShort(dateKey: string): string {
  const [, month, day] = dateKey.split('-')
  return `${day}.${month}`
}

/** «Сегодня» / «Завтра» / «16.11» — подпись дня для событий. */
export function formatDayLabel(isoDate: string): string {
  const target = new Date(isoDate)
  const today = new Date()
  const millisecondsInDay = 24 * 60 * 60 * 1000
  const dayDifference = Math.round(
    (new Date(target.getFullYear(), target.getMonth(), target.getDate()).getTime() -
      new Date(today.getFullYear(), today.getMonth(), today.getDate()).getTime()) /
      millisecondsInDay,
  )

  if (dayDifference === 0) return 'Сегодня'
  if (dayDifference === 1) return 'Завтра'

  return target.toLocaleDateString('ru-RU', { day: '2-digit', month: '2-digit' })
}
