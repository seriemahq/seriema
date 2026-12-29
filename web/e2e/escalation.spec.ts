import { createServer } from 'node:http'
import { expect, test } from '@playwright/test'

test('a manual alert reaches the webhook and the link acknowledges it', async ({ page }) => {
  const got: { subject: string; text: string }[] = []
  const hook = createServer((req, res) => {
    let body = ''
    req.on('data', (c) => (body += c))
    req.on('end', () => { got.push(JSON.parse(body)); res.end() })
  })
  await new Promise<void>((done) => hook.listen(9911, '0.0.0.0', done))
  const H = { 'X-Requested-With': 'seriema' }
  const req = page.request
  await req.post('/api/login', { headers: H, data: { email: 'ana@seriema.test', password: 'test-password-1' } })
  const me = await (await req.get('/api/me')).json()
  // The previous spec leaves the account in Spanish.
  await req.patch('/api/me', { headers: H, data: { name: me.name, language: 'pt-BR', timezone: me.timezone } })
  await req.put('/api/settings', { headers: H, data: { organization: 'e2e', publicUrl: process.env.SERIEMA_E2E_URL ?? 'http://localhost:8080', language: 'pt-BR', timezone: 'UTC', emailProvider: '' } })
  await req.put('/api/providers/webhook', { headers: H, data: { enabled: true, config: { url: 'http://host.docker.internal:9911/' }, secret: 'k' } })
  const team = await (await req.post('/api/teams', { headers: H, data: { name: 'Escalonamento' } })).json()
  const svc = await (await req.post('/api/services', { headers: H, data: { teamId: team.id, name: 'api' } })).json()
  const policy = await (await req.post(`/api/teams/${team.id}/policies`, { headers: H, data: {
    name: 'p', repeat: 0, steps: [{ waitMinutes: 5, targets: [{ kind: 'user', id: me.id }, { kind: 'channel', provider: 'webhook' }] }] } })).json()
  await req.put(`/api/services/${svc.id}/policy`, { headers: H, data: { policyId: policy.id } })
  await req.post('/api/alerts', { headers: H, data: { serviceId: svc.id, title: 'BancoFora', priority: 1 } })

  await expect.poll(() => got.length, { timeout: 30_000 }).toBeGreaterThan(0)
  expect(got[0].subject).toContain('BancoFora')
  expect(got[0].text).toContain('/alerts/')
  await page.goto('/alerts')
  await page.getByRole('link', { name: 'BancoFora' }).click()
  await expect(page.getByRole('main')).toContainText('Avisos')
  await page.getByRole('button', { name: 'Reconhecer' }).click()
  await expect(page.getByRole('main')).toContainText('Reconhecido')
  hook.close()
})
