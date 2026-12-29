import { useTranslation } from 'react-i18next'
import { api, useAsync, type User } from '../api'
import { languages } from '../i18n'
import { themes } from '../theme'
import { useTheme } from '../useTheme'
import { Icon } from './Icon'
import { Select } from './Select'

const icons = { light: 'sun', system: 'monitor', dark: 'moon' } as const

/** Theme and language, one click away from any screen. */
export function QuickSettings({ me, onUser }: { me: User; onUser: (u: User) => void }) {
  const { t } = useTranslation()
  const { run } = useAsync()
  const [theme, setTheme] = useTheme()
  const language = (next: string) => void run(async () =>
    onUser(await api<User>('PATCH', '/me', { name: me.name, timezone: me.timezone, language: next })))
  return (
    <div className="quick">
      <div className="quick-theme" role="group" aria-label={t('quick.theme')}>
        {themes.map((name) => (
          <button key={name} type="button" aria-pressed={name === theme} aria-label={t(`theme.${name}`)}
            title={t(`theme.${name}`)} onClick={() => setTheme(name)}><Icon name={icons[name]} /></button>
        ))}
      </div>
      <Select hideLabel label={t('quick.language')} value={me.language} onChange={language}
        options={languages.map((l) => ({ value: l.code, label: l.name }))} />
    </div>
  )
}
