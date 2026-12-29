import { describe, expect, it } from 'vitest'
import { byDay } from './timeline'

const at = (day: number, hour: number) => new Date(2027, 0, day, hour).toISOString()

describe('byDay', () => {
  it('cuts a shift at midnight and places each piece in its day', () => {
    const rows = byDay([{ start: at(4, 12), end: at(5, 6), users: [] }], new Date(2027, 0, 4), 3)
    expect(rows.map((r) => r.parts.map((p) => [p.left, p.width]))).toEqual([[[50, 50]], [[0, 25]], []])
  })
})
