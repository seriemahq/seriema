import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { api, useAsync, type OnCallEntry } from '../api'
import { ErrorText } from '../components/Field'
import { Person } from '../components/Person'

export function OnCall() {
  const { t, i18n } = useTranslation()
  const { error, run } = useAsync()
  const [list, setList] = useState<OnCallEntry[]>()
  useEffect(() => {
    const load = () => void run(async () => setList(await api<OnCallEntry[]>('GET', '/oncall')))
    load()
    const timer = setInterval(load, 60_000)
    return () => clearInterval(timer)
  }, [])
  const when = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' })
  return (
    <>
      <header className="page-head"><h1>{t('nav.oncall')}</h1></header>
      <ErrorText code={error} />
      {list?.length === 0 && <p className="empty">{t('oncall.empty')}</p>}
      {!!list?.length && (
        <table>
          <thead><tr><th>{t('oncall.team')}</th><th>{t('oncall.schedule')}</th><th>{t('oncall.who')}</th><th /></tr></thead>
          <tbody>
            {list.map((e) => (
              <tr key={e.scheduleId}>
                <td><Link to={`/teams/${e.teamId}`}>{e.teamName}</Link></td>
                <td><Link to={`/schedules/${e.scheduleId}`}>{e.scheduleName}</Link></td>
                <td>
                  {e.users.length === 0 && <span className="tag">{t('schedules.nobody')}</span>}
                  {e.users.map((u) => <Person key={u.id} name={u.name} email="" />)}
                </td>
                <td>{e.until && t('oncall.until', { time: when.format(new Date(e.until)) })}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </>
  )
}
