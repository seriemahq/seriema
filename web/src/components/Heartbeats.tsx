import { useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync, type Heartbeat, type Service } from '../api'
import { ErrorText, Field } from './Field'
import { Modal } from './Modal'

/** The signals a service expects to keep receiving. */
export function HeartbeatList({ service, onChange }: { service: Service; onChange: () => void }) {
  const { t, i18n } = useTranslation()
  const { run } = useAsync()
  const when = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' })
  async function remove(h: Heartbeat) {
    if (window.confirm(t('heartbeat.confirm', { name: h.name })) && await run(() => api('DELETE', `/heartbeats/${h.id}`))) onChange()
  }
  if (service.heartbeats.length === 0) return null
  return (
    <ul aria-label={t('heartbeat.title')}>
      {service.heartbeats.map((h) => {
        const state = h.down ? 'down' : h.lastPingAt ? 'up' : 'waiting'
        return (
          <li key={h.id}>
            <strong>{h.name}</strong>
            <span className={`tag ${{ down: 'warn', up: 'on', waiting: '' }[state]}`}>{t(`heartbeat.${state}`)}</span>
            <small>{t('heartbeat.every', { count: h.timeoutMinutes })}
              {h.lastPingAt && ` · ${t('heartbeat.last', { time: when.format(new Date(h.lastPingAt)) })}`}</small>
            <button className="quiet" onClick={() => void remove(h)}>{t('action.remove')}</button>
          </li>
        )
      })}
    </ul>
  )
}

export function NewHeartbeat({ service, base, onClose, onCreated }: {
  service: Service; base: string; onClose: () => void; onCreated: () => void
}) {
  const { t } = useTranslation()
  const { error, run } = useAsync()
  const [token, setToken] = useState('')
  async function create(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const form = new FormData(e.currentTarget)
    await run(async () => {
      const res = await api<{ token: string }>('POST', `/services/${service.id}/heartbeats`,
        { name: form.get('name'), timeoutMinutes: Number(form.get('minutes')) })
      setToken(res.token)
      onCreated()
    })
  }
  const command = `curl -fsS ${base.replace(/\/$/, '')}/api/heartbeat/${token}`
  return (
    <Modal title={t('heartbeat.new')} subtitle={service.name} onClose={onClose}>
      {token ? (
        <>
          <p>{t('heartbeat.copyNow')}</p>
          <pre className="snippet">{command}</pre>
          <div className="form-actions">
            <button type="button" className="quiet" onClick={() => void navigator.clipboard.writeText(command)}>{t('keys.copy')}</button>
          </div>
        </>
      ) : (
        <form onSubmit={(e) => void create(e)}>
          <p className="hint">{t('heartbeat.about')}</p>
          <Field label={t('field.name')} name="name" maxLength={100} />
          <Field label={t('heartbeat.minutes')} name="minutes" type="number" min={1} max={10080} defaultValue={15} />
          <ErrorText code={error} />
          <div className="form-actions"><button>{t('heartbeat.create')}</button></div>
        </form>
      )}
    </Modal>
  )
}
