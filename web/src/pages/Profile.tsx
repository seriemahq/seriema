import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type User } from '../api'
import { ErrorText, Field } from '../components/Field'
import { languages } from '../i18n'

export function Profile({ me, onUser }: { me: User; onUser: (u: User) => void }) {
  const { t } = useTranslation()
  const { error, run } = useAsync()
  const [saved, setSaved] = useState(false)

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
        <form onSubmit={(e) => void save(e)}>
          <Field label={t('field.name')} name="name" defaultValue={me.name} />
          <label>{t('field.language')}
            <select name="language" defaultValue={me.language}>
              {languages.map((l) => <option key={l.code} value={l.code}>{l.name}</option>)}
            </select>
          </label>
          <label>{t('field.timezone')}
            <select name="timezone" defaultValue={me.timezone}>
              {[...new Set(['UTC', me.timezone, ...Intl.supportedValuesOf('timeZone')])].map((z) =>
                <option key={z}>{z}</option>)}
            </select>
          </label>
          <button>{t('action.save')}</button>
        </form>
      </section>
      <section className="section">
        <h2>{t('profile.changePassword')}</h2>
        <form onSubmit={(e) => void password(e)}>
          <Field label={t('field.currentPassword')} name="current" type="password" />
          <Field label={t('field.newPassword')} name="new" type="password" minLength={10} />
          <button>{t('profile.changePassword')}</button>
        </form>
      </section>
    </>
  )
}
