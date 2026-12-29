// Fails when a page exists in one language and not in another.
import { readdirSync } from 'node:fs'

const root = 'src/content/docs'
const langs = readdirSync(root)
const pages = Object.fromEntries(langs.map((l) => [l, readdirSync(`${root}/${l}`, { recursive: true }).filter((f) => /\.mdx?$/.test(f))]))
const all = new Set(Object.values(pages).flat())
const missing = langs.flatMap((l) => [...all].filter((p) => !pages[l].includes(p)).map((p) => `${l}/${p}`))
if (missing.length) {
  console.error('Pages without translation:\n  ' + missing.join('\n  '))
  process.exit(1)
}
