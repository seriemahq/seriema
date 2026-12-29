import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync } from '../api'
import { ErrorText, Field } from './Field'

type Login = {
  kind: 'oidc' | 'github'; enabled: boolean; name: string; issuer: string; clientId: string; scopes: string
  newUsers: boolean; trustEmail: boolean; allowedDomains: string; allowedUsers: string; allowedOrgs: string
  nameClaim: string; emailClaim: string; hasSecret: boolean
}
type Data = { providers: Login[]; passwordLogin: boolean }

/** How people sign in: through other services, and with a password or not. */
export function Access() {
  const { t } = useTranslation()
  const { error, run } = useAsync()
  const [data, setData] = useState<Data>()
  const [base, setBase] = useState('')
  const load = () => run(async () => {
    setData(await api<Data>('GET', '/logins'))
    setBase((await api<{ publicUrl: string }>('GET', '/settings')).publicUrl)
  })
  useEffect(() => { void load() }, [])
  if (!data) return <ErrorText code={error} />
  const anyOn = data.providers.some((p) => p.enabled)
  return (
    <div className="settings">
      <ErrorText code={error} />
      {!base && <p className="warning">{t('access.noUrl')}</p>}
      <section className="section">
        <h2>{t('access.password')}</h2>
        <label className="switch">
          {t('access.passwordForm')}
          <input type="checkbox" role="switch" checked={data.passwordLogin} disabled={!anyOn}
            onChange={(e) => void run(() => api('PUT', '/password-login', { on: e.target.checked })).then(load)} />
        </label>
        <p className="hint">{t('access.passwordHint')}</p>
        <code className="secret">seriema password-login on</code>
      </section>
      {data.providers.map((p) => <Provider key={p.kind} login={p} base={base} onSaved={load} />)}
    </div>
  )
}

function Provider({ login, base, onSaved }: { login: Login; base: string; onSaved: () => Promise<unknown> }) {
  const { t } = useTranslation()
  const { error, run } = useAsync()
  const [saved, setSaved] = useState(false)
  const [on, setOn] = useState(login.enabled)
  const [newUsers, setNewUsers] = useState(login.newUsers)
  const [trust, setTrust] = useState(login.trustEmail)
  const oidc = login.kind === 'oidc'
  const title = oidc ? 'OpenID Connect' : 'GitHub'
  async function save(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setSaved(false)
    const form = Object.fromEntries(new FormData(e.currentTarget))
    const body = { ...form, enabled: on, newUsers, trustEmail: trust }
    if (await run(() => api('PUT', `/logins/${login.kind}`, body))) {
      setSaved(true)
      await onSaved()
    }
  }
  const text = (name: keyof Login, label: string, hint?: string) => (
    <Field label={label} hint={hint} name={name} required={false} defaultValue={String(login[name] ?? '')} />
  )
  return (
    <section className="section" aria-label={title}>
      <h2>{title}</h2>
      <form onSubmit={(e) => void save(e)}>
        <label className="switch">
          {t('access.enabled')}
          <input type="checkbox" role="switch" checked={on} onChange={(e) => setOn(e.target.checked)} />
        </label>
        {text('name', t('access.buttonName'))}
        {text('issuer', t(oidc ? 'access.issuer' : 'access.enterprise'), oidc ? undefined : t('access.enterpriseHint'))}
        {text('clientId', 'Client ID')}
        <Field label="Client secret" name="secret" type="password" required={false} autoComplete="off"
          placeholder={login.hasSecret ? t('access.keepSecret') : ''} />
        <label>{t('access.redirect')}
          <code className="secret">{`${base || location.origin}/api/auth/${login.kind}/callback`}</code>
        </label>
        <label className="switch">
          {t('access.newUsers')}
          <input type="checkbox" role="switch" checked={newUsers} onChange={(e) => setNewUsers(e.target.checked)} />
        </label>
        {text('allowedDomains', t('access.domains'), t('access.listHint'))}
        {oidc ? (
          <>
            {text('scopes', t('access.scopes'))}
            {text('emailClaim', t('access.emailClaim'))}
            {text('nameClaim', t('access.nameClaim'))}
            <label className="switch">
              {t('access.trustEmail')}
              <input type="checkbox" role="switch" checked={trust} onChange={(e) => setTrust(e.target.checked)} />
            </label>
          </>
        ) : (
          <>
            {text('allowedUsers', t('access.users'), t('access.listHint'))}
            {text('allowedOrgs', t('access.orgs'), t('access.listHint'))}
          </>
        )}
        <ErrorText code={error} />
        {saved && <p role="status">{t('profile.saved')}</p>}
        <button>{t('action.save')}</button>
      </form>
    </section>
  )
}
