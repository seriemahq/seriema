import { useEffect, useState, type FormEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router-dom'
import { api, useAsync, type Alert, type AlertEvent, type ProviderKind, type SentNotice } from '../api'
import { ErrorText } from '../components/Field'
import { Icon } from '../components/Icon'
import { Linked } from '../components/Linked'
import { ProviderLogo, providerNames } from '../components/ProviderLogo'
import { Response } from '../components/Response'
import { Select } from '../components/Select'
import { duration } from '../duration'
import { alertLinks, isWeb } from '../links'

type Detail = { alert: Alert; events: AlertEvent[]; canAct: boolean; notifications: SentNotice[] }

const tones: Record<AlertEvent['kind'], string> = {
  opened: 'bad', comment: 'note', acked: 'mid', closed: 'good', resolved: 'good', escalated: 'mid', skipped: 'mid', exhausted: 'bad', expired: 'good',
}

export function AlertDetail() {
  const { t, i18n } = useTranslation()
  const { id } = useParams()
  const { error, run } = useAsync()
  const [detail, setDetail] = useState<Detail>()
  const [comment, setComment] = useState('')
  const load = () => run(async () => setDetail(await api<Detail>('GET', `/alerts/${id}`)))
  useEffect(() => {
    void load()
    // Someone may answer from Telegram or Slack while the page is open.
    const timer = setInterval(() => void load(), 10_000)
    return () => clearInterval(timer)
  }, [id])
  if (!detail) return <ErrorText code={error} />

  const { alert, events, canAct, notifications } = detail
  const when = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'medium' })
  const at = (time: string) => <time dateTime={time}>{when.format(new Date(time))}</time>
  async function act(action: 'ack' | 'close' | 'escalate') {
    // Reload either way: a conflict means someone else got there first.
    const ok = await run(() => api('POST', `/alerts/${id}/${action}`))
    if (ok) await load()
  }
  async function send(e: FormEvent) {
    e.preventDefault()
    if (!comment.trim()) return
    if (await run(() => api('POST', `/alerts/${id}/comments`, { text: comment }))) {
      setComment('')
      await load()
    }
  }
  const last = (...kinds: AlertEvent['kind'][]) => [...events].reverse().find((e) => kinds.includes(e.kind))
  const answered = events.find((e) => e.kind === 'acked')
  const team = alert.teamId
    ? <Link to={`/teams/${alert.teamId}`}>{alert.teamName}</Link>
    : t('services.allTeams')
  const state = alert.status === 'acked' ? last('acked') : alert.status === 'closed' ? last('closed', 'resolved', 'expired') : undefined
  const labels = Object.entries(alert.labels)
  // What is already a button above is not repeated here.
  const { used } = alertLinks(alert)
  const annotations = Object.entries(alert.annotations).filter(([k]) => !used.has(k))

  return (
    <>
      <header className="alert-head">
        <Link className="back" to="/alerts">{t('nav.alerts')} /</Link>
        <div className="alert-title">
          <div>
            <p className="alert-meta">
              <span className={`pill ${alert.status}`}>{t(`alerts.${alert.status}`)}</span>
              <span className={`priority p${alert.priority}`}>P{alert.priority}</span>
              <span>{alert.serviceName} · {team}</span>
            </p>
            <h1>{alert.title}</h1>
          </div>
          <div className="buttons">
            {canAct && alert.status === 'open' && <button onClick={() => void act('ack')}><Icon name="check" />{t('alerts.ack')}</button>}
            {canAct && alert.status === 'open' && alert.nextStepAt && (
              <button className="quiet" onClick={() => void act('escalate')}><Icon name="send" />{t('alerts.escalate')}</button>
            )}
            {canAct && alert.status !== 'closed' && (
              <button className="quiet" onClick={() => void act('close')}>{t('alerts.close')}</button>
            )}
          </div>
        </div>
      </header>
      <div className="alert-page">
        <div className="alert-main">
          <ErrorText code={error} />
          <div className={`state ${alert.status}`} role="status">
            <Icon name={alert.status === 'open' ? 'alert' : 'check'} />
            <div>
              <strong>
                {state ? t(`alerts.event_${state.kind}`, { name: state.actorName }) : t(`alerts.state_${alert.status}`)}
              </strong>
              {state && <p>{at(state.at)}</p>}
              {alert.status === 'open' && alert.nextStepAt && <p>{t('alerts.next', { at: when.format(new Date(alert.nextStepAt)) })}</p>}
              {alert.status === 'open' && alert.exhausted && <p>{t('alerts.exhausted')}</p>}
              {alert.status === 'open' && alert.maintenanceUntil && (
                <p>{t('maintenance.held', { time: when.format(new Date(alert.maintenanceUntil)) })}</p>
              )}
              {alert.status === 'open' && !alert.notifies && <p>{t('policy.silent')}</p>}
            </div>
          </div>
          <Response alert={alert} />
          {(alert.details || labels.length > 0 || annotations.length > 0) && (
            <section className="dash-card" aria-labelledby="about">
              <h2 id="about">{t('alerts.details')}</h2>
              {alert.details && <p className="details">{alert.details}</p>}
              {annotations.length > 0 && (
                <dl className="facts">{annotations.map(([k, v]) => <div key={k}><dt>{k}</dt><dd>{isWeb(v) ? <Linked text={v} /> : v}</dd></div>)}</dl>
              )}
              {labels.length > 0 && (
                <ul className="label-chips">{labels.map(([k, v]) => <li key={k}><span>{k}</span>{v}</li>)}</ul>
              )}
            </section>
          )}
          <section className="dash-card" aria-labelledby="history">
            <h2 id="history">{t('alerts.timeline')}</h2>
            <ol className="history">
              {events.map((e, i) => (
                <li key={i} className={tones[e.kind]}>
                  <span>{t(`alerts.event_${e.kind}`, { name: e.actorName })}</span>
                  {at(e.at)}
                  {e.note && <p><Linked text={e.note} /></p>}
                </li>
              ))}
            </ol>
            {canAct && (
              <form className="comment" onSubmit={(e) => void send(e)}>
                <textarea aria-label={t('alerts.comment')} placeholder={t('alerts.commentHint')} rows={3} maxLength={2000}
                  value={comment} onChange={(e) => setComment(e.target.value)}
                  onKeyDown={(e) => { if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) void send(e) }} />
                <button disabled={!comment.trim()}>{t('alerts.addComment')}</button>
              </form>
            )}
          </section>
        </div>
        <div className="alert-side">
          <section className="dash-card" aria-labelledby="info">
            <h2 id="info">{t('alerts.info')}</h2>
            <dl className="facts">
              <div><dt>{t('overview.service')}</dt><dd>{alert.serviceName}</dd></div>
              <div><dt>{t('overview.team')}</dt><dd>{team}</dd></div>
              <div><dt>{t('alerts.opened')}</dt><dd>{at(alert.createdAt)}</dd></div>
              {answered && (
                <div><dt>{t('alerts.answeredIn')}</dt>
                  <dd>{duration((Date.parse(answered.at) - Date.parse(alert.createdAt)) / 1000)}</dd></div>
              )}
              <div><dt>{t('alerts.times')}</dt><dd>{alert.count}</dd></div>
            </dl>
            {canAct && (
              <Select label={t('alerts.noise')} value={alert.noiseReason}
                onChange={(reason) => void run(() => api('PUT', `/alerts/${id}/noise`, { reason })).then(load)}
                options={['', 'false_positive', 'not_actionable', 'duplicate', 'test']
                  .map((v) => ({ value: v, label: t(`alerts.noise_${v || 'none'}`) }))} />
            )}
          </section>
          <section className="dash-card" aria-labelledby="notices">
            <h2 id="notices">{t('alerts.notices')}</h2>
            {notifications.length === 0 && <p className="none">{t('alerts.noNotices')}</p>}
            <ul className="notices">
              {notifications.map((n, i) => {
                const provider = n.provider as ProviderKind
                return (
                  <li key={i}>
                    <ProviderLogo kind={(n.provider === 'email' ? 'smtp' : provider)} />
                    <div>
                      <strong>{n.userName || t('alerts.channel')}</strong>
                      <small>{providerNames[provider] ?? t('policy.channel_email')} · {at(n.sentAt ?? n.runAt)}</small>
                      {n.error && <small className="error">{n.error.startsWith('cannot be delivered') ? t('alerts.unavailable') : n.error}</small>}
                    </div>
                    <span className={`pill ${n.status}`}>{t(`alerts.send_${n.status}`)}</span>
                  </li>
                )
              })}
            </ul>
          </section>
        </div>
      </div>
    </>
  )
}
