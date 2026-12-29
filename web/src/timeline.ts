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

export const views = ['week', 'fortnight', 'month'] as const
export type View = (typeof views)[number]

const addDays = (d: Date, n: number) => new Date(d.getFullYear(), d.getMonth(), d.getDate() + n)

/** The days a view shows around anchor. firstDay is 0 for Sunday, 1 for Monday. */
export function period(view: View, anchor: Date, firstDay: number) {
  if (view === 'fortnight') return { from: addDays(anchor, 0), days: 14 }
  const back = (d: Date) => (d.getDay() - firstDay + 7) % 7
  if (view === 'week') return { from: addDays(anchor, -back(anchor)), days: 7 }
  const first = new Date(anchor.getFullYear(), anchor.getMonth(), 1)
  const length = new Date(anchor.getFullYear(), anchor.getMonth() + 1, 0).getDate()
  return { from: addDays(first, -back(first)), days: Math.ceil((back(first) + length) / 7) * 7 }
}

/** The anchor one period before (-1) or after (1). */
export function step(view: View, anchor: Date, by: 1 | -1) {
  if (view === 'month') return new Date(anchor.getFullYear(), anchor.getMonth() + by, 1)
  return addDays(anchor, by * (view === 'week' ? 7 : 14))
}
