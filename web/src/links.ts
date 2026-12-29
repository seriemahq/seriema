import type { Alert } from './api'

export type AlertLink = { label: string; url: string }

// Annotation names used by Prometheus rules, Grafana and people.
const playbooks = ['runbook_url', 'runbook', 'playbook_url', 'playbook']
const graphs = ['panel_url', 'panelURL', 'dashboard_url', 'dashboardURL', 'grafana_url', 'graph_url', 'dashboard', 'graph']

/** Only web addresses become links: annotations come from whoever sends the alert. */
export const isWeb = (s: string) => /^https?:\/\/\S+$/.test(s)

export function alertLinks(alert: Pick<Alert, 'annotations' | 'sourceUrl'>) {
  const seen = new Set<string>()
  const pick = (keys: string[]) => keys.flatMap((label) => {
    const url = alert.annotations[label]
    if (!url || !isWeb(url) || seen.has(url)) return []
    seen.add(url)
    return [{ label, url }]
  })
  const playbook = pick(playbooks)
  const graph = pick(graphs)
  if (alert.sourceUrl && !seen.has(alert.sourceUrl)) graph.push({ label: 'source', url: alert.sourceUrl })
  return { playbook, graph, used: new Set([...playbooks, ...graphs].filter((k) => seen.has(alert.annotations[k]))) }
}
