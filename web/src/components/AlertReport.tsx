import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { api, useAsync, type Report } from '../api'
import { duration } from '../duration'
import { ErrorText } from './Field'

const periods = [7, 30, 90]

export function AlertReport() {
  const { t, i18n } = useTranslation()
  const { error, run } = useAsync()
  const [days, setDays] = useState(7)
  const [report, setReport] = useState<Report>()
  const [hover, setHover] = useState<number>()
  useEffect(() => {
    void run(async () => setReport(await api<Report>('GET', `/report?days=${days}`)))
  }, [days])
  const day = new Intl.DateTimeFormat(i18n.language, { day: '2-digit', month: '2-digit', timeZone: 'UTC' })
  const label = (d: Report['days'][number]) =>
    `${day.format(new Date(d.date))}: ${t('overview.alertCount', { count: d.count })}`
  const top = Math.max(1, ...(report?.days.map((d) => d.count) ?? []))
  return (
    <section aria-labelledby="report">
      <div className="section-head">
        <h2 id="report">{t('nav.alerts')}</h2>
        <div className="periods" role="group" aria-label={t('overview.period')}>
          {periods.map((p) => (
            <button key={p} type="button" aria-pressed={p === days} onClick={() => { setDays(p); setHover(undefined) }}>
              {t('overview.days', { count: p })}
            </button>
          ))}
        </div>
      </div>
      <ErrorText code={error} />
      {report && (
        <>
          <dl className="stats">
            <div><dt>{t('overview.open')}</dt><dd>{report.open}</dd></div>
            <div><dt>{t('overview.acked')}</dt><dd>{report.acked}</dd></div>
            <div><dt>{t('overview.created')}</dt><dd>{report.created}</dd></div>
            <div><dt>{t('overview.ackTime')}</dt><dd>{report.ackSeconds === null ? '—' : duration(report.ackSeconds)}</dd></div>
            <div><dt>{t('overview.closeTime')}</dt><dd>{report.closeSeconds === null ? '—' : duration(report.closeSeconds)}</dd></div>
            <div><dt>{t('overview.escalated')}</dt><dd>{report.escalated}</dd></div>
          </dl>
          <figure className="perday">
            <figcaption>
              <span>{t('overview.perDay')}</span>
              <span>{hover !== undefined && report.days[hover] ? label(report.days[hover]) : t('overview.peak', { count: top === 1 && report.created === 0 ? 0 : top })}</span>
            </figcaption>
            <ol onMouseLeave={() => setHover(undefined)}>
              {report.days.map((d, i) => (
                <li key={d.date} tabIndex={0} aria-label={label(d)} onMouseEnter={() => setHover(i)} onFocus={() => setHover(i)}>
                  <span style={{ height: `${(d.count / top) * 100}%` }} />
                </li>
              ))}
            </ol>
            <p><span>{day.format(new Date(report.days[0].date))}</span><span>{day.format(new Date(report.days[report.days.length - 1].date))}</span></p>
          </figure>
          {report.services.length > 0 && (
            <div className="table-panel">
              <table>
                <thead><tr><th>{t('overview.service')}</th><th>{t('overview.team')}</th><th>{t('overview.created')}</th><th>{t('overview.open')}</th><th>{t('overview.ackTime')}</th><th>{t('overview.closeTime')}</th><th>{t('overview.escalated')}</th></tr></thead>
                <tbody>
                  {report.services.map((s) => (
                    <tr key={`${s.team}/${s.name}`}><td>{s.name}</td><td>{s.team || t('services.allTeams')}</td><td>{s.count}</td><td>{s.open}</td>
                      <td>{s.ackSeconds === null ? '—' : duration(s.ackSeconds)}</td>
                      <td>{s.closeSeconds === null ? '—' : duration(s.closeSeconds)}</td><td>{s.escalated}</td></tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
          <p className="report-links">
            <Link to="/alerts">{t('overview.allAlerts')}</Link>
            <a href={`/api/report.csv?days=${days}`} download>{t('overview.export')}</a>
          </p>
        </>
      )}
    </section>
  )
}
