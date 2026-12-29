// @ts-check
import { unified } from '@astrojs/markdown-remark'
import starlight from '@astrojs/starlight'
import { defineConfig } from 'astro/config'

// The site is plain static files: `yarn build` writes them to dist/, which any web server or GitHub Pages can serve.
// Set SITE and BASE when it is not at the root of a domain, for example SITE=https://seriemahq.github.io BASE=/seriema.
const base = process.env.BASE?.replace(/\/+$/, '') || undefined

// Links in the pages are written as /en/guides/..., which Astro leaves alone: put the base in front of them.
function remarkBaseLinks() {
  const walk = (node) => {
    if ((node.type === 'link' || node.type === 'definition') && typeof node.url === 'string' && /^\/(?!\/)/.test(node.url)) {
      node.url = base + node.url
    }
    node.children?.forEach(walk)
  }
  return (tree) => base && walk(tree)
}

const group = (label, es, pt, directory) => ({ label, translations: { es, 'pt-BR': pt }, items: [{ autogenerate: { directory } }] })

export default defineConfig({
  site: process.env.SITE,
  base,
  markdown: { processor: unified({ remarkPlugins: [remarkBaseLinks] }) },
  integrations: [
    starlight({
      title: 'Seriema',
      description: 'Open source on-call: teams, schedules, escalation and alerts.',
      logo: { src: './src/assets/logo.svg' },
      favicon: '/favicon.svg',
      defaultLocale: 'en',
      // To add a language, list it here and add its folder under src/content/docs/.
      locales: {
        en: { label: 'English', lang: 'en' },
        es: { label: 'Español', lang: 'es' },
        'pt-br': { label: 'Português (Brasil)', lang: 'pt-BR' },
      },
      social: [{ icon: 'github', label: 'GitHub', href: 'https://github.com/seriemahq/seriema' }],
      sidebar: [
        group('Getting started', 'Primeros pasos', 'Primeiros passos', 'getting-started'),
        group('Guides', 'Guías', 'Guias', 'guides'),
        group('Operations', 'Operación', 'Operação', 'operations'),
        group('Reference', 'Referencia', 'Referência', 'reference'),
      ],
    }),
  ],
})
