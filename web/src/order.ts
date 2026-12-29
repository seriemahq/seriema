/** A copy of list with the item at from moved to to; out of range changes nothing. */
export function move<T>(list: T[], from: number, to: number): T[] {
  const next = [...list]
  if (to < 0 || to >= list.length) return next
  next.splice(to, 0, ...next.splice(from, 1))
  return next
}
