export type KeyKind = 'alertmanager' | 'grafana' | 'generic'

/** What to paste into the tool that will send alerts. */
export function snippet(kind: KeyKind, base: string, key: string): string {
  const url = `${base.replace(/\/+$/, '')}/api/ingest/${kind}`
  if (kind === 'alertmanager') {
    return `receivers:
  - name: seriema
    webhook_configs:
      - url: ${url}
        send_resolved: true
        http_config:
          authorization:
            credentials: ${key}`
  }
  if (kind === 'grafana') {
    return `Contact point: Webhook
URL: ${url}
Authorization Header - Scheme: Bearer
Authorization Header - Credentials: ${key}`
  }
  return `curl -X POST ${url} \\
  -H 'Authorization: Bearer ${key}' \\
  -d '{"status":"firing","dedupKey":"test","title":"Test alert","priority":3}'`
}
