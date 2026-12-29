import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router-dom'
import { api, useAsync, type Alert, type AlertEvent, type SentNotice } from '../api'
import { ErrorText } from '../components/Field'

type Detail = { alert: Alert; events: AlertEvent[]; canAct: boolean; notifications: SentNotice[] }

export function AlertDetail() {
  const { t, i18n } = useTranslation()
  const { id } = useParams()
  const { error, run } = useAsync()
  const [detail, setDetail] = useState<Detail>()
  const load = () => run(async () => setDetail(await api<Detail>('GET', `/alerts/${id}`)))
  useEffect(() => { void load() }, [id])
  if (!detail) return <ErrorText code={error} />

  const { alert, events, canAct, notifications } = detail
  const when = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'medium' })
  async function act(action: 'ack' | 'close') {
    // Reload either way: a conflict means someone else got there first.
    const ok = await run(() => api('POST', `/alerts/${id}/${action}`))
    if (ok) await load()
  }
  async function escalate() {
    if (await run(() => api('POST', `/alerts/${id}/escalate`))) await load()
  }
  const pairs = Object.entries({ ...alert.labels, ...alert.annotations })

  return (
    <>
      <header className="team-head">
        <Link className="back" to="/alerts">{t('nav.alerts')} /</Link>
        <h1>{alert.title}</h1>
        <p>
          <span className={`priority p${alert.priority}`}>P{alert.priority}</span>{' '}
          <span className={`tag ${alert.status}`}>{t(`alerts.${alert.status}`)}</span>{' '}
          {alert.serviceName} · <Link to={`/teams/${alert.teamId}`}>{alert.teamName}</Link>
        </p>
        <div className="buttons">
          {canAct && alert.status === 'open' && <button onClick={() => void act('ack')}>{t('alerts.ack')}</button>}
          {canAct && alert.status !== 'closed' && (
            <button className="quiet" onClick={() => void act('close')}>{t('alerts.close')}</button>
          )}
          {canAct && alert.status === 'open' && alert.nextStepAt && (
            <button className="quiet" onClick={() => void escalate()}>{t('alerts.escalate')}</button>
          )}
          {alert.sourceUrl && (
            <a href={alert.sourceUrl} target="_blank" rel="noreferrer noopener">{t('alerts.source')}</a>
          )}
        </div>
      </header>
      <section className="settings">
        <ErrorText code={error} />
        {alert.details && <p className="details">{alert.details}</p>}
        {pairs.length > 0 && (
          <dl className="labels">{pairs.map(([k, v]) => <div key={k}><dt>{k}</dt><dd>{v}</dd></div>)}</dl>
        )}
        {!alert.hasPolicy && alert.status === 'open' && <p className="warning">{t('policy.silent')}</p>}
        {alert.exhausted && <p className="warning">{t('alerts.exhausted')}</p>}
        {alert.nextStepAt && <p>{t('alerts.next', { at: when.format(new Date(alert.nextStepAt)) })}</p>}
        {notifications.length > 0 && (
          <>
            <h2>{t('alerts.notices')}</h2>
            <ul className="contacts">
              {notifications.map((n, i) => (
                <li key={i}>
                  <span>{n.userName || t('alerts.channel')} · {n.provider} · <time dateTime={n.sentAt ?? n.runAt}>{when.format(new Date(n.sentAt ?? n.runAt))}</time>
                    {n.error && <small className="error"> {n.error.startsWith('cannot be delivered') ? t('alerts.unavailable') : n.error}</small>}</span>
                  <span className={`tag ${n.status === 'sent' ? 'on' : n.status === 'failed' ? 'warn' : ''}`}>{t(`alerts.send_${n.status}`)}</span>
                </li>
              ))}
            </ul>
          </>
        )}
        <h2>{t('alerts.timeline')}</h2>
        <ol className="events">
          {events.map((e, i) => (
            <li key={i}>
              <time dateTime={e.at}>{when.format(new Date(e.at))}</time>
              {t(`alerts.event_${e.kind}`, { name: e.actorName })}
            </li>
          ))}
        </ol>
      </section>
    </>
  )
}
