import { describe, expect, it } from 'vitest'

const files = import.meta.glob<Record<string, string>>('./locales/*.json', { eager: true, import: 'default' })
const en = files['./locales/en.json']

describe('locales', () => {
  it('includes the three official languages', () => {
    expect(Object.keys(files).sort()).toEqual(expect.arrayContaining(
      ['./locales/en.json', './locales/es.json', './locales/pt-BR.json']))
  })
  it.each(Object.entries(files))('%s has exactly the English keys, all filled', (_, messages) => {
    expect(Object.keys(messages).sort()).toEqual(Object.keys(en).sort())
    expect(Object.values(messages).filter((v) => !v.trim())).toEqual([])
  })
})
