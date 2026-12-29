import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type ContactKind, type NotifySettings } from '../api'
import { contactsChanged } from './ContactWarning'
import { ErrorText, Field } from './Field'
import { Select } from './Select'

/** Where to find what each channel asks for. */
const sources: Record<ContactKind, { example: string; steps: number; link?: string }> = {
  email: { example: 'ana@example.com', steps: 2 },
  telegram: { example: '123456789', steps: 3, link: 'https://t.me/userinfobot' },
  slack: { example: 'U01ABC2DEF3', steps: 3 },
  sms: { example: '+5511999998888', steps: 2 },
  voice: { example: '+5511999998888', steps: 2 },
}

export function Notifications() {
  const { t } = useTranslation()
  const { error, run } = useAsync()
  const [data, setData] = useState<NotifySettings>()
  const [kind, setKind] = useState<ContactKind>('email')
  const load = () => run(async () => setData(await api<NotifySettings>('GET', '/me/notifications')))
  useEffect(() => { void load() }, [])
  useEffect(() => { if (data) window.dispatchEvent(new Event(contactsChanged)) }, [data])
  if (!data) return <ErrorText code={error} />

  const verified = data.methods.filter((m) => m.verified)
  const save = async (next: Partial<NotifySettings>) => {
    const body = { rules: data.rules, notifyChanges: data.notifyChanges, ...next }
    if (await run(() => api('PUT', '/me/notifications', body))) await load()
  }
  const change = async (action: () => Promise<unknown>) => {
    await run(action)
    // The contact may have been saved even when the code could not be sent.
    setData(await api<NotifySettings>('GET', '/me/notifications'))
  }
  async function add(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = e.currentTarget
    const address = String(new FormData(form).get('address'))
    await change(() => api('POST', '/me/contacts', { kind, address }))
    form.reset()
  }
  async function verify(e: FormEvent<HTMLFormElement>, id: string) {
    e.preventDefault()
    const code = String(new FormData(e.currentTarget).get('code')).trim()
    if (await run(() => api('POST', `/me/contacts/${id}/verify`, { code }))) await load()
  }

  return (
    <section className="section contact-settings" aria-labelledby="notify-title">
      <h2 id="notify-title">{t('notify.title')}</h2>
      <ErrorText code={error} />
      <ul className="contacts">
        {data.methods.map((m) => (
          <li key={m.id}>
            <span><strong>{t(`notify.kind_${m.kind}`)}</strong> {m.address}</span>
            <span className={`tag ${m.verified && !m.stopped ? 'on' : 'warn'}`}>{t(m.stopped ? 'notify.stopped' : m.verified ? 'notify.verified' : 'notify.pending')}</span>
            {(!m.verified || m.stopped) && (
              <form onSubmit={(e) => void verify(e, m.id)}>
                <Field label={t('notify.code')} name="code" inputMode="numeric" autoComplete="one-time-code" maxLength={6} />
                <button>{t('notify.verify')}</button>
                <button type="button" className="quiet" onClick={() => void change(() => api('POST', `/me/contacts/${m.id}/code`))}>{t('notify.resend')}</button>
              </form>
            )}
            <button className="danger" onClick={() => void change(() => api('DELETE', `/me/contacts/${m.id}`))}>{t('action.remove')}</button>
          </li>
        ))}
      </ul>
      <form className="inline" onSubmit={(e) => void add(e)}>
        <div className="guide">
          <strong>{t('provider.howto')}</strong>
          <ol aria-label={t('provider.howto')}>
            {Array.from({ length: sources[kind].steps }, (_, i) => <li key={i}>{t(`notify.step_${kind}_${i + 1}`)}</li>)}
          </ol>
          {sources[kind].link && (
            <a href={sources[kind].link} target="_blank" rel="noreferrer noopener">{sources[kind].link.replace('https://', '')} ↗</a>
          )}
        </div>
        <Select label={t('notify.channel')} value={kind} onChange={(v) => setKind(v as ContactKind)}
          options={(['email', 'telegram', 'slack', 'sms', 'voice'] as const).map((value) => ({ value, label: t(`notify.kind_${value}`) }))} />
        <Field label={t(`notify.address_${kind}`)} name="address" type={kind === 'email' ? 'email' : kind === 'sms' || kind === 'voice' ? 'tel' : 'text'}
          placeholder={sources[kind].example} />
        <button>{t('notify.add')}</button>
      </form>

      <h2>{t('notify.rules')}</h2>
      {data.rules.length === 0 && <p>{t('notify.safetyNet')}</p>}
      <ul className="contacts">
        {data.rules.map((r, i) => {
          const m = data.methods.find((x) => x.id === r.contactId)
          return (
            <li key={`${r.contactId}-${r.delayMinutes}`}>
              <span>{t('notify.rule', { contact: m ? `${t(`notify.kind_${m.kind}`)} ${m.address}` : '', count: r.delayMinutes })}</span>
              <button className="danger" onClick={() => void save({ rules: data.rules.filter((_, j) => j !== i) })}>{t('action.remove')}</button>
            </li>
          )
        })}
      </ul>
      {verified.length > 0 && <AddRule methods={verified} onAdd={(rule) => void save({ rules: [...data.rules, rule] })} />}
      <label className="switch">
        {t('notify.changes')}
        <input type="checkbox" role="switch" checked={data.notifyChanges} onChange={(e) => void save({ notifyChanges: e.target.checked })} />
      </label>
    </section>
  )
}

function AddRule({ methods, onAdd }: { methods: NotifySettings['methods']; onAdd: (r: { contactId: string; delayMinutes: number }) => void }) {
  const { t } = useTranslation()
  const [contactId, setContact] = useState(methods[0].id)
  return (
    <form className="inline" onSubmit={(e) => { e.preventDefault(); onAdd({ contactId, delayMinutes: Number(new FormData(e.currentTarget).get('delay')) }) }}>
      <Select label={t('notify.contact')} value={contactId} onChange={setContact}
        options={methods.map((m) => ({ value: m.id, label: `${t(`notify.kind_${m.kind}`)} ${m.address}` }))} />
      <Field label={t('notify.delay')} name="delay" type="number" min={0} max={1440} defaultValue={0} />
      <button>{t('notify.addRule')}</button>
    </form>
  )
}
