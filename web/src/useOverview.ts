import { useEffect, useState } from 'react'
import { useLocation } from 'react-router-dom'
import { api } from './api'

export type SetupStep = { key: string; done: boolean; optional: boolean; missing: { id: string; name: string }[] }

/** What is left to configure. Only administrators may ask; it is read again on each screen. */
export function useOverview(enabled: boolean) {
  const { pathname } = useLocation()
  const [steps, setSteps] = useState<SetupStep[]>()
  useEffect(() => {
    if (!enabled) return
    void api<{ steps: SetupStep[] }>('GET', '/overview').then((r) => setSteps(r.steps)).catch(() => setSteps(undefined))
  }, [enabled, pathname])
  return steps
}
