export const plain = (s: string) => s.normalize('NFD').replace(/\p{Diacritic}/gu, '').toLowerCase()

export function filterPeople<R extends string, T extends { name: string; email: string; role: R }>(people: T[], query: string, role: R | '') {
  const q = plain(query.trim())
  return people.filter((p) => (!role || p.role === role) && (plain(p.name).includes(q) || plain(p.email).includes(q)))
}
