import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { api, useAsync, type Alert } from '../api'
import { ErrorText } from '../components/Field'
import { Icon } from '../components/Icon'
import { NewAlert } from '../components/NewAlert'
import { Select } from '../components/Select'

export function Alerts() {
  const { t, i18n } = useTranslation()
  const { error, run } = useAsync()
  const [status, setStatus] = useState('')
  const [service, setService] = useState('')
  const [alerts, setAlerts] = useState<Alert[]>()
  const [creating, setCreating] = useState(false)

  useEffect(() => {
    let current = true
    const load = () => void run(async () => {
      const list = await api<Alert[]>('GET', `/alerts?status=${status}`)
      if (current) setAlerts(list)
    })
    load()
    const timer = setInterval(load, 10_000)
    return () => { current = false; clearInterval(timer) }
  }, [status])

  // The filter offers the services that appear in the list.
  const services = [...new Map((alerts ?? []).map((a) => [a.serviceId, a.serviceName]))]
  const shown = (alerts ?? []).filter((a) => !service || a.serviceId === service)
  const when = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' })

  return (
    <>
      <header className="page-head"><h1>{t('nav.alerts')}</h1></header>
      <div className="tools">
        <Select label={t('alerts.status')} hideLabel value={status} onChange={setStatus}
          options={[{ value: '', label: t('alerts.active') },
            ...(['open', 'acked', 'closed'] as const).map((value) => ({ value, label: t(`alerts.${value}`) }))]} />
        <Select label={t('alerts.service')} hideLabel value={service} onChange={setService}
          options={[{ value: '', label: t('alerts.allServices') }, ...services.map(([value, label]) => ({ value, label }))]} />
        <button className="end" onClick={() => setCreating(true)}><Icon name="plus" />{t('alerts.new')}</button>
      </div>
      {creating && <NewAlert onClose={() => setCreating(false)} />}
      <ErrorText code={error} />
      {alerts && shown.length === 0 && <p className="empty">{t('alerts.empty')}</p>}
      <ul className="alerts">
        {shown.map((a) => (
          <li key={a.id}>
            <span className={`priority p${a.priority}`}>P{a.priority}</span>
            <div>
              <Link to={`/alerts/${a.id}`}>{a.title}</Link>
              <small>{a.serviceName} · {a.teamName} · {when.format(new Date(a.createdAt))}</small>
            </div>
            {a.count > 1 && <span className="badge" title={t('alerts.times')}>×{a.count}</span>}
            <span className={`tag ${a.status}`}>{t(`alerts.${a.status}`)}</span>
          </li>
        ))}
      </ul>
    </>
  )
}
