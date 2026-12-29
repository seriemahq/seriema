import { defineConfig } from '@playwright/test'

export default defineConfig({
  testDir: './e2e',
  use: { baseURL: process.env.SERIEMA_E2E_URL ?? 'http://localhost:8080', locale: 'pt-BR' },
})
