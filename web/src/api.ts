import { useState } from 'react'

export type User = { id: string; name: string; email: string; role: 'admin' | 'member'; language: string; timezone: string; active: boolean; teams?: string[] }
export type Team = { id: string; name: string; description: string }
export type Member = { userId: string; name: string; email: string; role: 'manager' | 'member' }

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

export type Rotation = { kind: 'daily' | 'weekly' | 'monthly' | 'hours'; hours?: number }
export type Window = { days: number[]; from: number; to: number }
export type Layer = { id?: string; participants: string[]; start: string; rotation: Rotation; restrictions?: Window[] }
export type Schedule = { id: string; teamId: string; teamName: string; name: string; timezone: string; layers: Layer[]; temporaries: Temporary[]; slackGroup: string }
export type Assignment = { userId: string; start: string; end: string }
export type Temporary = { id: string; startsAt: string; endsAt: string; shifts: Assignment[] }
export type PersonRef = { id: string; name: string }
export type Override = { id: string; kind: 'add' | 'remove' | 'replace'; userId: string; replacedUserId: string | null; startsAt: string; endsAt: string; createdBy: string | null }
export type Shift = { start: string; end: string; users: PersonRef[] }
export type OnCallEntry = { teamId: string; teamName: string; scheduleId: string; scheduleName: string; users: PersonRef[]; until: string | null; unreachable: string[] }

export type Report = {
  open: number; acked: number; created: number; ackSeconds: number | null; closeSeconds: number | null; escalated: number
  days: { date: string; count: number }[]; services: { name: string; team: string; count: number; open: number; ackSeconds: number | null; closeSeconds: number | null; escalated: number }[]
}

export type General = { organization: string; publicUrl: string; language: string; timezone: string; emailProvider: string; autoCloseDays: number; cleanupDays: number; requiredLabels: string; limits: Record<string, number> }
export type ProviderKind = 'slack' | 'telegram' | 'smtp' | 'resend' | 'discord' | 'rocketchat' | 'teams' | 'webhook' | 'twilio'
export type ProviderConfig = { host?: string; port?: number; tls?: string; user?: string; from?: string; url?: string; buttons?: boolean }
export type Provider = { kind: ProviderKind; enabled: boolean; config: ProviderConfig; hasSecret: boolean; hasAppToken: boolean; testedAt: string | null; lastError: string }

export type ContactKind = 'email' | 'telegram' | 'slack' | 'sms' | 'voice'
export type Contact = { id: string; kind: ContactKind; address: string; verified: boolean; stopped: boolean }
export type NotifyRule = { contactId: string; delayMinutes: number }
export type NotifySettings = { methods: Contact[]; rules: NotifyRule[]; notifyChanges: boolean }
export type Target = { kind: 'schedule' | 'rotation' | 'user' | 'channel'; id?: string; provider?: string; address?: string }
export type Step = { targets: Target[]; waitMinutes: number }
export type Policy = { id: string; teamId: string; name: string; repeat: number; steps: Step[] }
export type SentNotice = { userName: string; kind: 'alert' | 'change'; provider: string; status: 'pending' | 'sent' | 'failed' | 'canceled'; error: string; runAt: string; sentAt: string | null }

export type ApiKey = { id: string; name: string; kind: 'alertmanager' | 'grafana' | 'generic'; last4: string; createdAt: string; lastUsedAt: string | null }
export type Service = { id: string; teamId: string; teamName: string; name: string; description: string; keys: ApiKey[]; policyId: string | null; hasSchedule: boolean; maintenanceUntil: string | null; heartbeats: Heartbeat[]; brokenPolicy: boolean }
export type Heartbeat = { id: string; name: string; timeoutMinutes: number; last4: string; lastPingAt: string | null; down: boolean }

export type AlertStatus = 'open' | 'acked' | 'closed'
export type Alert = { id: string; serviceId: string; serviceName: string; teamId: string; teamName: string; title: string; details: string; sourceUrl: string; status: AlertStatus; priority: number; count: number; labels: Record<string, string>; annotations: Record<string, string>; createdAt: string; updatedAt: string; stepsRun: number; nextStepAt: string | null; exhausted: boolean; notifies: boolean; noiseReason: string; maintenanceUntil: string | null }
export type AlertEvent = { kind: 'opened' | 'acked' | 'closed' | 'resolved' | 'escalated' | 'skipped' | 'exhausted' | 'comment' | 'expired'; actorName: string; at: string; note?: string }
