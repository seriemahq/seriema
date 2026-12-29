import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type Provider, type ProviderKind } from '../api'
import { ErrorText, Field } from './Field'
import { Modal } from './Modal'
import { ProviderGuide, looks } from './ProviderGuide'
import { ProviderLogo, providerNames as names } from './ProviderLogo'
import { Select } from './Select'

// These send to a fixed webhook, so a test asks for no destination.
const fixed: ProviderKind[] = ['webhook', 'discord', 'rocketchat', 'teams']
type List = { providers: Provider[]; canStoreSecrets: boolean }
type Open = { provider: Provider; mode: 'edit' | 'test' }

export function Providers() {
  const { t, i18n } = useTranslation()
  const { error, run, clear } = useAsync()
  const [list, setList] = useState<List>()
  const [open, setOpen] = useState<Open>()
  const [buttons, setButtons] = useState(false)
  const [result, setResult] = useState<{ ok: boolean; error: string }>()
  const load = () => run(async () => setList(await api<List>('GET', '/providers')))
  useEffect(() => { void load() }, [])
  if (!list) return <ErrorText code={error} />

  function show(next?: Open) {
    clear()
    setResult(undefined)
    setButtons(!!next?.provider.config.buttons)
    setOpen(next)
  }
  async function save(e: FormEvent<HTMLFormElement>, p: Provider) {
    e.preventDefault()
    const form = new FormData(e.currentTarget)
    const text = (k: string) => String(form.get(k) ?? '')
    const config = p.kind === 'smtp'
      ? { host: text('host'), port: Number(text('port')), tls: text('tls'), user: text('user'), from: text('from') }
      : p.kind === 'resend' ? { from: text('from') }
      : p.kind === 'twilio' ? { user: text('user').trim(), from: text('from').trim() }
      : p.kind === 'webhook' ? { url: text('url') }
      : p.kind === 'slack' || p.kind === 'telegram' ? { buttons } : {}
    const body = { enabled: form.has('enabled'), config, secret: text('secret'), appToken: text('appToken') }
    if (await run(() => api('PUT', `/providers/${p.kind}`, body))) {
      show()
      await load()
    }
  }
  async function test(e: FormEvent<HTMLFormElement>, p: Provider) {
    e.preventDefault()
    setResult(undefined)
    const to = String(new FormData(e.currentTarget).get('to') ?? '')
    await run(async () => setResult(await api<{ ok: boolean; error: string }>('POST', `/providers/${p.kind}/test`, { to })))
    await load()
  }
  const when = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' })
  const state = (p: Provider) => (!p.testedAt && !p.hasSecret && !Object.keys(p.config).length
    ? 'unconfigured' : !p.enabled ? 'off' : p.lastError ? 'warn' : 'on')

  return (
    <>
      {!list.canStoreSecrets && <p role="alert" className="error notice">{t('error.no_secret_key')}</p>}
      <div className="providers">
        {list.providers.map((p) => (
          <article key={p.kind} aria-label={names[p.kind]} className={state(p)}>
            <header><ProviderLogo kind={p.kind} /><h2>{names[p.kind]}</h2><span className={`tag ${state(p)}`}>{t(`provider.${state(p)}`)}</span></header>
            <p className="hint">{t(`provider.about_${p.kind}`)}</p>
            {p.testedAt && <p className={p.lastError ? 'error' : 'hint'}>
              {p.lastError || t('provider.testOk', { time: when.format(new Date(p.testedAt)) })}</p>}
            <div className="buttons">
              <button className="quiet" onClick={() => show({ provider: p, mode: 'edit' })}>{t('provider.configure')}</button>
              {state(p) !== 'unconfigured' && (
                <button className="quiet" onClick={() => show({ provider: p, mode: 'test' })}>{t('provider.test')}</button>
              )}
            </div>
          </article>
        ))}
      </div>

      {open?.mode === 'edit' && (
        <Modal title={names[open.provider.kind]} subtitle={t(`provider.about_${open.provider.kind}`)}
          icon={<ProviderLogo kind={open.provider.kind} />} accent={looks[open.provider.kind].color} onClose={() => show()}>
          <form onSubmit={(e) => void save(e, open.provider)}>
            <ProviderGuide kind={open.provider.kind} />
            {open.provider.kind === 'smtp' && (
              <>
                <Field label={t('provider.host')} name="host" placeholder="smtp.example.com" defaultValue={open.provider.config.host} />
                <Field label={t('provider.port')} name="port" type="number" min={1} max={65535}
                  defaultValue={open.provider.config.port ?? 587} />
                <Select label={t('provider.tls')} name="tls" defaultValue={open.provider.config.tls ?? 'starttls'}
                  options={[{ value: 'starttls', label: 'STARTTLS' }, { value: 'tls', label: 'TLS' },
                    { value: 'none', label: t('provider.noTls') }]} />
                <Field label={t('provider.user')} name="user" required={false} autoComplete="off"
                  defaultValue={open.provider.config.user} />
                <Field label={t('provider.from')} name="from" type="email" placeholder="oncall@example.com" defaultValue={open.provider.config.from} />
              </>
            )}
            {open.provider.kind === 'resend' && (
              <Field label={t('provider.from')} name="from" placeholder="Seriema <oncall@example.com>" defaultValue={open.provider.config.from}
                hint={t('provider.fromHint')} />
            )}
            {open.provider.kind === 'twilio' && (
              <>
                <Field label={t('provider.accountSid')} name="user" placeholder="AC…" autoComplete="off" defaultValue={open.provider.config.user} />
                <Field label={t('provider.fromNumber')} name="from" type="tel" placeholder="+15550001111" defaultValue={open.provider.config.from} />
              </>
            )}
            {open.provider.kind === 'webhook' && (
              <Field label="URL" name="url" type="url" placeholder="https://example.com/alerts" defaultValue={open.provider.config.url} />
            )}
            <Field label={t(`provider.secret_${open.provider.kind}`)} name="secret" type="password" required={false}
              placeholder={open.provider.hasSecret ? undefined : looks[open.provider.kind].secret}
              autoComplete="new-password" hint={open.provider.hasSecret ? t('provider.keepSecret') : undefined} />
            {(open.provider.kind === 'slack' || open.provider.kind === 'telegram') && (
              <>
                <label className="switch">
                  {t('provider.buttons')}
                  <input type="checkbox" role="switch" checked={buttons} onChange={(e) => setButtons(e.target.checked)} />
                </label>
                {buttons && open.provider.kind === 'slack' && (
                  <Field label={t('provider.appToken')} name="appToken" type="password" required={!open.provider.hasAppToken}
                    placeholder={open.provider.hasAppToken ? undefined : 'xapp-…'} autoComplete="new-password"
                    hint={open.provider.hasAppToken ? t('provider.keepSecret') : t('provider.appTokenHint')} />
                )}
              </>
            )}
            <label className="switch">
              {t('provider.enabled')}
              <input type="checkbox" role="switch" name="enabled" defaultChecked={state(open.provider) === 'unconfigured' || open.provider.enabled} />
            </label>
            <ErrorText code={error} />
            <div className="form-actions">
              <button type="button" className="quiet" onClick={() => show()}>{t('action.cancel')}</button>
              <button>{t('action.save')}</button>
            </div>
          </form>
        </Modal>
      )}

      {open?.mode === 'test' && (
        <Modal title={t('provider.test')} subtitle={names[open.provider.kind]}
          icon={<ProviderLogo kind={open.provider.kind} />} accent={looks[open.provider.kind].color} onClose={() => show()}>
          <form onSubmit={(e) => void test(e, open.provider)}>
            {!fixed.includes(open.provider.kind) && (
              <Field label={t(`provider.to_${open.provider.kind}`)} name="to" placeholder={looks[open.provider.kind].to}
                type={open.provider.kind === 'smtp' || open.provider.kind === 'resend' ? 'email' : 'text'} />
            )}
            <ErrorText code={error} />
            {result?.ok && <p role="status">{t('provider.sent')}</p>}
            {result && !result.ok && <p role="alert" className="error">{result.error}</p>}
            <div className="form-actions"><button>{t('provider.send')}</button></div>
          </form>
        </Modal>
      )}
    </>
  )
}
