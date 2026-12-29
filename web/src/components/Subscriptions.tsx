import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync } from '../api'
import { ErrorText } from './Field'

type Sub = { id: string; name: string; scheduleName: string; full: boolean; lastAccessAt: string | null }

/** The calendar addresses made from schedules, to see and revoke. */
export function Subscriptions() {
  const { t, i18n } = useTranslation()
  const { error, run } = useAsync()
  const [list, setList] = useState<Sub[]>([])
  const load = () => run(async () => setList(await api<Sub[]>('GET', '/me/subscriptions') ?? []))
  useEffect(() => { void load() }, [])
  const when = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' })
  return (
    <>
      <ErrorText code={error} />
      <ul className="contacts">
        {list.map((s) => (
          <li key={s.id}>
            <span><strong>{s.name}</strong> {s.scheduleName}{s.full && ` · ${t('subscribe.full')}`}
              <small> {s.lastAccessAt ? t('keys.lastUsed', { time: when.format(new Date(s.lastAccessAt)) }) : t('keys.neverUsed')}</small></span>
            <button className="danger" onClick={() => void run(() => api('DELETE', `/me/subscriptions/${s.id}`)).then(load)}>
              {t('action.remove')}
            </button>
          </li>
        ))}
      </ul>
    </>
  )
}
