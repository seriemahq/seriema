import type { FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type User } from '../api'
import { ErrorText, Field } from '../components/Field'
import { Gate } from '../components/Gate'

export function Setup({ onUser }: { onUser: (u: User) => void }) {
  const { t, i18n } = useTranslation()
  const { error, run } = useAsync()
  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = Object.fromEntries(new FormData(e.currentTarget))
    void run(async () => onUser(await api<User>('POST', '/setup', {
      ...form, language: i18n.language, timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
    })))
  }
  return (
    <Gate title={t('setup.title')}>
      <form onSubmit={submit}>
        <Field label={t('field.name')} name="name" />
        <Field label={t('field.email')} name="email" type="email" />
        <Field label={t('field.password')} name="password" type="password" minLength={10} />
        <button>{t('setup.submit')}</button>
      </form>
      <ErrorText code={error} />
    </Gate>
  )
}
