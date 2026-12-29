import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type User } from '../api'
import { ErrorText, Field } from '../components/Field'
import { Notifications } from '../components/Notifications'
import { Select } from '../components/Select'
import { languages } from '../i18n'
import { Sessions } from '../components/Sessions'
import { Subscriptions } from '../components/Subscriptions'
import { themes } from '../theme'
import { useTheme } from '../useTheme'

export function Profile({ me, onUser }: { me: User; onUser: (u: User) => void }) {
  const { t } = useTranslation()
  const { error, run } = useAsync()
  const [saved, setSaved] = useState(false)
  const [theme, setTheme] = useTheme()
  const [link, setLink] = useState('')

  async function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setSaved(false)
    const body = Object.fromEntries(new FormData(e.currentTarget))
    setSaved(await run(async () => onUser(await api<User>('PATCH', '/me', body))))
  }
  async function password(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setSaved(false)
    const form = e.currentTarget
    const ok = await run(() => api('PUT', '/me/password', Object.fromEntries(new FormData(form))))
    if (ok) form.reset()
    setSaved(ok)
  }

  return (
    <>
      <header className="page-head">
        <div>
          <h1>{t('nav.profile')}</h1>
          <p>{me.email}</p>
        </div>
      </header>
      <ErrorText code={error} />
      {saved && <p role="status" className="saved">{t('profile.saved')}</p>}
      <section className="section">
        <h2>{t('profile.preferences')}</h2>
        <form key={me.language} onSubmit={(e) => void save(e)}>
          <Field label={t('field.name')} name="name" defaultValue={me.name} />
          <Select label={t('field.language')} name="language" defaultValue={me.language}
            options={languages.map((l) => ({ value: l.code, label: l.name }))} />
          <Select label={t('field.timezone')} name="timezone" defaultValue={me.timezone}
            options={[...new Set(['UTC', me.timezone, ...Intl.supportedValuesOf('timeZone')])].map((z) => ({ value: z, label: z }))} />
          <button>{t('action.save')}</button>
        </form>
        <div className="appearance">
          <span className="select-label">{t('profile.theme')}</span>
          <div className="segmented" role="group" aria-label={t('profile.theme')}>
            {themes.map((name) => (
              <button key={name} type="button" aria-pressed={name === theme}
                onClick={() => setTheme(name)}>{t(`theme.${name}`)}</button>
            ))}
          </div>
        </div>
      </section>
      <Notifications />
      <section className="section">
        <h2>{t('profile.changePassword')}</h2>
        <form onSubmit={(e) => void password(e)}>
          <Field label={t('field.currentPassword')} name="current" type="password" />
          <Field label={t('field.newPassword')} name="new" type="password" minLength={10} />
          <button>{t('profile.changePassword')}</button>
        </form>
      </section>
      <section className="section">
        <h2>{t('calendar.title')}</h2>
        <Subscriptions />
        <form onSubmit={(e) => {
          e.preventDefault()
          void run(async () => setLink(location.origin + (await api<{ path: string }>('POST', '/me/calendar-token')).path))
        }}>
          <p>{t('calendar.hint')}</p>
          {link && <Field label={t('calendar.link')} value={link} readOnly onFocus={(e) => e.target.select()} />}
          <div className="row">
            <button>{t('calendar.create')}</button>
            <button type="button" className="quiet"
              onClick={() => void run(() => api('DELETE', '/me/calendar-token')).then((ok) => ok && setLink(''))}>
              {t('calendar.revoke')}
            </button>
          </div>
        </form>
      </section>
      <Sessions />
    </>
  )
}
