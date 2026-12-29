import { describe, expect, it } from 'vitest'
import { filterPeople } from './filter'

const people = [
  { name: 'Diego Ríos', email: 'diego@x.test', role: 'member' as const },
  { name: 'Ana Souza', email: 'ana@x.test', role: 'admin' as const },
]
const names = (query: string, role: '' | 'admin' | 'member' = '') => filterPeople(people, query, role).map((p) => p.name)

describe('filterPeople', () => {
  it('keeps everyone when nothing is asked', () => expect(names('  ')).toHaveLength(2))
  it('matches the name ignoring case and accents', () => expect(names('RIOS')).toEqual(['Diego Ríos']))
  it('matches the e-mail', () => expect(names('ana@')).toEqual(['Ana Souza']))
  it('combines text and role', () => {
    expect(names('', 'admin')).toEqual(['Ana Souza'])
    expect(names('diego', 'admin')).toEqual([])
  })
})
