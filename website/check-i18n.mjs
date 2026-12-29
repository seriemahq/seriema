import { existsSync, readdirSync } from 'node:fs'

const pages = readdirSync('docs', { recursive: true }).filter((f) => /\.mdx?$/.test(f))
for (const lang of readdirSync('i18n')) {
  for (const page of pages) {
    if (!existsSync(`i18n/${lang}/docusaurus-plugin-content-docs/current/${page}`)) {
      console.log(`::warning::docs not translated to ${lang}: ${page}`)
    }
  }
}
