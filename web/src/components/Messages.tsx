import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { api, useAsync } from '../api'
import { ErrorText } from './Field'
import { Select } from './Select'

type Message = {
  id: string; createdAt: string; sentAt: string | null; kind: string; provider: string; address: string
  status: string; attempts: number; error: string; person: string; alertId: string | null; alertTitle: string
}
const statuses = ['pending', 'sent', 'failed', 'canceled']

/** What was sent, to whom, and what went wrong. */
export function Messages() {
  const { t, i18n } = useTranslation()
  const { error, run } = useAsync()
  const [query, setQuery] = useState('')
  const [status, setStatus] = useState('')
  const [list, setList] = useState<Message[]>()
  useEffect(() => {
    const load = () => run(async () =>
      setList(await api<Message[]>('GET', `/messages?${new URLSearchParams({ q: query, status })}`) ?? []))
    const wait = setTimeout(load, 250)
    return () => clearTimeout(wait)
  }, [query, status])
  const when = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'medium' })
  return (
    <>
      <div className="tools">
        <input type="search" className="search" value={query} aria-label={t('messages.search')} placeholder={t('messages.search')}
          onChange={(e) => setQuery(e.target.value)} />
        <Select label={t('messages.status')} value={status} onChange={setStatus}
          options={[{ value: '', label: t('messages.all') }, ...statuses.map((s) => ({ value: s, label: t(`messages.${s}`) }))]} />
      </div>
      <ErrorText code={error} />
      {list?.length === 0 && <p className="empty">{t('messages.empty')}</p>}
      {!!list?.length && (
        <div className="table-panel">
          <table>
            <thead><tr>
              <th>{t('messages.when')}</th><th>{t('messages.to')}</th><th>{t('notify.channel')}</th>
              <th>{t('messages.about')}</th><th>{t('messages.status')}</th>
            </tr></thead>
            <tbody>
              {list.map((m) => (
                <tr key={m.id}>
                  <td>{when.format(new Date(m.sentAt ?? m.createdAt))}</td>
                  <td>{m.person || m.address || '—'}</td>
                  <td>{m.provider}</td>
                  <td>{m.alertId ? <Link to={`/alerts/${m.alertId}`}>{m.alertTitle}</Link> : t(`messages.kind_${m.kind}`)}</td>
                  <td>{t(`messages.${m.status}`)}{m.error && <small className="failure"> {m.error}</small>}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </>
  )
}
