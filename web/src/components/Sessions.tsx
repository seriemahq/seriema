import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api, useAsync } from '../api'
import { ErrorText } from './Field'

type Session = { id: string; createdAt: string; lastSeenAt: string; userAgent: string; ip: string; current: boolean }

/** Where this person is signed in, and a way to end each one. */
export function Sessions() {
  const { t, i18n } = useTranslation()
  const { error, run } = useAsync()
  const [list, setList] = useState<Session[]>([])
  const load = () => run(async () => setList(await api<Session[]>('GET', '/me/sessions') ?? []))
  useEffect(() => { void load() }, [])
  const when = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' })
  return (
    <section className="section" aria-labelledby="sessions">
      <h2 id="sessions">{t('sessions.title')}</h2>
      <ErrorText code={error} />
      <ul className="contacts">
        {list.map((s) => (
          <li key={s.id}>
            <span><strong>{s.userAgent.slice(0, 60) || t('sessions.unknown')}</strong>
              <small> {s.ip} · {t('sessions.seen', { time: when.format(new Date(s.lastSeenAt)) })}</small></span>
            {s.current ? <small>{t('sessions.current')}</small> : (
              <button className="danger" onClick={() => void run(() => api('DELETE', `/me/sessions/${s.id}`)).then(load)}>
                {t('sessions.end')}
              </button>
            )}
          </li>
        ))}
      </ul>
    </section>
  )
}
