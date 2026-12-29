import { expect, test } from 'vitest'
import { duration } from './duration'

test('short readings of a length of time', () => {
  expect([45, 720, 3600, 11100, 187200].map(duration)).toEqual(['45 s', '12 min', '1 h', '3 h 5 min', '2 d 4 h'])
})
