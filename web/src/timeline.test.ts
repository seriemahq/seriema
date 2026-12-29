import { describe, expect, it } from 'vitest'
import { byDay, period, step } from './timeline'

const at = (day: number, hour: number) => new Date(2027, 0, day, hour).toISOString()

describe('byDay', () => {
  it('cuts a shift at midnight and places each piece in its day', () => {
    const rows = byDay([{ start: at(4, 12), end: at(5, 6), users: [] }], new Date(2027, 0, 4), 3)
    expect(rows.map((r) => r.parts.map((p) => [p.left, p.width]))).toEqual([[[50, 50]], [[0, 25]], []])
  })
})

describe('period', () => {
  const day = (d: Date) => d.toLocaleDateString('en-CA')
  const wed = new Date(2027, 0, 6)

  it('starts a week on the given weekday', () => {
    expect([day(period('week', wed, 0).from), period('week', wed, 0).days]).toEqual(['2027-01-03', 7])
    expect(day(period('week', wed, 1).from)).toBe('2027-01-04')
  })
  it('keeps a fortnight anchored on the chosen day', () => {
    expect([day(period('fortnight', wed, 1).from), period('fortnight', wed, 1).days]).toEqual(['2027-01-06', 14])
  })
  it('covers whole weeks around a month', () => {
    const month = period('month', wed, 1) // January 2027 starts on a Friday
    expect([day(month.from), month.days]).toEqual(['2026-12-28', 35])
  })
  it('steps by one period without skipping short months', () => {
    expect(day(step('month', new Date(2027, 0, 31), 1))).toBe('2027-02-01')
    expect(day(step('week', wed, -1))).toBe('2026-12-30')
  })
})
