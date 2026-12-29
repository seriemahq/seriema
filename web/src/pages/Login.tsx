import type { FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type User } from '../api'
import { ErrorText, Field } from '../components/Field'
import { Gate } from '../components/Gate'

export function Login({ onUser }: { onUser: (u: User) => void }) {
  const { t } = useTranslation()
  const { error, run } = useAsync()
  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = Object.fromEntries(new FormData(e.currentTarget))
    void run(async () => onUser(await api<User>('POST', '/login', form)))
  }
  return (
    <Gate title={t('login.title')}>
      <form onSubmit={submit}>
        <Field label={t('field.email')} name="email" type="email" />
        <Field label={t('field.password')} name="password" type="password" />
        <button>{t('login.submit')}</button>
      </form>
      <ErrorText code={error} />
    </Gate>
  )
}
