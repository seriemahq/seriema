import { expect, test } from 'vitest'
import { alertLinks } from './links'

test('finds playbooks and graphs, and never links anything but web addresses', () => {
  const got = alertLinks({
    sourceUrl: 'https://prom.test/graph',
    annotations: { runbook_url: 'https://wiki.test/a', playbook: 'javascript:alert(1)', panel_url: 'https://g.test/p',
      dashboard_url: 'https://g.test/p', summary: 'https://not.a/link-field' },
  })
  expect(got.playbook.map((l) => l.url)).toEqual(['https://wiki.test/a'])
  expect(got.graph.map((l) => l.url)).toEqual(['https://g.test/p', 'https://prom.test/graph'])
  expect([...got.used].sort()).toEqual(['dashboard_url', 'panel_url', 'runbook_url'])
})
