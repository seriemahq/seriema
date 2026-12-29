import { expect, test } from '@playwright/test'

// Needs an empty database: docker compose down -v && docker compose up -d --build
test('setup, add a person, create a team, switch language', async ({ page }) => {
  await page.goto('/')
  await expect(page.getByRole('heading', { name: 'Crie o primeiro administrador' })).toBeVisible()
  await page.getByLabel('Nome').fill('Ana')
  await page.getByLabel('E-mail').fill('ana@seriema.test')
  await page.getByLabel('Senha').fill('test-password-1')
  await page.getByRole('button', { name: 'Criar conta' }).click()

  await page.getByRole('link', { name: 'Pessoas' }).click()
  await expect(page.getByRole('heading', { name: 'Pessoas', level: 1 })).toBeVisible()
  await page.getByLabel('Nome').fill('Bob')
  await page.getByLabel('E-mail').fill('bob@seriema.test')
  await page.getByLabel('Senha').fill('test-password-1')
  await page.getByRole('button', { name: 'Adicionar' }).click()
  await expect(page.getByRole('cell', { name: 'bob@seriema.test' })).toBeVisible()

  await page.getByRole('link', { name: 'Times' }).click()
  await expect(page.getByRole('heading', { name: 'Times', level: 1 })).toBeVisible()
  await page.getByLabel('Nome').fill('Plataforma')
  await page.getByRole('button', { name: 'Adicionar' }).click()
  await page.getByRole('link', { name: 'Plataforma' }).click()
  await expect(page.getByRole('heading', { name: 'Plataforma', level: 1 })).toBeVisible()
  await page.getByLabel('Adicionar membro').selectOption({ label: 'Bob' })
  await page.getByRole('button', { name: 'Adicionar' }).click()
  await expect(page.getByRole('cell', { name: 'Bob', exact: true })).toBeVisible()

  await page.getByRole('link', { name: 'Perfil' }).click()
  await expect(page.getByRole('heading', { name: 'Perfil', level: 1 })).toBeVisible()
  await page.getByLabel('Idioma').selectOption('es')
  await page.getByRole('button', { name: 'Salvar' }).first().click()
  await expect(page.getByRole('link', { name: 'Equipos' })).toBeVisible()
  await page.reload()
  await expect(page.getByRole('link', { name: 'Equipos' })).toBeVisible()
})
