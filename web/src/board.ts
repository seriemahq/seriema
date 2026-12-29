import type { Shift } from './api'

/** How this browser shows the on-call board. */
export type Board = { order: string[]; hidden: string[]; collapsed: string[]; days: 7 | 14 }

const empty: Board = { order: [], hidden: [], collapsed: [], days: 7 }

export function loadBoard(): Board {
  try {
    return { ...empty, ...JSON.parse(localStorage.getItem('board') ?? '{}') }
  } catch {
    return empty
  }
}

export const saveBoard = (board: Board) => localStorage.setItem('board', JSON.stringify(board))

export function arrange<T extends { id: string }>(items: T[], order: string[]): T[] {
  const rank = (id: string) => {
    const i = order.indexOf(id)
    return i < 0 ? order.length : i
  }
  return [...items].sort((a, b) => rank(a.id) - rank(b.id))
}

/** Puts the visible ids, in their new order, into the places they held in all. */
export function merge(all: string[], visible: string[]) {
  const queue = [...visible]
  return all.map((id) => (visible.includes(id) ? queue.shift()! : id))
}

/** Each shift's position, in percent, across [from, until). */
export function spread(shifts: Shift[], from: Date, until: Date) {
  const total = until.getTime() - from.getTime()
  return shifts.flatMap((shift) => {
    const start = Math.max(Date.parse(shift.start), from.getTime())
    const end = Math.min(Date.parse(shift.end), until.getTime())
    return end > start
      ? [{ shift, left: ((start - from.getTime()) / total) * 100, width: ((end - start) / total) * 100 }]
      : []
  })
}
