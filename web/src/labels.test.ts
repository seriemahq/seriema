import { expect, test } from 'vitest'
import { parseLabels, printLabels } from './labels'

test('labels are read one per line and written back', () => {
  const read = parseLabels(' env = prod \n\nurl=https://x?a=b\nbare')
  expect(read).toEqual({ env: 'prod', url: 'https://x?a=b', bare: '' })
  expect(printLabels({ env: 'prod' })).toBe('env=prod')
})
