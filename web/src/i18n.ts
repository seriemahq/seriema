import i18n from 'i18next'
import { initReactI18next } from 'react-i18next'

const files = import.meta.glob<Record<string, string>>('./locales/*.json', { eager: true, import: 'default' })
const resources = Object.fromEntries(Object.entries(files).map(([path, translation]) =>
  [path.slice('./locales/'.length, -'.json'.length), { translation }]))

export const languages = Object.entries(resources).map(([code, r]) => ({ code, name: r.translation['language.name'] }))

export function detect(preferred: readonly string[]): string {
  for (const tag of preferred) {
    const base = tag.split('-')[0]
    const hit = languages.find((l) => l.code === tag) ?? languages.find((l) => l.code.split('-')[0] === base)
    if (hit) return hit.code
  }
  return 'en'
}

i18n.on('languageChanged', (lng) => { document.documentElement.lang = lng })
void i18n.use(initReactI18next).init({
  resources, lng: detect(navigator.languages), fallbackLng: 'en',
  keySeparator: false, interpolation: { escapeValue: false },
})

export default i18n
