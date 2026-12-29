import { describe, expect, it } from 'vitest'
import { arrange, merge, spread } from './board'

describe('board', () => {
  it('orders by the saved list and appends what is new', () => {
    const ids = arrange([{ id: 'a' }, { id: 'b' }, { id: 'c' }], ['c', 'gone', 'a']).map((x) => x.id)
    expect(ids).toEqual(['c', 'a', 'b'])
  })
  it('reorders the visible ones without moving the hidden', () => {
    expect(merge(['a', 'hidden', 'b', 'c'], ['c', 'a', 'b'])).toEqual(['c', 'hidden', 'a', 'b'])
  })
  it('lays shifts across the whole range', () => {
    const at = (day: number, hour = 0) => new Date(2027, 0, day, hour)
    const shift = (start: Date, end: Date) => ({ start: start.toISOString(), end: end.toISOString(), users: [] })
    const parts = spread([shift(at(1), at(5)), shift(at(5), at(20))], at(4), at(8))
    expect(parts.map((p) => [p.left, p.width])).toEqual([[0, 25], [25, 75]])
  })
})
