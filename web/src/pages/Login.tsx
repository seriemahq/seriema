import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type User } from '../api'
import { ErrorText, Field } from '../components/Field'
import { Gate } from '../components/Gate'

type Ways = { passwordLogin: boolean; sso: { kind: string; name: string }[] }

export function Login({ onUser }: { onUser: (u: User) => void }) {
  const { t } = useTranslation()
  const { error, run } = useAsync()
  const [ways, setWays] = useState<Ways>({ passwordLogin: true, sso: [] })
  const failed = new URLSearchParams(window.location.search).get('sso_error')
  useEffect(() => { void run(async () => setWays(await api<Ways>('GET', '/status'))) }, [])
  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = Object.fromEntries(new FormData(e.currentTarget))
    void run(async () => onUser(await api<User>('POST', '/login', form)))
  }
  return (
    <Gate title={t('login.title')}>
      {ways.passwordLogin && (
        <form onSubmit={submit}>
          <Field label={t('field.email')} name="email" type="email" />
          <Field label={t('field.password')} name="password" type="password" />
          <button>{t('login.submit')}</button>
        </form>
      )}
      {ways.sso?.map((w) => (
        <a key={w.kind} className="button sso" href={`/api/auth/${w.kind}/start`}>
          {t('login.with', { name: w.name || (w.kind === 'github' ? 'GitHub' : 'SSO') })}
        </a>
      ))}
      <ErrorText code={error || failed || ''} />
    </Gate>
  )
}
