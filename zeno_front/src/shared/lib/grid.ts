import type { Rect } from '@/entities/workspace'

/** Шаг сетки канваса в пикселях. Одно место правды вместо числа по файлам. */
export const GRID_SIZE = 20

export const MIN_WIDGET_WIDTH = 240
export const MIN_WIDGET_HEIGHT = 160

export function snapToGrid(value: number): number {
  return Math.round(value / GRID_SIZE) * GRID_SIZE
}

export function snapRect(rect: Rect): Rect {
  return {
    x: Math.max(0, snapToGrid(rect.x)),
    y: Math.max(0, snapToGrid(rect.y)),
    width: snapToGrid(rect.width),
    height: snapToGrid(rect.height),
  }
}

export function clampSize(rect: Rect): Rect {
  return {
    ...rect,
    width: Math.max(MIN_WIDGET_WIDTH, rect.width),
    height: Math.max(MIN_WIDGET_HEIGHT, rect.height),
  }
}
