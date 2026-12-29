import { defineConfig } from '@playwright/test'

export default defineConfig({
  testDir: './e2e',
  workers: 1, // the specs share one install
  use: { baseURL: process.env.SERIEMA_E2E_URL ?? 'http://localhost:8080', locale: 'pt-BR' },
})
