import { useState } from 'react'

export type User = { id: number; name: string; email: string; role: 'admin' | 'member'; language: string; timezone: string; active: boolean; teams?: string[] }
export type Team = { id: number; name: string; description: string }
export type Member = { userId: number; name: string; email: string; role: 'manager' | 'member' }

export class ApiError extends Error {
  code: string
  constructor(code: string) {
    super(code)
    this.code = code
  }
}

export async function api<T = void>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch('/api' + path, {
    method,
    headers: { 'X-Requested-With': 'seriema', 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
  if (res.status === 204) return undefined as T
  const data = await res.json().catch(() => null)
  if (!res.ok) throw new ApiError(data?.error?.code ?? 'internal')
  return data as T
}

/** Runs an action and keeps the error code to show it translated. */
export function useAsync() {
  const [error, setError] = useState('')
  async function run(action: () => Promise<unknown>) {
    setError('')
    try {
      await action()
      return true
    } catch (e) {
      setError(e instanceof ApiError ? e.code : 'internal')
      return false
    }
  }
  const clear = () => setError('')
  return { error, run, clear }
}

export type Rotation = { kind: 'daily' | 'weekly' | 'hours'; hours?: number }
export type Window = { days: number[]; from: number; to: number }
export type Layer = { participants: number[]; start: string; rotation: Rotation; restrictions?: Window[] }
export type Schedule = { id: number; teamId: number; teamName: string; name: string; timezone: string; layers: Layer[] }
export type PersonRef = { id: number; name: string }
export type Override = { id: number; kind: 'add' | 'remove' | 'replace'; userId: number; replacedUserId: number | null; startsAt: string; endsAt: string; createdBy: number | null }
export type Shift = { start: string; end: string; users: PersonRef[] }
export type OnCallEntry = { teamId: number; teamName: string; scheduleId: number; scheduleName: string; users: PersonRef[]; until: string | null }
