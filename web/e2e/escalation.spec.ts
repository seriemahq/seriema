import { createHmac } from 'node:crypto'
import { createServer } from 'node:http'
import { expect, test } from '@playwright/test'

test('a manual alert reaches the webhook and can be acknowledged', async ({ page }) => {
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

test('an alert shows how to fix it and takes comments', async ({ page }) => {
  const H = { 'X-Requested-With': 'seriema' }
  await page.request.post('/api/login', { headers: H, data: { email: 'ana@seriema.test', password: 'test-password-1' } })
  const services = await (await page.request.get('/api/services')).json()
  const { id } = await (await page.request.post('/api/alerts', { headers: H, data: {
    serviceId: services[0].id, title: 'ComPlaybook', priority: 2, playbookUrl: 'https://wiki.example/disco',
  } })).json()
  await page.goto(`/alerts/${id}`)
  await expect(page.getByRole('region', { name: 'Playbook de correção' }).getByRole('link')).toHaveAttribute('href', 'https://wiki.example/disco')
  await expect(page.getByRole('region', { name: 'Gráficos' })).toContainText('dashboard_url')
  await page.getByRole('textbox', { name: 'Comentário' }).fill('Limpei o disco, ver https://grafana.example/d/1')
  await page.getByRole('button', { name: 'Comentar' }).click()
  await expect(page.getByText('Ana comentou')).toBeVisible()
  await expect(page.getByRole('link', { name: 'https://grafana.example/d/1' })).toBeVisible()
  await expect(page.getByRole('textbox', { name: 'Comentário' })).toHaveValue('')
})

test('the link in a message acknowledges without signing in', async ({ page, browser }) => {
  test.skip(!process.env.SERIEMA_E2E_KEY, 'needs the key of the test install')
  const H = { 'X-Requested-With': 'seriema' }
  await page.request.post('/api/login', { headers: H, data: { email: 'ana@seriema.test', password: 'test-password-1' } })
  const me = await (await page.request.get('/api/me')).json()
  const services = await (await page.request.get('/api/services/names')).json()
  const { id } = await (await page.request.post('/api/alerts', { headers: H, data: { serviceId: services[0].id, title: 'PeloLink', priority: 2 } })).json()
  // Signed the way the server does it, with the key of the test install.
  const key = createHmac('sha256', Buffer.from(process.env.SERIEMA_E2E_KEY!, 'base64')).update('seriema ack link').digest()
  const payload = Buffer.from(`${id}|${me.id}|${Math.floor(Date.now() / 1000) + 3600}`).toString('base64url')
  const token = `${payload}.${createHmac('sha256', key).update(payload).digest('base64url')}`

  const anonymous = await (await browser.newContext()).newPage()
  await anonymous.goto(`/a/${token}`)
  await expect(anonymous.getByRole('heading', { name: 'PeloLink' })).toBeVisible()
  await anonymous.getByRole('button', { name: 'Reconhecer' }).click()
  await expect(anonymous.getByRole('main')).toContainText('Reconhecido')
  await expect(anonymous.getByRole('button', { name: 'Reconhecer' })).toBeHidden()
  await anonymous.screenshot({ path: 'test-results/ack-link.png' })
})

test('a heartbeat, maintenance and acknowledging several alerts', async ({ page }) => {
  const H = { 'X-Requested-With': 'seriema' }
  await page.request.post('/api/login', { headers: H, data: { email: 'ana@seriema.test', password: 'test-password-1' } })
  const services = await (await page.request.get('/api/services')).json()
  const name = services[0].name as string

  await page.goto('/settings/integrations')
  const card = page.getByRole('article', { name })
  await card.getByRole('button', { name: 'Novo heartbeat' }).click()
  await page.getByRole('textbox', { name: 'Nome' }).fill('backup')
  await page.getByRole('button', { name: 'Criar heartbeat' }).click()
  const command = await page.getByRole('dialog').locator('pre').innerText()
  expect(command).toContain('/api/heartbeat/hb_')
  await page.request.get(command.split(' ').at(-1)!)
  await page.reload()
  await expect(card.getByRole('list', { name: 'Heartbeats' })).toContainText('Batendo')

  await card.getByRole('combobox', { name: 'Modo manutenção' }).click()
  await page.getByRole('option', { name: 'Por 1 hora' }).click()
  await expect(card).toContainText('ninguém é avisado')

  for (const title of ['Um', 'Dois']) {
    await page.request.post('/api/alerts', { headers: H, data: { serviceId: services[0].id, title, priority: 3 } })
  }
  await page.goto('/alerts')
  await page.getByRole('checkbox', { name: 'Selecionar Um' }).check()
  await page.getByRole('checkbox', { name: 'Selecionar Dois' }).check()
  await expect(page.getByText('2 selecionados')).toBeVisible()
  await page.getByRole('main').getByRole('button', { name: 'Fechar' }).click()
  await expect(page.getByRole('link', { name: 'Dois' })).toBeHidden()
})

test('a schedule takes a temporary period, a notice and a calendar address', async ({ page }) => {
  const H = { 'X-Requested-With': 'seriema' }
  await page.request.post('/api/login', { headers: H, data: { email: 'ana@seriema.test', password: 'test-password-1' } })
  const me = await (await page.request.get('/api/me')).json()
  const team = await (await page.request.post('/api/teams', { headers: H, data: { name: 'Cobertura' } })).json()
  await page.request.post(`/api/teams/${team.id}/members`, { headers: H, data: { members: [{ userId: me.id, role: 'manager' }] } })
  const sc = await (await page.request.post(`/api/teams/${team.id}/schedules`, { headers: H, data: {
    name: 'Feriados', timezone: 'UTC',
    layers: [{ participants: [me.id], start: '2020-01-01T09:00', rotation: { kind: 'monthly' } }] } })).json()

  await page.goto(`/schedules/${sc.id}/overrides`)
  await page.getByRole('button', { name: 'Nova escala temporária' }).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByLabel('Início').fill('2030-01-01T00:00')
  await dialog.getByLabel('Fim').fill('2030-01-03T00:00')
  await dialog.getByRole('button', { name: 'Adicionar', exact: true }).click()
  await expect(dialog).toBeHidden()
  await expect(page.getByRole('region', { name: 'Escalas temporárias' }).getByRole('listitem')).toContainText('Ana')

  await page.goto(`/schedules/${sc.id}/notices`)
  await page.getByRole('button', { name: 'Adicionar aviso' }).click()
  await expect(page.getByRole('region', { name: 'Anunciar quem está de plantão' }).getByRole('listitem')).toContainText('A cada troca')

  await page.goto(`/schedules/${sc.id}`)
  await page.getByRole('button', { name: 'Assinar' }).click()
  await page.getByRole('button', { name: 'Criar endereço' }).click()
  const link = await page.getByRole('dialog').locator('code').innerText()
  expect(await (await page.request.get(link)).text()).toContain('BEGIN:VALARM')
  await page.goto('/profile')
  await expect(page.getByRole('main')).toContainText('Feriados')
})

test('a service takes labels, becomes a favorite and is found by label', async ({ page }) => {
  const H = { 'X-Requested-With': 'seriema' }
  await page.request.post('/api/login', { headers: H, data: { email: 'ana@seriema.test', password: 'test-password-1' } })
  const services = await (await page.request.get('/api/services')).json()
  const name = services[0].name as string
  await page.goto('/settings/integrations')
  const card = page.getByRole('article', { name })
  await card.getByRole('button', { name: 'Labels' }).click()
  await page.getByRole('dialog').getByRole('textbox').fill('camada=critica')
  await page.getByRole('dialog').getByRole('button', { name: 'Salvar' }).click()
  await expect(card).toContainText('critica')
  await card.getByRole('button', { name: `Favoritar ${name}` }).click()
  await expect(card.getByRole('button', { name: `Tirar ${name} dos favoritos` })).toBeVisible()
  await page.getByRole('searchbox', { name: 'Buscar por nome ou label' }).fill('camada=critica')
  await expect(page.getByRole('article')).toHaveCount(1)
})

test('access, message log, sessions and the export are there', async ({ page }) => {
  const H = { 'X-Requested-With': 'seriema' }
  await page.request.post('/api/login', { headers: H, data: { email: 'ana@seriema.test', password: 'test-password-1' } })

  await page.goto('/settings/access')
  await expect(page.getByRole('switch', { name: 'Entrar com e-mail e senha' })).toBeDisabled()
  await expect(page.getByRole('region', { name: 'GitHub' })).toContainText('/api/auth/github/callback')

  await page.goto('/settings/messages')
  await expect(page.getByRole('searchbox', { name: 'Buscar pessoa, endereço ou alerta' })).toBeVisible()

  await page.goto('/profile')
  await expect(page.getByRole('region', { name: 'Sessões ativas' })).toContainText('Esta sessão')

  await page.goto('/overview')
  await expect(page.getByRole('link', { name: 'Baixar em CSV' })).toBeVisible()
  const csv = await page.request.get('/api/report.csv?days=30')
  expect(await csv.text()).toContain('id,service,team,title')
})
