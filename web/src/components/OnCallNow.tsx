import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { api, useAsync, type OnCallEntry, type User } from '../api'
import { ErrorText } from './Field'
import { Person } from './Person'

export function OnCallNow({ me }: { me: User }) {
  const { t, i18n } = useTranslation()
  const { error, run } = useAsync()
  const [entries, setEntries] = useState<OnCallEntry[]>()
  useEffect(() => {
    const load = () => void run(async () => setEntries(await api<OnCallEntry[]>('GET', '/oncall')))
    load()
    const timer = setInterval(load, 60_000)
    return () => clearInterval(timer)
  }, [])
  const when = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' })
  return (
    <section className="dash-card" aria-labelledby="now">
      <div className="section-head">
        <h2 id="now">{t('overview.oncall')}</h2>
        <Link to="/on-call">{t('overview.calendar')}</Link>
      </div>
      <ErrorText code={error} />
      {entries?.length === 0 && <p className="empty">{t('overview.noSchedules')}</p>}
      <ul className="oncall-now">
        {entries?.map((e) => (
          <li key={e.scheduleId} className={e.users.some((u) => u.id === me.id) ? 'mine' : undefined}>
            <p><Link to={`/schedules/${e.scheduleId}`}>{e.scheduleName}</Link><span>{e.teamName}</span></p>
            {e.users.length ? e.users.map((u) => <Person key={u.id} name={u.name} email="" />) : <p className="nobody">{t('overview.nobody')}</p>}
            <small>
              {e.users.some((u) => u.id === me.id) && <span className="tag lead">{t('overview.you')}</span>}
              {e.until && t('overview.until', { at: when.format(new Date(e.until)) })}
            </small>
          </li>
        ))}
      </ul>
    </section>
  )
}
