/** Первая буква заглавная — для подписей вроде «воскресенье» → «Воскресенье». */
export function capitalizeFirstLetter(text: string): string {
  if (text === '') return text

  return text.charAt(0).toUpperCase() + text.slice(1)
}
