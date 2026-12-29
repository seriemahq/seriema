import type { User } from './api'

const plain = (s: string) => s.normalize('NFD').replace(/\p{Diacritic}/gu, '').toLowerCase()

export function filterPeople<T extends Pick<User, 'name' | 'email' | 'role'>>(people: T[], query: string, role: User['role'] | '') {
  const q = plain(query.trim())
  return people.filter((p) => (!role || p.role === role) && (plain(p.name).includes(q) || plain(p.email).includes(q)))
}
