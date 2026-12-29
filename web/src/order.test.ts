import { describe, expect, it } from 'vitest'
import { move } from './order'

describe('move', () => {
  const list = ['a', 'b', 'c']
  it('takes an item to another position', () => {
    expect(move(list, 2, 0)).toEqual(['c', 'a', 'b'])
    expect(move(list, 0, 1)).toEqual(['b', 'a', 'c'])
  })
  it('stays inside the list and leaves the input alone', () => {
    expect(move(list, 0, -1)).toEqual(list)
    expect(move(list, 2, 9)).toEqual(list)
    expect(list).toEqual(['a', 'b', 'c'])
  })
})
