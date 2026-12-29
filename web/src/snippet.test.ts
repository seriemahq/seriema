import { describe, expect, it } from 'vitest'
import { snippet } from './snippet'

describe('snippet', () => {
  it.each(['alertmanager', 'grafana', 'generic'] as const)('%s points at its endpoint with the key', (kind) => {
    const text = snippet(kind, 'https://oncall.example.com/', 'srm_abc')
    expect(text).toContain(`https://oncall.example.com/api/ingest/${kind}`)
    expect(text).toContain('srm_abc')
  })
})
