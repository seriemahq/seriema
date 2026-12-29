import type { Shift } from './api'

export function byDay(shifts: Shift[], from: Date, days: number) {
  return Array.from({ length: days }, (_, i) => {
    const day = new Date(from.getFullYear(), from.getMonth(), from.getDate() + i)
    const next = new Date(from.getFullYear(), from.getMonth(), from.getDate() + i + 1)
    const length = next.getTime() - day.getTime() // 23 or 25 hours on DST days
    const parts = shifts.flatMap((shift) => {
      const start = Math.max(Date.parse(shift.start), day.getTime())
      const end = Math.min(Date.parse(shift.end), next.getTime())
      return end > start
        ? [{ shift, left: ((start - day.getTime()) / length) * 100, width: ((end - start) / length) * 100 }]
        : []
    })
    return { day, parts }
  })
}

/** A stable colour per person. UUIDv7 ids share a prefix, so hash every character. */
export const color = (id: string) =>
  `hsl(${[...id].reduce((hue, c) => (hue * 31 + c.charCodeAt(0)) % 360, 0)} 55% 40%)`
